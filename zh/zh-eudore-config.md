# Config

`Config` 接口使用 `Get` / `Set` 方法通用读写数据，实现 `ParseOption` 和 `Parse` 来解析数据。

内置实现这些功能：
- 使用自定义struct或map作为数据存储
- 支持Lock并发安全
- 基于字符串路径层次访问属性
- 自定义配置解析函数
- 解析json或自定义文件
- 解析命令行长短参数
- 解析Env环境变量
- 解析.env环境文件
- 加载Een覆盖默认全局变量
- 切换工作目录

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
	// If the parsing funcs returns error, it stops parsing and returns error.
	Parse(ctx context.Context) error
}

// ConfigParseFunc defines the [Config] parsing function.
//
// [context.Context] will trigger [DefaultConfigParseTimeout] when parsing.
//
// You can use [Config] to modify the configuration when parsing.
type ConfigParseFunc func(context.Context, Config) error
```

## NewConfig

```go
// configStd 使用结构体或 map 存储配置信息，
// 并通过属性或 [reflect] 进行读取和写入操作。
type configStd struct {
    Data  any               `alias:"data"`
    Map   map[string]any    `alias:"map"`
    Funcs []ConfigParseFunc `alias:"funcs"`
    Err   error             `alias:"err"`
    Lock  rwLocker          `alias:"lock"`
}

func NewConfig(data any) Config {
    if data == nil {
        data = make(map[string]any) // 默认值为空 map
    }

    // 判断 data 是否实现了 rwLocker 接口
    mu, ok := data.(rwLocker)
    if !ok {
        mu = &sync.RWMutex{} // 默认使用内置的 RWMutex
    }

    m, _ := data.(map[string]any)
    return &configStd{
        Data:  data,
        Map:   m,
        Funcs: append([]ConfigParseFunc{}, DefaultConfigAllParseFunc...), // 默认解析函数
        Lock:  mu,
    }
}
```

`NewConfig` 函数用于创建一个新的配置实例。
该函数支持通过传递 `any` 类型的参数来指定配置数据，
数据可以是struct或 map 类型。
如果未传入参数，则默认使用空的 `map[string]any` 类型作为配置数据。

在初始化时，`NewConfig` 会尝试断言传入的 data 是否实现了 `RWLocker` 接口。
若实现了，则使用传入的锁；否则，创建一个内置的 sync.RWMutex 锁来确保数据的并发访问安全。

```go
// 定义一个配置结构体
type Config struct {
    sync.RWMutex
    Name string
}

// 创建配置实例
conf := &Config{}
c := NewConfig(conf)

