# Eudore Application

`eudore.App` is the default Application in the Eudore framework.
It provides lifecycle management (`context.Context`) and request handling (`http.Handler`) capabilities,
and it composes five core components: **Logger**, **Config**, **Client**, **Server**, and **Router**.
This part is primarily defined in [app.go](https://github.com/eudore/eudore/blob/master/app.go#L26-L40).

`eudore.App` achieves its main functionality by composing multiple components. Internally, it only wraps a minimal set of base features,
and none of the built-in components depend on the `eudore.App` type.
Users can extend and customize the App object by recomposing or reimplementing it.

Built-in features include:

- **Global data management**: Store and access global configuration and components.
- **Lifecycle management**: Unified control over object startup and shutdown.
- **Global middleware registration**: Support for adding global request middleware, which runs before router matching.
- **Request context pool**: Use of `ContextPool` to improve resource utilization.
- **Port listening management**: Support for starting and managing HTTP/HTTPS servers.
- **Non-blocking listener startup**: Support for asynchronously starting listeners for added flexibility.
- **Configuration parsing and type conversion**: Convenient `Config` access with automatic type conversion.

```golang
type App struct {
	context.Context    `alias:"context"`
	context.CancelFunc `alias:"cancelfunc"`
	Logger             `alias:"logger"`
	Config             `alias:"config"`
	Router             `alias:"router"`
	Client             `alias:"client"`
	Server             `alias:"server"`
	GetWrap            `alias:"getwrap"`
	HandlerFuncs       `alias:"handlerfuncs"`
	ContextPool        *sync.Pool `alias:"contextpool"`
	CancelError        error      `alias:"cancelerror"`
	Mutex              sync.Mutex `alias:"mutex"`
	Values             []any      `alias:"values"`
}
```

The App object includes the following components and properties:

- **context.Context** and **context.CancelFunc**: Used for managing lifecycle control and shutdown. When the context ends, all associated components stop automatically.
- **Logger**: Provides structured logging.
- **Config**: Handles reading, writing, and parsing of configuration data.
- **Router**: Registers and matches routes.
- **Client**: Creates and sends HTTP client requests.
- **Server**: Starts and listens to HTTP services on the server side.
- **ContextPool**: Reuses request context (Context) objects.
- **GetWrap**: Wraps the Config to retrieve values of specific types.
- **HandlerFuncs**: Stores the global handler function chain.
- **CancelError**: Records the error when the application stops.
- **Mutex**: Ensures thread-safe access to components.
- **Values**: Stores custom user-defined components.

The App object provides the following methods:
- **Core Methods**
  - `NewApp`: Initializes the App and its default components.
  - `Run`: Runs the App in blocking mode and automatically shuts down all components when finished.
  - `ServeHTTP`: Implements the `http.Handler` interface to handle HTTP requests.
- **Important Methods** that extend App functionality:
  - `AddMiddleware`: Wraps the Router's `AddMiddleware` method to register middleware globally or for specific routers.
  - `SetValue`: Sets a component and manages its lifecycle.
  - `Value`: Retrieves a specific component instance from App.
  - `Err`: Returns the error that caused the App to stop.
- **Helper Methods** are convenience wrappers that do not change functionality:
  - `Parse`: Wraps the Config's `Parse` method, injecting `context.Context` and handling the returned error.
  - `Serve`: Wraps the Server's `Serve` method to start HTTP servers non-blockingly and handle errors.
  - `Listen` / `ListenTLS`: Listen on specified ports and launch HTTP/HTTPS services.

Users may customize and compose the App as needed without relying fully on these built-in features.

## NewApp

`eudore.NewApp` is used to initialize an `App` object and set up default components.
The default components are mounted using the `SetValue` method.
When `SetValue` is called, it triggers the `Mount` method of the component,
binding and managing the component with the application's context.

```go
func NewApp() *App {
	app := &App{}
	app.GetWrap = NewGetWrapWithApp(app)
	app.HandlerFuncs = HandlerFuncs{app.serveContext}
	app.Context, app.CancelFunc = context.WithCancel(context.Background())
	app.SetValue(ContextKeyLogger, NewLogger(nil))
	app.SetValue(ContextKeyConfig, NewConfig(nil))
	app.SetValue(ContextKeyRouter, NewRouter(nil))
	app.SetValue(ContextKeyClient, NewClient())
	app.SetValue(ContextKeyServer, NewServer(nil))
	app.SetValue(ContextKeyContextPool, NewContextBasePool(app))
	return app
}
```

## Run

The `Run` method starts the `App` and blocks execution, waiting until the lifecycle ends.
It then sequentially calls the `Unmount` method of each component and returns any error encountered during runtime.

- The `Unmount` method of a component is responsible for performing cleanup operations.
- Even if an error occurs during the initialization phase, 
  you should still call the `Run` method at the end to ensure all components are properly unmounted. 
  This prevents abnormal situations caused by unclean termination, such as unreleased resources.
- For example:  
  The `Logger` component closes log file writers and releases resources.  
  The `Server` component shuts down all listening ports and existing connections.  
  The `daemon.Command` component removes the PID file and clears the runtime state.

```go
func (app *App) Run() error {
	defer app.SetValue(ContextKeyLogger, nil)
	defer app.SetValue(ContextKeyConfig, nil)
	defer app.SetValue(ContextKeyRouter, nil)
	defer app.SetValue(ContextKeyClient, nil)
	defer app.SetValue(ContextKeyServer, nil)
	defer func() {
		for i := len(app.Values) - 2; i > -1; i -= 2 {
			app.SetValue(app.Values[i], nil)
		}

		log := app.WithField(ParamDepth, 2)
		if errors.Is(app.Err(), context.Canceled) {
			log.Info("eudore app context canceled")
		} else {
			log.Fatal("eudore app error:", app.Err())
		}
	}()
	<-app.Done()
	return app.Err()
}
```

For example, the following snippet completes the creation, configuration, and startup of an App instance.

```go
func main() {
	app := apps.NewApp()
	app.ParseOption(
		website.NewParseWebsite(app),
		storage.NewParseStorage(app),
		daemon.NewParseSignal(),
	)
	app.Parse()
	app.Run()
}
```

In the example above, the `Run` method is still called even if the `Parse` method returns an error.
This is because when `Parse` returns an error, the error is assigned to `app.CancelError`,
which triggers the cancellation of the App's blocking state.
Subsequently, the `Run` method skips the blocking phase and directly proceeds to execute the `Unmount` method of each component for cleanup.

> [!TIP]
> Whenever `*eudore.App` exits, you should still run `app.Run()` to ensure the deferred `app.SetValue` cleanup operations are executed.
> However, after shutdown, properties such as `app.Logger` may be `nil`, and accessing them may cause a `panic nil`.

## SetValue

The `SetValue` method sets a component property and triggers its lifecycle methods `Mount` and `Unmount` during the process:
- **`anyMount` function**  
  Calls the new component’s `Mount` method. During mounting, the new component can access the old one and complete its binding with the `App`.
- **`anyUnmount` function**  
  Calls the old component’s `Unmount` method. During unmounting, the old component can access the new one, enabling data transfer or resource cleanup.
- **`set` operation**  
  Uses type assertions based on the key to assign the new component to the corresponding field in the `App` object.
- **Error handling**  
  When the key is `ContextKeyError` and a non-nil value is set, it triggers the `CancelFunc` to terminate the App’s execution.

```go
func (app *App) SetValue(key, val any) {
	anyMount(app, val)
	defer anyUnmount(app, app.Value(key))
	app.Mutex.Lock()
	defer app.Mutex.Unlock()
	switch key {
	case ContextKeyLogger:
		app.Logger, _ = val.(Logger)
	case ContextKeyConfig:
		app.Config, _ = val.(Config)
	case ContextKeyClient:
		app.Client, _ = val.(Client)
	case ContextKeyServer:
		app.Server, _ = val.(Server)
	case ContextKeyRouter:
		app.Router, _ = val.(Router)
	case ContextKeyContextPool:
		app.ContextPool, _ = val.(*sync.Pool)
	case ContextKeyError:
		if val != nil {
			err, ok := val.(error)
			if !ok {
				err = fmt.Errorf("%v", val)
			}
			app.CancelError = err
			app.CancelFunc()
		}
	default:
		for i := 0; i < len(app.Values); i += 2 {
			if app.Values[i] == key {
				app.Values[i+1] = val
				return
			}
		}
		app.Values = append(app.Values, key, val)
	}
}

func anyMount(ctx context.Context, i any) {
	loader, ok := i.(interface{ Mount(ctx context.Context) })
	if ok {
		loader.Mount(ctx)
	}
}
func anyUnmount(ctx context.Context, i any) {
	closer, ok := i.(interface{ Unmount(ctx context.Context) })
	if ok {
		closer.Unmount(ctx)
	}
}
```

Using the `anyUnmount` interface, a `func(context.Context)` function can be converted into an `eudore.Unmounter`,
enabling custom hook execution when the `App` shuts down.

Example:

```go
app.SetValue(eudore.NewContextKey("unmounter-hook"), eudore.Unmounter(func(context.Context) {
	app.Info("stop hook")
}))
```

This allows you to manage cleanup or finalization logic as part of the application's lifecycle,
enabling custom hook behavior during shutdown.

> [!TIP]
> When using the `anyUnmount` interface, make sure each hook uses a unique context key. 
  Otherwise, setting a new hook will overwrite the old one, which causes the old hook to be unmounted and executed prematurely.
> When using the `anyUnmount` interface, multiple hooks are unmounted in everse order of registration. 
  In other words, the most recently registered hook will be unmounted first.

## Value

The `Value` and `Err` methods wrap `context.Context` functionality and use a mutex to safely access `App` data:
- **`Value` method**  
  Returns the component or value corresponding to the given `key`. 
  It supports access to predefined components (e.g., `Logger`, `Config`, etc.) as well as custom key-value pairs stored in `App.Values`. 
  If no match is found, it falls back to calling `context.Context.Value`.
- **`Err` method**  
  Retrieves the error that caused the `App` to terminate. 
  If `App.CancelError` is not `nil`, that error is returned; otherwise, the result of `context.Context.Err()` is returned.


```go
// Value method gets the specified key value from the App.
func (app *App) Value(key any) any {
	app.Mutex.Lock()
	defer app.Mutex.Unlock()
	switch key {
	case ContextKeyApp:
		return app
	case ContextKeyAppCancel:
		return app.CancelFunc
	case ContextKeyLogger:
		return app.Logger
	case ContextKeyConfig:
		return app.Config
	case ContextKeyClient:
		return app.Client
	case ContextKeyServer:
		return app.Server
	case ContextKeyRouter:
		return app.Router
	case ContextKeyAppValues:
		vals := make([]any, 0, 12+len(app.Values))
		vals = append(vals,
			ContextKeyApp, app,
			ContextKeyLogger, app.Logger,
			ContextKeyConfig, app.Config,
			ContextKeyRouter, app.Router,
			ContextKeyClient, app.Client,
			ContextKeyServer, app.Server,
		)
		vals = append(vals, app.Values...)
		return vals
	}
	for i := 0; i < len(app.Values); i += 2 {
		if app.Values[i] == key {
			return app.Values[i+1]
		}
	}
	return app.Context.Value(key)
}

// Err method returns an error at the end of the App Context.
func (app *App) Err() error {
	app.Mutex.Lock()
	defer app.Mutex.Unlock()
	if app.CancelError != nil {
		return app.CancelError
	}
	return app.Context.Err()
}
```

For example, you can check whether the `App` encountered an error with the following code:

```go
app.Parse()
if app.Err() != nil {
    // ...
}
app.Run()
```

This code first calls the `Parse` method to perform configuration parsing,
then checks for any errors in the `App` using the `Err` method.
If an error is present, the logic exits early.

> [!WARNING]
> Even if you return early due to an error, you should **still call `app.Run()`** to execute the proper shutdown and cleanup logic.

## ServeHTTP

The App implements the `http.Handler` interface, and the `ServeHTTP` method handles incoming HTTP requests.
Its core flow is as follows:
1. **Reuse the `Context` object**
   - `ContextPool` uses **sync.Pool** to enable memory reuse of `eudore.Context`.
   - **Note**: Reusing `Context` restricts its use in asynchronous operations and may cause concurrency issues due to `sync.Pool` recycling.
     - **Solution**: Redefine the `http.Handler` interface to disable reuse, or clone the `Context` to enable safe asynchronous operations.
2. **Initialization and handling**
   - Call `Context.Reset` to initialize the context.
   - Set up global middleware and the default handler chain (`App.HandlerFuncs`).
   - Invoke `Context.Next` to start the processing chain.
3. **Global middleware chain**
   - `App.HandlerFuncs` includes **global middleware** and the `app.serveContext` method.
   - Global middleware runs first, followed by `app.serveContext` which handles route matching.
4. **Route matching and secondary handling**
   - Inside `app.serveContext`, routing is performed and the matched route's handler chain is assigned to the context.
   - This design ensures that global middleware is executed **before** route matching.
5. **Resource recycling**
   - After the request is complete, the `Context` object is returned to the **sync.Pool** for reuse in future requests.

```go
// serveContext handles the request context.
func (app *App) serveContext(ctx Context) {
	ctx.SetHandler(-1, app.Router.Match(ctx.Method(), ctx.Path(), ctx.Params()))
	ctx.Next()
}

// ServeHTTP implements the http.Handler interface and processes HTTP requests.
//
// It creates and initializes a Context, then assigns app.HandlerFuncs as the global middleware chain.
// During the final stage of app.HandlerFuncs execution, app.serveContext is called,
// which uses app.Router to match the request and perform secondary handling with route middleware and handlers.
func (app *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pool := app.ContextPool
	ctx := pool.Get().(Context)
	ctx.Reset(w, r)
	ctx.SetHandlers(-1, app.HandlerFuncs)
	ctx.Next()
	pool.Put(ctx)
}
```

> [!TIP]
> The `Next()` call inside `serveContext` can be omitted. 
  However, keeping it helps make the call stack more explicit and easier to trace.

## AddMiddleware

The `AddMiddleware` method is used to add middleware, and its behavior depends on the **first argument**:
- If the first argument is the string `"global"`, the middleware is added as a **global request middleware** to the **App**:
  - Global middleware is inserted before the last function in `app.HandlerFuncs`, which is always `app.serveContext`—responsible for handling the result of `Router` matching.
  - `NewHandlerExtenderWithContext` is used to create the request handler functions.
  - Global middleware executes **before** `Router` matching and applies to **all requests**.
- Otherwise, the call is equivalent to invoking `app.Router.AddMiddleware`, adding the middleware directly to the router.

```go
func (app *App) AddMiddleware(hs ...any) error {
	if len(hs) > 1 {
		name, ok := hs[0].(string)
		if ok && name == "global" {
			hs := NewHandlerExtenderWithContext(app).CreateHandlers("", hs[1:])
			app.WithField(ParamDepth, 1).Info("register app global middleware:", hs)
			app.HandlerFuncs = NewHandlerFuncsCombine(
				app.HandlerFuncs[0:len(app.HandlerFuncs)-1],
				append(hs, app.HandlerFuncs[len(app.HandlerFuncs)-1]),
			)
			return nil
		}
	}
	return app.Router.AddMiddleware(hs...)
}
```

## Parse

The `Parse` method is a wrapper around `Config.Parse` and behaves as follows:
- It uses the `App` itself as the `context.Context` and invokes the `Config.Parse` method to parse the configuration.
- If an error is returned during parsing, the error is assigned to `ContextKeyError`, which triggers the termination of the `App`.

```go
func (app *App) Parse() error {
	err := app.Config.Parse(app)
	if err != nil {
		app.SetValue(ContextKeyError, err)
	}
	return app.Err()
}
```

## ListenTLS / Listen

The `Listen` and `ListenTLS` methods are used to listen on a specified address and start the server.
Both use the `ServerListenConfig.Listen` method to open the listening port.
The **ServerListenConfig** object provides a unified wrapper for port listening with various configuration options.

The `Serve` method is a wrapper around `Server.Serve`,
launching the server asynchronously using `go`, and using the **App** to handle any returned errors.

```go
// The Listen Method to listen to an http port.
func (app *App) Listen(addr string) error {
	conf := ServerListenConfig{
		Addr: addr,
	}
	ln, err := conf.Listen()
	if err != nil {
		app.Error(err)
		return err
	}
	app.WithField(ParamDepth, 1).Infof("listen http in %s %s",
		ln.Addr().Network(), ln.Addr().String())
	app.Serve(ln)
	return nil
}

// The ListenTLS method listens to an https port if h2 is enabled by default.
func (app *App) ListenTLS(addr, key, cert string) error {
	conf := ServerListenConfig{
		Addr:     addr,
		HTTPS:    true,
		HTTP2:    true,
		Keyfile:  key,
		Certfile: cert,
	}
	ln, err := conf.Listen()
	if err != nil {
		app.Error(err)
		return err
	}
	app.WithField(ParamDepth, 1).Infof("listen https in %s %s, host name: %v",
		ln.Addr().Network(), ln.Addr().String(), conf.Certificate.DNSNames)
	app.Serve(ln)
	return nil
}

// The Serve method starts a Server listener in a non-blocking manner and uses
// the app to process the error returned when the listener ends.
func (app *App) Serve(ln net.Listener) {
	srv := app.Server
	go func() {
		app.SetValue(ContextKeyError, srv.Serve(ln))
	}()
}
```

## Customizing and Extending the App

The App achieves its functionality by composing multiple components while maintaining extensibility.
Users can define custom types by embedding the App, and add new properties and methods as needed.

example:
```go
type App struct {
	*eudore.App
	*Config
	Database *sql.DB
}

type Config struct {
	Workdir string
	Pidfile string
	Command string
	Logger  *eudore.LoggerConfig
	Server  *eudore.ServerConfig
	Client  *eudore.ClientOption
	Listen  *eudore.ServerListenConfig
	Name string `alias:"name" json:"name"`
}

func NewApp() *App {
	app := &App{
		App: eudore.NewApp(),
		Config: &Config{
			Name: "eudore",
			Logger: &eudore.LoggerConfig{
				Stdout:   true,
				StdColor: true,
			},
			Listen: &eudore.ServerListenConfig{
				Addr: ":8088",
			},
		},
	}
	app.SetValue(eudore.ContextKeyConfig, eudore.NewConfig(app.Config))
	return app
}
```

A complete example can be found at: [appFull.go](https://github.com/eudore/eudore/blob/master/_example/appFull.go)

This approach allows for easy extension of the `App`'s functionality to meet specific customization needs.