# Eudore Config

The `Config` interface provides generic methods for reading and writing data using the `Get` / `Set` methods, and implements `ParseOption` and `Parse` to parse the data.
The main code is defined in [config.go](https://github.com/eudore/eudore/blob/master/config.go#L22-L42).

Built-in features include:
- Custom structs or maps as data storage
- Lock support for concurrency safety
- String path-based hierarchical access to properties
- Custom configuration parsing functions
- Parsing JSON or custom format files
- Parsing command-line short and long parameters
- Parsing Env environment variables
- Parsing `.env` environment files
- Loading Env to override default global variables
- Changing the working directory

```golang
// The Config interface defines config read-write and parsing functions.
//
// Use [ConfigParseFunc] to implement custom parsing.
type Config interface {
	// The Get method implements getting data,
	// and uses the RLock method to lock the data,
	//
	// if key is empty string return metadata.
	Get(key string) any

	// The Set method implements setting data,
	// and uses the Lock method to lock the data,
	//
	// If key is empty string set metadata.
	Set(key string, val any) error

	// ParseOption method adds [ConfigParseFunc],
	// If it is empty, clear the current func list
	ParseOption(fn ...ConfigParseFunc)

	// The Parse method executes all [ConfigParseFunc]. 
	// If the parsing funcs return error, it stops parsing and returns error.
	Parse(ctx context.Context) error
}

// ConfigParseFunc defines the [Config] parsing function.
//
// [context.Context] will trigger [DefaultConfigParseTimeout] when parsing.
//
// You can use [Config] to modify the configuration when parsing.
type ConfigParseFunc func(context.Context, Config) error
```

The `Config` interface includes the following four methods and `ConfigParseFunc`:

The **Config** interface includes the following four methods and a `ConfigParseFunc`:
- `Get` and `Set`  
  Used for general data read and write operations.
- `ParseOption`  
  Used to add new parse functions or clear the existing set of parse functions.
- `Parse`  
  Executes the configuration parsing process.
- **ConfigParseFunc**  
  Defines the type for configuration parsing functions.

## NewConfig

```go
// configStd uses structs or maps to store configuration data,
// and reads and writes through properties or [reflect].
type configStd struct {
    Data  any               `alias:"data"`
    Map   map[string]any    `alias:"map"`
    Funcs []ConfigParseFunc `alias:"funcs"`
    Err   error             `alias:"err"`
    Lock  rwLocker          `alias:"lock"`
}

func NewConfig(data any) Config {
    if data == nil {
        data = make(map[string]any) // Default value is an empty map
    }

    // Check if data implements rwLocker interface
    mu, ok := data.(rwLocker)
    if !ok {
        mu = &sync.RWMutex{} // Default to using built-in RWMutex
    }

    m, _ := data.(map[string]any)
    return &configStd{
        Data:  data,
        Map:   m,
        Funcs: append([]ConfigParseFunc{}, DefaultConfigAllParseFunc...), // Default parsing functions
        Lock:  mu,
    }
}
```

The `NewConfig` function is used to create a new configuration instance. It accepts a parameter of type `any` to specify the configuration data, which can be a struct or a map. If no argument is passed, it defaults to using an empty `map[string]any` for configuration data.

Upon initialization, `NewConfig` tries to assert whether the provided `data` implements the `RWLocker` interface. If it does, the provided lock is used; otherwise, a built-in `sync.RWMutex` lock is created to ensure thread-safe access to the data.

> [!NOTE]
> For simple applications, you can pass `nil` to use a `map[string]any` type configuration.
> When using `map[string]any`, note that `encoding/json` will parse all numeric values as `float64` by default — be mindful of type differences.
> For more complex or clearly defined configurations, you can use struct-based configurations. Although each field must be manually defined, strongly typed configs offer better usability, code completion, and explicit types.

```go
// Define a configuration struct
type Config struct {
    sync.RWMutex
    Name string
}

// Create a config instance
conf := &Config{}
c := NewConfig(conf)

// Use concurrent access to the configuration
go c.Get("Name") // Access 1
conf.RLock()      // Access 2
_ = conf.Name
conf.Unlock()
```

Finally, it copies the built-in configuration parsing functions stored in `DefaultConfigAllParseFunc`.

## Get/Set

```go
func (c *configStd) Get(key string) any {
	c.Lock.RLock()
	defer c.Lock.RUnlock()
	if len(key) == 0 {
		if c.Map != nil {
			return &c.Map
		}
		return c.Data
	}
	if c.Map != nil {
		return c.Map[key]
	}
	return GetAnyByPath(c.Data, key)
}

func (c *configStd) Set(key string, val any) error {
	c.Lock.Lock()
	defer c.Lock.Unlock()
	if len(key) == 0 {
		c.Data = val
		c.Map, _ = val.(map[string]any)
		return nil
	}
	if c.Map != nil {
		c.Map[key] = val
		return nil
	}
	return SetAnyByPath(c.Data, key, val)
}
```

In the `Get` / `Set` methods, each operation uses the `Lock` method to ensure concurrent safety.

When the key is an empty string, both `Get` and `Set` methods operate directly on the `Data` entity.

Each time data is accessed, the `Get` / `Set` method chooses the appropriate access method based on the data type (either `map[string]any` or `struct`).
- For the map type, it uses `map[key]` for access.
- For the struct types, it uses `GetAnyByPath` or `SetAnyByPath` for access.

## Parse

```go
func (c *configStd) ParseOption(fn ...ConfigParseFunc) {
	if fn == nil {
		c.Funcs = nil
		c.Err = nil
	} else {
		c.Funcs = append(c.Funcs, fn...)
	}
}

func (c *configStd) Parse(ctx context.Context) error {
	if c.Err != nil {
		return c.Err
	}
	ctx, cancel := context.WithTimeout(ctx, DefaultConfigParseTimeout)
	defer cancel()
	for _, fn := range c.Funcs {
		c.Err = fn(ctx, c)
		if c.Err != nil {
			if !errors.Is(c.Err, context.Canceled) {
				// Log error during parsing
				name := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
				c.Err = fmt.Errorf(ErrConfigParseError, name, c.Err)
				NewLoggerWithContext(ctx).Error(c.Err.Error())
			}
			return c.Err
		}
	}
	NewLoggerWithContext(ctx).Info("config parse done")
	return nil
}
```

The `ParseOption` method is used to append or clear configuration parsing functions. You can extend the parsing logic by passing multiple `ConfigParseFunc` functions or clear all parsing functions by passing `nil`.

The `Parse` method executes all configured parse functions. If an error occurs during parsing, it logs the error and stops the process.  
If all parse functions execute successfully, the `Parse` method will log a completion message. 
The parsing `context.Context` will timeout and be canceled after `DefaultConfigParseTimeout`.

> [!TIP]
> You can wrap other initialization functions as `ConfigParseFunc` types and add them to the parsing chain.
> This ensures they run in sequence during configuration parsing, completing the full initialization of your program.

## NewConfigParseDefault

```go
func NewConfigParseDefault() ConfigParseFunc {
	return func(_ context.Context, _ Config) error {
		// Initialize default global variables from environment variables
		parseEnvDefault(&DefaultConfigParseTimeout, "CONFIG_PARSE_TIMEOUT")
		parseEnvDefault(&DefaultContextMaxApplicationFormSize, "CONTEXT_MAX_APPLICATION_FORM_SIZE")
		parseEnvDefault(&DefaultContextMaxMultipartFormMemory, "CONTEXT_MAX_MULTIPART_FORM_MEMORY")
		parseEnvDefault(&DefaultHandlerEmbedCacheControl, "HANDLER_EMBED_CACHE_CONTROL")
		parseEnvDefault(&DefaultHandlerEmbedTime, "HANDLER_EMBED_TIME")

		// Other configurations...
		return nil
	}
}
```

`NewConfigParseDefault` is a function that returns a `ConfigParseFunc`. This parsing function is used to read configuration information from environment variables and parse them into default global variables. Specific environment variable mappings are provided in the function comments.

For example, the value of `DefaultHandlerEmbedTime` can be set through an environment variable. When deploying multiple instances, CI/CD or build parameters can be used to pass the same time value, ensuring that the embed file returns consistent times, which is important for the `304 Not Modified` cache mechanism to work properly. This approach relies on cluster environment variables to ensure all instances use the same configuration.

In addition to directly using environment variables to initialize configurations, you can also choose to parse environment variables into custom configuration objects, and manually override the default global variable values. This approach offers more flexibility for complex configuration needs.

## NewConfigParseEnvFile

`NewConfigParseEnvFile` is a function that parses an ENV file and sets the environment variables parsed from it using `os.Setenv`.

This function is particularly useful for handling multi-line values in ENV configurations.

If the first character of an environment variable value is `'`, it indicates that the value is a multi-line string, and all lines until another `'` are treated as the value of that variable. Newlines (`\r\n`) are replaced by `\n`, and extra whitespace is trimmed.

ENV file format:
- Standard key-value pairs to set environment variables, like `EUDORE_NAME=eudore`.
- Empty values to delete environment variables, e.g., `EUDORE_DEBUG=`.
- Multi-line strings wrapped in `''`, such as private key content.

Example:
```env
EUDORE_NAME=eudore
EUDORE_DEBUG=
EUDORE_KEY='
-----BEGIN RSA PRIVATE KEY-----
-----END RSA PRIVATE KEY-----
'
```

## NewConfigParseJSON / NewConfigParseDecoder

```go
func NewConfigParseJSON(key string) ConfigParseFunc {
	fn := NewConfigParseDecoder(key, "json",
		func(reader io.Reader, data any) error {
			return json.NewDecoder(reader).Decode(data)
		},
	)
	// Update func name
	return func(ctx context.Context, conf Config) error {
		return fn(ctx, conf)
	}
}
```

`NewConfigParseJSON` is a function used for parsing JSON configuration files. It wraps the `NewConfigParseDecoder` function to implement JSON parsing and passes a custom decoder function to handle the decoding logic.

`json.NewDecoder(reader).Decode(data)` is passed to the decoding function, which is responsible for decoding the file content into configuration data.

```go
func NewConfigParseDecoder(key, format string, decode func(io.Reader, any) error) ConfigParseFunc {
	return func(ctx context.Context, conf Config) error {
		log := NewLoggerWithContext(ctx)
		log.Infof("Config read %s file by key: %s", format, key)
		for _, path := range getConfigPath(conf, key) {
			path = strings.TrimSpace(path)
			file, err := os.Open(path)
			if err != nil {
				if !os.IsNotExist(err) {
					log.Warningf("Config ignored file: %s", err)
				}
				continue
			}
			defer file.Close()

			if format == "json" {
				err = decode(file, conf)
			} else {
				err = decode(file, conf.Get(""))
			}
			if err != nil {
				err = fmt.Errorf(ErrConfigParseDecoder, format, path, err)
				log.Info(err)
				return err
			}
			log.Infof("Config loaded %s file: %s", format, path)
		}
		return nil
	}
}
```

`NewConfigParseDecoder` is a generic configuration parsing function that supports parsing configuration files by specifying the format and decoding function. It accepts three parameters:
- `key`: The path to the configuration file.
- `format`: The format of the configuration file (e.g., JSON, YAML, etc.).
- `decode`: The decoding function responsible for parsing the file content into a specified data structure.

This function parses the file content according to the provided decoding function and stores the result in the passed `Config` object.

The function works by:
- **Opening the file**: It first uses `os.Open` to open the specified configuration file.
- **Decoding data**: It uses the provided decoding function (e.g., `json.NewDecoder`) to decode the file content.
- **Parsing results**: After decoding, the configuration data is filled into the provided `Config` object.

## NewConfigParseArgs

```go
func NewConfigParseArgs() ConfigParseFunc {
	return func(ctx context.Context, conf Config) error {
		log := NewLoggerWithContext(ctx)
		args := []string{}
		// Initialize shorts using struct flag tag
		shorts := newStructShorts(conf.Get(""))
		for _, str := range os.Args[1:] {
			key, val, _ := strings.Cut(str, "=")
			switch {
			case strings.HasPrefix(key, "--"): // Full param
				log.Info("Set OS argument: " + str)
				_ = conf.Set(key[2:], val)
			case len(key) > 1 && key[0] == '-' && key[1] != '-': // Short param
				for _, lkey := range shorts[key[1:]] {
					log.Infof("Set OS short argument: %s --%s=%s",
						key[1:], lkey, val,
					)
					_ = conf.Set(lkey, val)
				}
			default:
				args = append(args, str)
			}
		}
		_ = conf.Set("args", args)
		return nil
	}
}
```

`NewConfigParseArgs` is a configuration parsing function used to parse command-line arguments. It parses the command-line arguments obtained from `os.Args` and sets them in the `Config` object. This function supports both long parameters (starting with `--`) and short parameters (starting with `-`).

- **Long parameters**: Command-line arguments like `--key=value` are parsed and set as configuration items, with the `--` removed and the remaining part used as the key.
- **Short parameters**: Command-line short arguments like `-k=value` are mapped to long parameters using flag tags in the `Config` struct. These short parameters are converted to long ones and set to the corresponding configuration items.
- **Extra parameters**: Command-line arguments without a `-` (e.g., `start`) are treated as extra arguments and stored in the `args` field.

`newStructShorts` uses reflection to scan the `Config` struct for fields with flag tags, mapping short parameters to these fields. This allows conversion from short to long parameters.

## NewConfigParseEnvs

```go
func NewConfigParseEnvs(prefix string) ConfigParseFunc {
	if prefix == "" {
		prefix = DefaultConfigEnvPrefix
	}
	l := len(prefix)
	return func(ctx context.Context, conf Config) error {
		log := NewLoggerWithContext(ctx)
		for _, env := range os.Environ() {
			if strings.HasPrefix(env, prefix) {
				log.Infof("Set OS environment: %s", env)
				k, v, _ := strings.Cut(env, "=")
				if k != "" {
					_ = conf.Set(strings.ToLower(strings.ReplaceAll(k[l:], "_", ".")), v)
				}
			}
		}
		return nil
	}
}
```

`NewConfigParseEnvs` parses system environment variables from `os.Environ()` and sets them in the `Config` object. The function transforms the environment variable names before setting them as configuration items.

- It reads all environment variables from `os.Environ()` and filters those that start with the specified prefix.
- It removes the prefix from the variable name, converts it to lowercase, and replaces underscores (`_`) with dots (`.`) to match the configuration path structure.

Finally, the transformed key-value pairs are set in the configuration using `Config.Set`.

For example, given the following environment variables:

```bash
ENV_EUDORE_NAME=eudore
ENV_EUDORE_DEBUG=true
```

These will be transformed into the following configuration items:

```bash
eudore.name = "eudore"
eudore.debug = "true"
```

> [!WARNING]
> The environment variable paths are all lowercase, and the struct needs to specify an `alias` tag for the `Set` method to work.

## NewConfigParseWorkdir

```go
func NewConfigParseWorkdir(key string) ConfigParseFunc {
	return func(ctx context.Context, conf Config) error {
		dir, ok := conf.Get(key).(string)
		if ok && dir != "" {
			NewLoggerWithContext(ctx).Info(
				"Changing working directory to: " + dir,
			)
			return os.Chdir(dir)
		}
		return nil
	}
}
```

This function is typically used in scenarios where the working directory is specified in the configuration file, allowing the working directory to be dynamically set based on the configuration. It reads a configuration item named `workdir` and sets the program's current working directory to that directory.

For example, if you are running a program in a temporary directory or not in the desired work directory, you can use this function to switch back to the correct working directory.

> [!WARNING]
> `NewConfigParseWorkdir` is typically used after `NewConfigParseJSON` and may not be able to read configuration files located under the `workdir` if the working directory has already changed.

## GetWarp

`GetWarp` provides a wrapper for functions of type `func(string) interface{}` that convert an `interface{}` type into a specified type. You can create a `GetWarp` object from `Config`, then fetch data and convert it to the desired type.

```go
type GetWarp
    func NewGetWarp(fn func(string) interface{}) GetWarp
    func NewGetWarpWithApp(app *App) GetWarp
    func NewGetWarpWithConfig(c Config) GetWarp
    func NewGetWarpWithObject(obj interface{}) GetWarp
    func (fn GetWarp) GetBool(key string, vals ...bool) bool
    func (fn GetWarp) GetBytes(key string) []byte
    func (fn GetWarp) GetFloat32(key string, vals ...float32) float32
    func (fn GetWarp) GetFloat64(key string, vals ...float64) float64
    func (fn GetWarp) GetInt(key string, vals ...int) int
    func (fn GetWarp) GetInt64(key string, vals ...int64) int64
    func (fn GetWarp) GetInterface(key string) interface{}
    func (fn GetWarp) GetString(key string, vals ...string) string
    func (fn GetWarp) GetStrings(key string) []string
    func (fn GetWarp) GetUint(key string, vals ...uint) uint
    func (fn GetWarp) GetUint64(key string, vals ...uint64) uint64
```

By default, `Config` does not support specifying types with `Get`. However, `GetWarp` provides this functionality.

```go
c := eudore.NewGetWarpWithConfig(eudore.NewConfig(nil))
c.GetString("name")
```
