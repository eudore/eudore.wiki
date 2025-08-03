# Eudore Application

`eudore.App` 是 eudore 框架的默认主体`Application`，提供生命周期管理（`context.Context`）和请求处理（`http.Handler`）功能，
并且组合 **Logger**、**Config**、**Client**、**Server**、**Router** 五项基础组件，
本部内容主要定义在 [app.go](https://github.com/eudore/eudore/blob/master/app.go#L26-L40)。

`eudore.App` 通过组合多个组件实现主要功能，内部仅封装少量基础功能，所有内置组件均不依赖 `eudore.App` 类型。
用户可以通过二次组合或重新实现 App 对象，灵活进行自定义扩展。  

内置实现这些功能：
- **全局数据管理**：存储和访问全局配置和组件。
- **生命周期管理**：统一控制对象的启动和销毁。
- **全局中间件注册**：支持添加全局请求中间件，会在路由器匹配之前执行。
- **请求上下文池复用**：通过 `ContextPool` 提高资源利用效率。
- **端口监听管理**：支持 HTTP/HTTPS 服务的启动和管理。
- **非阻塞监听**：支持异步启动服务监听，增强灵活性。
- **配置获取与类型转换**：提供便捷的 `Config` 解析和类型转换功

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

App 对象包含以下组件和属性：
- **context.Context** 和 **context.CancelFunc**：用于管理生命周期整体运行与停止，在 `context` 结束时自动取消所有对象运行。
- **Logger**：实现结构体化日志输出。
- **Config**：实现配置的读写和解析。
- **Router**：实现路由的注册和匹配。
- **Client**：实现客户端创建和发送 HTTP 请求。
- **Server**：实现服务端启动和监听 HTTP 服务。
- **ContextPool**：用于请求上下文(Context)的复用。
- **GetWrap**：封装 Config 提供获得指定类型的值。
- **HandlerFuncs**：保存全局处理函数链。
- **CancelError**：记录应用停止时的错误。
- **Mutex**：用于组件的并发安全访问。
- **Values**：存储自定义组件。

**App** 对象包含以下方法：
- **核心方法**
  - `NewApp`：初始化 App 和默认组件。
  - `Run`：阻塞运行 App，结束时自动卸载所有组件。
  - `ServeHTTP`：实现 `http.Handler` 接口，处理 HTTP 请求。
- **重要方法** 在 App 上提供一些功能。
  - `AddMiddleware`：封装 Router 的 `AddMiddleware` 方法，为全局或路由器添加中间件。
  - `SetValue`：设置组件并管理组件的生命周期。
  - `Value`：获取 App 指定组件实例。 
  - `Err`：获取 App 状态返回的错误。 
- **辅助方法** 只是为了方便使用而包装，不影响功能。
  - `Parse`：封装 Config 的 `Parse` 方法，提供 `context.Context` 参数并处理返回error。
  - `Serve`：封装 Server 的 `Serve` 方法，非阻塞运行服务端监听并处理返回error。
  - `Listen`/`ListenTLS`：监听指定端口，启动 HTTP/HTTPS 服务。

用户可根据需求自定义组合 App，无需完全依赖以上功能。

## NewApp

`eudore.NewApp` 用于初始化 App 对象并设置默认组件。默认组件通过 `SetValue` 方法挂载，
在调用 `SetValue` 方法时，会触发组件的 `Mount` 方法，将 App 的上下文与组件进行管理和绑定。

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

`Run` 方法用于启动 App 并阻塞，等待生命周期结束后依次执行所有组件的 `Unmount` 方法，同时返回运行过程中产生的错误。  

- 在组件的 `Unmount` 方法中，会执行资源清理操作。
- 即使在初始化阶段发生错误，也应最后调用一次 `Run` 方法，以确保所有组件正确卸载，避免直接终止程序导致资源未清理的异常情况。
- 例如：  
  `Logger` 组件关闭日志文件写入，释放资源;   
  `Server` 组件关闭所有监听端口和现有连接;   
  `daemon.Command` 组件删除 PID 文件，清理运行状态。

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

例如下面一个例子完成了App的创建、配置、启动。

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

在上述示例中，即使 `Parse` 方法返回错误，`Run` 方法依然会被调用。
这是因为当 `Parse` 返回错误时，错误会被设置为 `app.CancelError`，并触发取消 App 的阻塞状态。随后，`Run` 方法会直接跳过阻塞过程并执行所有组件的 `Unmount` 方法以完成清理工作。  

> [!TIP]
> 在任何时候 `*eudore.App` 退出时也需要运行 `app.Run()` 执行 `defer app.SetValue` 退出操作。
> 但是在结束后 `app.Logger` 等属性为空，再次使用会触发`panic nil`。

## SetValue

`SetValue` 方法用于设置组件属性，并在设置过程中触发组件的生命周期方法 `Mount` 和 `Unmount`：
- **`anyMount` 函数**  
  调用新组件的 `Mount` 方法，在挂载过程中允许新组件访问旧组件，同时完成新组件与 App 的绑定。
- **`anyUnmount` 函数**  
  调用旧组件的 `Unmount` 方法，卸载时允许旧组件访问新组件，实现数据传递或资源清理。
- **`set` 操作**  
  根据键值对将新组件通过类型断言设置到 App 对象的相应字段。
- **错误处理**  
  当键为 `ContextKeyError` 时，如果设置了非空值，将触发 `CancelFunc` 方法以终止 App 的运行。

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

借助 `anyUnmount` 接口，可以将 `func(context.Context)` 函数转换为 `eudore.Unmounter`，以便在 `App` 结束时执行 Hook 操作。

以下是一个示例：
```go
	app.SetValue(eudore.NewContextKey("unmounter-hook"), eudore.Unmounter(func(context.Context) {
		app.Info("stop hook")
	}))
```

通过这种方式，可以管理应用生命周期中的清理或收尾逻辑，实现结束时的自定义 Hook 操作。

> [!TIP]
> 使用 `anyUnmount` 接口时，确保每个 Hook 对应的 `Context Key` 必须是唯一的。否则，设置新的 Hook 时会覆盖旧的 Hook，并导致旧的 Hook 被卸载并提前执行。
> 使用 `anyUnmount` 接口时，多个 Hook 的卸载顺序为加载顺序的倒序。也就是说，后注册的 Hook 会优先被卸载。

## Value

`Value` 和 `Err` 方法封装了 `context.Context` 的功能，并通过互斥锁（`Mutex`）安全读取 App 数据：
- **`Value` 方法**  
  根据指定的 `key` 返回对应的组件或值。支持获取预定义组件（如 `Logger`、`Config` 等）以及 `App.Values` 中的自定义键值对。  
  如果未找到匹配项，则调用 `context.Context.Value` 方法返回结果。

- **`Err` 方法**  
  用于获取 App 结束时的错误。  
  如果 App 的 `CancelError` 字段不为空，则返回该错误；否则返回 `context.Context.Err()` 的错误。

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

例如，通过以下代码判断 App 是否发生错误：  

```go
app.Parse()
if app.Err() != nil {
    // ...
}
app.Run()
```

此代码先调用 `Parse` 方法执行配置解析，然后使用 `Err` 方法检查 App 是否存在错误，若有错误则直接退出逻辑。

> [!WARNING]
> 虽然存在错误时可以 `return`，但是还是需要运行 `app.Run()` 执行退出操作。

## ServeHTTP

App 实现了 `http.Handler` 接口，`ServeHTTP` 方法用于处理 HTTP 请求。其核心流程如下：
1. **复用 `Context` 对象**
  - `ContextPool` 基于 **sync.Pool** 实现 `eudore.Context` 的内存复用。
  - **注意**：`Context` 复用限制了其异步使用，可能因 **sync.Pool** 回收导致并发问题。
    - 解决方法：重新定义 `http.Handler` 接口以禁用内存复用，或复制 `Context` 以支持异步操作。

2. **初始化和处理**
  - 调用 `Context.Reset` 初始化 `Context` 对象。
  - 设置全局中间件和默认处理函数链 (`App.HandlerFuncs`)。
  - 调用 `Context.Next` 启动处理流程。

3. **全局中间件链**
  - `App.HandlerFuncs` 包含 **全局中间件** 和 `app.serveContext` 方法。
  - 全局中间件优先执行，`app.serveContext` 最后处理路由匹配结果。

4. **路由匹配与二次处理**
  - 在 `app.serveContext` 方法中执行路由匹配，并根据匹配结果更新 `Context` 的处理函数链。
  - 此方式确保全局中间件在路由匹配之前执行。

5. **资源回收**
  - 在请求结束后，将 `Context` 对象归还 **sync.Pool**，供后续复用。

```go
// serveContext 实现处理请求上下文函数。
func (app *App) serveContext(ctx Context) {
	ctx.SetHandler(-1, app.Router.Match(ctx.Method(), ctx.Path(), ctx.Params()))
	ctx.Next()
}

// ServeHTTP 方法实现http.Handler接口，处理http请求。
//
// 创建并初始化一个Context，然后设置app.HandlerFuncs为Context的处理者处理全局中间件链，
// 在app.HandlerFuncs最后一次处理时，调用了app.serveContext方法，
// 使用app.Router匹配出这个请求的路由中间件和路由处理函数进行二次请求处理。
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
> serveContext中Next方法可以删除；保留时更清晰显示调用栈。

## AddMiddleware

`AddMiddleware` 方法用于添加中间件，其行为取决于第一个参数：  

- 如果第一个参数为字符串 `"global"`，则将中间件作为全局请求中间件添加到 **App**：
  - 全局中间件添加到 `app.HandlerFuncs` 最后一个函数之前，最后一个函数一定是 `app.serveContext` 方法，用于处理 `Router` 匹配结果。
  - 使用 `NewHandlerExtenderWithContext` 创建请求处理函数。
  - 全局中间件在 `Router` 匹配之前执行，影响所有请求。
- 否则，等效于调用 `app.Router.AddMiddleware` 方法，将中间件添加到路由器中。  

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

`Parse` 方法在 `Config.Parse` 方法的基础上包装：
- 使用 App 本身作为 `context.Context`，调用 `Config.Parse` 方法解析配置。
- 如果解析返回错误，将错误设置到 `ContextKeyError`，并终止 App 的运行。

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

`Listen` 和 `ListenTLS` 方法用于监听指定地址并启动服务，都使用 `ServerListenConfig.Listen` 方法实现监听端口，
**ServerListenConfig** 对象统一封装了各种选项的端口监听。

`Parse` 方法在 `Server.Serve` 方法的基础上包装，使用go异步监听和使用**App**处理返回错误。

```go
// Listen 方法监听一个http端口。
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

// ListenTLS 方法监听一个https端口，如果默认开启h2。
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

// Serve 方法非阻塞启动一个Server监听，并使用app处理监听结束返回错误。
func (app *App) Serve(ln net.Listener) {
	srv := app.Server
	go func() {
		app.SetValue(ContextKeyError, srv.Serve(ln))
	}()
}
```

## 自定义扩展

App 通过组合多个组件实现功能，同时保留扩展性。  
用户可以通过组合 App 定义自定义类型，并新增属性和方法。

例如：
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

完整示例参考： [appFull.go](https://github.com/eudore/eudore/blob/master/_example/appFull.go)

通过这种方式，可以轻松扩展 App 的功能，实现特定场景的定制化需求。