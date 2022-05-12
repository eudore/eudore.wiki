# Application

app作为eudore框架的主体存在，提供生命周期(context.Context)和请求处理(http.Handler)功能，额外组合Logger、Config、Database、Client、Server、Router六点基础组件，分别对应日志、配置、数据库、服务端、客户端、路由器六块功能。

生命周期负责整体停止运行，在Context结束后一层层对象全部停止；配置负责保存全局配置对象；日志负责日志输出；服务负责启动监听处理连接；路由负责请求匹配和处理注册；请求上下文提供基本的请求处理方法。

额外的属性GetWarp、HandlerFuncs、ContextPool对应Config值类型转换、全局处理函数、请求上下文池，除此之外没有其他额外的配置属性，**App定义及其简单，具体参考[源码](https://github.com/eudore/eudore/blob/master/app.go#L49)**。

App对象定义：

```golang
type App struct {
    context.Context    `alias:"context"`
    context.CancelFunc `alias:"cancelfunc"`
    Logger             `alias:"logger"`
    Config             `alias:"config"`
    Database           `alias:"database"`
    Client             `alias:"client"`
    Server             `alias:"server"`
    Router             `alias:"router"`
    GetWarp            `alias:"getwarp"`
    HandlerFuncs       HandlerFuncs `alias:"handlerfuncs"`
    ContextPool        *sync.Pool   `alias:"contextpool"`
    CancelError        error        `alias:"cancelerror"`
    cancelMutex        sync.Mutex
    Values             []interface{}
}
```

App api列表：

```godoc
type App
    func NewApp() *App
    func (app *App) AddMiddleware(hs ...interface{}) error
    func (app *App) Err() error
    func (app *App) Listen(addr string) error
    func (app *App) ListenTLS(addr, key, cert string) error
    func (app *App) Run() error
    func (app *App) Serve(ln net.Listener)
    func (app *App) ServeHTTP(w http.ResponseWriter, r *http.Request)
    func (app *App) SetValue(key, val interface{})
    func (app *App) Value(key interface{}) interface{}
```

## 自定义扩展

App对象组合全部对象，本身几乎不实现功能，组合获得各个组件的功能，App主要作为载体和实现最基础方法。

```go
type MyApp struct{
    *eudore.App
    Config
    Policys *policy.Policys
    Tracing *trace.TracerProvider
}
```

## App默认具有的方法

### New

`eudore.NewApp`创建app初始化属性，然后调用SetValue方法设置组件，同时触发组件挂载方法(Mount)进行组件关联App上下文。

```go
func NewApp() *App {
    app := &App{}
    app.GetWarp = NewGetWarpWithApp(app)
    app.HandlerFuncs = HandlerFuncs{app.serveContext}
    app.Context, app.CancelFunc = context.WithCancel(context.Background())
    app.SetValue(ContextKeyLogger, NewLoggerStd(nil))
    app.SetValue(ContextKeyConfig, NewConfigStd(nil))
    app.SetValue(ContextKeyDatabase, NewDatabaseStd(nil))
    app.SetValue(ContextKeyClient, NewClientStd(nil))
    app.SetValue(ContextKeyServer, NewServerStd(nil))
    app.SetValue(ContextKeyRouter, NewRouterStd(nil))
    app.ContextPool = NewContextBasePool(app)
    return app
}
```

### App上下文

App上下文的`Value`和`SetValue`用于设置组件属性，`SetValue`触发新组件挂载和久组件卸载；`Run`方法启动App等待上下文结束，然后依次卸载组件；`Err`方法用于读取App结束返回的错误。

```go
// Run 方法启动App阻塞等待App结束。
func (app *App) Run() error {
    defer app.SetValue(ContextKeyLogger, nil)
    defer app.SetValue(ContextKeyConfig, nil)
    defer app.SetValue(ContextKeyDatabase, nil)
    defer app.SetValue(ContextKeyClient, nil)
    defer app.SetValue(ContextKeyServer, nil)
    defer app.SetValue(ContextKeyRouter, nil)
    defer func() {
        for i := len(app.Values) - 2; i > -1; i -= 2 {
            app.SetValue(app.Values[i], nil)
        }
        app.Fatal("eudore app cannel context error:", app.Err())
    }()

    <-app.Done()
    return app.Err()
}

// SetValue 方法从App设置指定键值，如果值实现Mount/Unmount方法在设置和取消设置时自动调用该方法。
func (app *App) SetValue(key, val interface{}) {
    withMount(app, val)
    switch key {
    case ContextKeyLogger:
        defer withUnmount(app, app.Logger)
        app.Logger, _ = val.(Logger)
    case ContextKeyConfig:
        defer withUnmount(app, app.Config)
        app.Config, _ = val.(Config)
    case ContextKeyDatabase:
        defer withUnmount(app, app.Database)
        app.Database, _ = val.(Database)
    case ContextKeyClient:
        defer withUnmount(app, app.Client)
        app.Client, _ = val.(Client)
    case ContextKeyServer:
        defer withUnmount(app, app.Server)
        app.Server, _ = val.(Server)
    case ContextKeyRouter:
        defer withUnmount(app, app.Router)
        app.Router, _ = val.(Router)
    case ContextKeyContextPool:
        app.ContextPool, _ = val.(*sync.Pool)
    case ContextKeyError:
        if val != nil {
            app.cancelMutex.Lock()
            defer app.cancelMutex.Unlock()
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
                defer withUnmount(app, app.Values[i+1])
                app.Values[i+1] = val
                return
            }
        }
        app.Values = append(app.Values, key, val)
    }
}

// Value 方法从App获取指定键值。
func (app *App) Value(key interface{}) interface{} {
    switch key {
    case ContextKeyApp:
        return app
    case ContextKeyLogger:
        return app.Logger
    case ContextKeyConfig:
        return app.Config
    case ContextKeyDatabase:
        return app.Database
    case ContextKeyClient:
        return app.Client
    case ContextKeyServer:
        return app.Server
    case ContextKeyRouter:
        return app.Router
    }
    for i := 0; i < len(app.Values); i += 2 {
        if app.Values[i] == key {
            return app.Values[i+1]
        }
    }
    return app.Context.Value(key)
}

// Err 方法返回App Context结束时错误。
func (app *App) Err() error {
    app.cancelMutex.Lock()
    defer app.cancelMutex.Unlock()
    if app.CancelError != nil {
        return app.CancelError
    }
    return app.Context.Err()
}
```


### 请求处理

App通过定义`ServeHTTP`方法实现`http.Handler`接口，在`Server`对象`Mount`时获取App对象设置服务端的处理对象。

如果`App.ServeHTTP`方法直接进行路由器匹配，那么无法在路由器匹配之前执行前置的全局中间件，所以了`app.HandlerFuncs`属性，保存请求全局处理函数，而处理函数最后一个方法就是运行路由器匹配方法(app.serveContext)。

在`app.ServeHTTP`方法中通过`app.ContextPool`获取请求上下文并初始化，然后设置请求上下文处理函数为`app.HandlerFuncs`，保存的全局处理函数依次处理请求上下文，在上下文最后一个方法是重新设置请求上下文的处理函数为路由器匹配结果，这样实现`app.HandlerFuncs`保存的函数运行在路由器匹配之前。

`app.AddMiddleware`方法就是给`app.HandlerFuncs`添加处理函数，通过特点的注册方法(第一个参数为字符串"global")来区分是注册App全局处理函数，还是需要执行`App.Router.AddMiddleware`。

由于`App.ServeHTTP`方法使用了sync.Pool来服用请求上下文，所以请求上下文不能用于异步使用，可以通过重新定义`http.Handler`不使用sync.Pool取消内存复用；另外默认请求上下文不是并非安全(并非安全性能损失)。

```go
// serveContext 实现处理请求上下文函数。
func (app *App) serveContext(ctx Context) {
    ctx.SetHandler(-1, app.Router.Match(ctx.Method(), ctx.Path(), ctx.Params()))
    ctx.Next()
}

// ServeHTTP 方法实现http.Handler接口，处理http请求。
//
// 创建并初始化一个Context，然后设置app.HandlerFuncs为Context的处理者处理全局中间件链，
// 在app.HandlerFuncs最后一次处理时，调用了app.serveContext方法，使用app.Router匹配出这个请求的路由中间件和路由处理函数进行二次请求处理。
func (app *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    pool := app.ContextPool
    ctx := pool.Get().(Context)
    ctx.Reset(w, r)
    ctx.SetHandler(-1, app.HandlerFuncs)
    ctx.Next()
    ctx.End()
    pool.Put(ctx)
}

// AddMiddleware 方法如果第一个参数为字符串"global",则作为全局请求中间件添加给App(使用DefaultHandlerExtend创建请求处理函数),
// 否则等同于调用app.Rputer.AddMiddleware方法。
func (app *App) AddMiddleware(hs ...interface{}) error {
    if len(hs) > 1 {
        name, ok := hs[0].(string)
        if ok && name == "global" {
            handler := DefaultHandlerExtend.NewHandlerFuncs("", hs[1:])
            app.Info("Register app global middleware:", handler)
            last := app.HandlerFuncs[len(app.HandlerFuncs)-1]
            app.HandlerFuncs = NewHandlerFuncsCombine(app.HandlerFuncs[0:len(app.HandlerFuncs)-1], handler)
            app.HandlerFuncs = NewHandlerFuncsCombine(app.HandlerFuncs, HandlerFuncs{last})
            return nil
        }
    }
    return app.Router.AddMiddleware(hs...)
}
```

### 端口监听

`Listen`和`ListenTLS`方法使用地址直接监听对应端口，`Server`方法来运行，可以使用直接创建一个`net.Listener`然后`Serve`；`Serve`方法封装`App.Server.Serve`方法进行异步启动和接收返回错误。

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
    app.Logger.Infof("listen http in %s %s", ln.Addr().Network(), ln.Addr().String())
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
    app.Logger.Infof("listen https in %s %s,host name: %v", ln.Addr().Network(), ln.Addr().String(), conf.Certificate.DNSNames)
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


```golang
func (app *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    ctx := app.ContextPool.Get().(Context)
    ctx.Reset(r.Context(), w, r)
    ctx.SetHandler(-1, app.HandlerFuncs)
    ctx.Next()
    ctx.End()
    app.ContextPool.Put(ctx)
}

// serveContext Implement the request context function.
// serveContext 实现处理请求上下文函数。
func (app *App) serveContext(ctx Context) {
    ctx.SetHandler(-1, app.Router.Match(ctx.Method(), ctx.Path(), ctx.Params()))
    ctx.Next()
}
```


```golang
func (app *App) Listen(addr string) error {
    conf := ServerListenConfig{
        Addr: addr,
    }
    ln, err := conf.Listen()
    if err != nil {
        app.Error(err)
        return err
    }
    app.Logger.Infof("listen http in %s %s", ln.Addr().Network(), ln.Addr().String())
    app.Serve(ln)
    return nil
}

// Serve 方法非阻塞启动一个Server监听，并处理结束返回err。
func (app *App) Serve(ln net.Listener) {
    go func() {
        app.Options(app.Server.Serve(ln))
    }()
}
``` 