// 使用并发访问配置
go c.Get("Name") // 访问1
conf.RLock()      // 访问2
_ = conf.Name
conf.Unlock()
```

最后复制 `DefaultConfigAllParseFunc` 保存的内置配置解析函数。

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

在`Get` / `Set` 方法中，每次操作都会使用 `Lock` 方法来保证数据的并发安全。

当 key 是空字符串时，`Get` / `Set` 方法将直接操作 Data 本体。

每次访问数据时，`Get` / `Set` 会根据数据类型（map[string]any 或 struct）来选择合适的访问方式。
对于 map 类型，使用 map[key] 访问；
对于结构体类型，使用 `GetAnyByPath` 或 `SetAnyByPath` 方法进行访问。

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
				// 记录解析错误时的日志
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

`ParseOption` 方法用于配置解析函数的追加和清空。
调用时，可以通过传递多个 `ConfigParseFunc` 来扩展解析逻辑，
或者通过传递 nil 来清空所有解析函数。

`Parse` 方法执行所有已配置的解析函数。
如果解析过程中出现错误，会记录错误信息并停止解析。
如果所有解析函数成功执行，Parse 方法会记录解析完成的日志。

解析的 `context.Context` 在 `DefaultConfigParseTimeout` 之后超时取消。

你可以将其他初始化函数也封装成 `ConfigParseFunc` 类型，并加入到解析链中，
确保在配置解析时能够顺序执行这些初始化操作，完成整个程序的全部初始化工作。

## NewConfigParseDefault

```go
func NewConfigParseDefault() ConfigParseFunc {
	return func(_ context.Context, _ Config) error {
		// 从环境变量中初始化默认全局变量
		parseEnvDefault(&DefaultConfigParseTimeout, "CONFIG_PARSE_TIMEOUT")
		parseEnvDefault(&DefaultContextMaxApplicationFormSize, "CONTEXT_MAX_APPLICATION_FORM_SIZE")
		parseEnvDefault(&DefaultContextMaxMultipartFormMemory, "CONTEXT_MAX_MULTIPART_FORM_MEMORY")
		parseEnvDefault(&DefaultHandlerEmbedCacheControl, "HANDLER_EMBED_CACHE_CONTROL")
		parseEnvDefault(&DefaultHandlerEmbedTime, "HANDLER_EMBED_TIME")

		// 其他配置...
		return nil
	}
}
```


`NewConfigParseDefault` 是一个返回 `ConfigParseFunc` 类型的函数。
这个解析函数主要用于从环境变量中读取配置信息，并将这些值解析到默认的全局变量中。
具体完整ENV映射参考函数注释。

例如，`DefaultHandlerEmbedTime` 变量的值可以通过环境变量进行设置。
当部署到多个实例时，需要CI/CD 或编译参数来传递相同的时间值，
确保 embed 文件返回的时间一致，
以便 304 Not Modified 缓存机制能够正常工作。
这种方式依赖于集群环境变量，以便所有实例都能使用一致的配置。

当然，除了直接使用环境变量初始化配置外，你也可以选择将环境变量解析到自定义配置对象中，
然后再手动覆盖默认的全局变量值。
这种方式提供了更大的灵活性，适用于更复杂的配置需求。

## NewConfigParseEnvFile

`NewConfigParseEnvFile` 函数用于解析 ENV 文件，
并将解析得到的环境变量通过 `os.Setenv` 设置到进程中。
此函数特别适用于处理包含多行值的 ENV 配置。

如果环境变量值的第一个字符是 '，则表示该值是一个多行字符串。
直到遇到另一个 ' 为止，所有行都被视为该变量的值。
多行值中的 \r\n 会被替换为 \n，并使用 `TrimSpace` 清除多余的空白字符。

ENV 文件格式：
- 普通键值对，设置环境变量，如 EUDORE_NAME=eudore。
- 空值，删除环境变量，可以通过 EUDORE_DEBUG= 来表示。
- 多行字符串，使用 '' 包裹值，示例为私钥内容。

example:
```env
EUDORE_NAME=eudore
EUDORE_DEBUG=
EUDORE_KEY='
-----BEGIN RSA PRIVATE KEY-----
-----END RSA PRIVATE KEY-----
'
```

##  NewConfigParseJSON/NewConfigParseDecoder

```go
func NewConfigParseJSON(key string) ConfigParseFunc {
	fn := NewConfigParseDecoder(key, "json",
		func(reader io.Reader, data any) error {
			return json.NewDecoder(reader).Decode(data)
		},
	)
	// update func name
	return func(ctx context.Context, conf Config) error {
		return fn(ctx, conf)
	}
}
```

`NewConfigParseJSON` 是用于解析 JSON 配置文件的函数。
它通过封装 `NewConfigParseDecoder` 函数来实现 JSON 解析，
并通过传递一个自定义的解码器函数来处理具体的解码逻辑。

`json.NewDecoder(reader).Decode(data)` 被传入解码函数中，负责将文件内容解码为配置数据。

```go
func NewConfigParseDecoder(key, format string, decode func(io.Reader, any) error) ConfigParseFunc {
	return func(ctx context.Context, conf Config) error {
		log := NewLoggerWithContext(ctx)
		log.Infof("config read %s file by key: %s", format, key)
		for _, path := range getConfigPath(conf, key) {
			path = strings.TrimSpace(path)
			file, err := os.Open(path)
			if err != nil {
				if !os.IsNotExist(err) {
					log.Warningf("config ignored file: %s", err)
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
			log.Infof("config load %s file: %s", format, path)
		}
		return nil
	}
}
```
`NewConfigParseDecoder` 是一个通用的配置解析函数，支持通过指定格式和解码函数来解析配置文件。它接受三个参数：
- key：配置文件的路径。
- format：配置文件的格式（如 json、yaml 等）。
- decode：解码函数，负责将文件内容解析到指定的数据结构中。
该函数会根据提供的解码函数解析文件内容，然后将结果存储到传入的 `Config `对象中。

工作原理：
- 打开文件：首先使用 `os.Open` 打开指定的配置文件。
- 解码数据：通过提供的解码函数（如 `json.NewDecoder` 或其他格式的解码器）来解析文件内容。
- 解析结果：解析后，配置数据将被填充到 Config 对象中。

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
			case strings.HasPrefix(key, "--"): // full param
				log.Info("set os argument: " + str)
				_ = conf.Set(key[2:], val)
			case len(key) > 1 && key[0] == '-' && key[1] != '-': // short param
				for _, lkey := range shorts[key[1:]] {
					log.Infof("set os short argument: %s --%s=%s",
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

`NewConfigParseArgs` 是一个用于解析命令行参数的配置解析函数。
它将通过 `os.Args` 获取的命令行参数解析并设置到 `Config` 对象中。
该函数支持长参数（以 -- 开头）和短参数（以 - 开头）。

- 长参数：命令行中的长参数（例如 --key=value）会被解析，并通过 `Config.Set` 方法设置为配置项。参数中的 -- 会被移除，剩余部分作为配置项的键。
- 短参数：命令行中的短参数（例如 -k=value）会根据配置结构体中的 flag 标签进行映射。短参数会被转换为长参数并设置到对应的配置项中。
- 额外参数：没有 - 的命令行参数（例如 start）会被当作额外的参数（args）存储到配置中。

`newStructShorts` 会使用反射扫描 `Config` 结构体的字段，
查找具有 flag 标签的字段，并将短参数映射到这些字段。
这样，可以将命令行中的短参数转换为对应的长参数。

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
				log.Infof("set os environment: %s", env)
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

`NewConfigParseEnvs` 将系统环境变量 `os.Environ` 解析并设置到 Config 对象中。
该函数将环境变量的名称按照一定规则转换后设置为配置项。

从 `os.Environ()` 中读取所有环境变量，并筛选出以指定 prefix 开头的变量。
移除环境变量名中的前缀，并将其余部分转换为小写。
将环境变量名中的下划线 (\_) 替换为点 (.)，以适配配置项的路径结构。

最后将转换后的键值对通过 `Config.Set` 方法设置到配置中。

假设存在以下环境变量：

```bash
ENV_EUDORE_NAME=eudore
ENV_EUDORE_DEBUG=true
```

上述环境变量将会转换为配置项：

```bash
eudore.name = "eudore"
eudore.debug = "true"
```

注意：env 转换后的路径全部为小写，struct需要指定 'alias' 标签用于Set方法使用。

## NewConfigParseWorkdir

```go
func NewConfigParseWorkdir(key string) ConfigParseFunc {
	return func(ctx context.Context, conf Config) error {
		dir, ok := conf.Get(key).(string)
		if ok && dir != "" {
			NewLoggerWithContext(ctx).Info(
				"changes working directory to: " + dir,
			)
			return os.Chdir(dir)
		}
		return nil
	}
}
```

该函数通常用于配置文件中指定工作目录的场景，允许根据配置动态设置工作目录。
读取一个名为 workdir 的配置项，将程序的当前工作目录设置为该目录。

例如：go run启动程序可能在临时目录，或程序启动时位置不是workdir，这样可以通过改工作目录恢复正常。

注意：`NewConfigParseWorkdir`默认在`NewConfigParseJSON`之后，可能无法读取workdir下的配置文件。

## GetWarp

GetWarp提供封装`func(string) interface{}`类型函数实现，
转换一个`interface{}`类型为指定类型，
可以通过`Config`创建GetWarp对象，然后获取数据并转换类型。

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

默认`Config`不支持Get指定类型，但通过`GetWarp`可以提供。

```go
c := eudore.NewGetWarpWithConfig(eudore.NewConfig(nil))
c.GetString("name")
```