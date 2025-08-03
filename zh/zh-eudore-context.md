# Eudore Context

`Context` 接口定义了请求上下文对象的核心方法，贯穿整个请求生命周期，保存从请求开始到结束的数据。
主要包括以下五个部分：请求上下文数据、请求、参数、响应、日志输出。  
主要代码定义在 [context.go](https://github.com/eudore/eudore/blob/master/context.go#L27-L185) 
和 [contextutil.go](https://github.com/eudore/eudore/blob/master/contextutil.go)。

内置功能包括：
- 读写 `context.Context`、`eudore.ResponseWriter` 和 `http.Request` 对象
- 执行中间件机制
- 提供基本的请求信息
- 数据绑定 (Bind) 和验证 (Validate)
- 支持重复读取请求 Body
- 读写 `Params`、`Querys`、`Header`、`Cookies` 和 `Form`
- 多种响应操作：状态码、Header、重定向、Push、Body 等
- 状态码与数据写入功能 (Render)
- 提供五级日志格式，支持带字段的格式化属性
- 自动处理 Fatal 日志

`Context` 接口是处理 HTTP 请求的核心。

```golang
type Context interface {
	// context
	Reset(w http.ResponseWriter, r *http.Request)
	Context() context.Context
	Request() *http.Request
	Response() ResponseWriter
	Value(key any) any
	SetContext(c context.Context)
	SetRequest(r *http.Request)
	SetResponse(w ResponseWriter)
	SetValue(key any, val any)
	SetHandlers(index int, handlers []HandlerFunc)
	GetHandlers() (int, []HandlerFunc)
	Next()
	End()
	Err() error

	// request
	Read(b []byte) (int, error)
	Host() string
	Method() string
	Path() string
	RealIP() string
	Body() ([]byte, error)
	Bind(data any) error

	// param query header cookie form
	Params() *Params
	GetParam(key string) string
	SetParam(key string, val string)
	Querys() (url.Values, error)
	GetQuery(key string) string
	GetHeader(key string) string
	SetHeader(key string, val string)
	Cookies() []Cookie
	GetCookie(key string) string
	SetCookie(cookie *CookieSet)
	SetCookieValue(name string, value string, age int)
	FormValue(key string) string
	FormValues() (map[string][]string, error)
	FormFile(key string) *multipart.FileHeader
	FormFiles() map[string][]*multipart.FileHeader

	// response
	Write(b []byte) (int, error)
	WriteString(s string) (int, error)
	WriteStatus(code int)
	WriteHeader(code int)
	WriteFile(path string) error
	Redirect(code int, url string) error
	Render(data any) error

	// Logger interface
	Debug(args ...any)
	Info(args ...any)
	Warning(args ...any)
	Error(args ...any)
	Fatal(args ...any)
	Debugf(format string, args ...any)
	Infof(format string, args ...any)
	Warningf(format string, args ...any)
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
	WithField(key string, val any) Logger
	WithFields(keys []string, vals []any) Logger
}
```

在 `app.ServeHTTP` 方法内实现 `Context` 的创建到结束：

```go
func (app *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pool := app.ContextPool
	ctx := pool.Get().(Context)
	ctx.Reset(w, r)
	ctx.SetHandlers(-1, app.HandlerFuncs)
	ctx.Next()
	pool.Put(ctx)
}
```

## NewContextBasePool

`NewContextBasePool` 方法返回创建 `Context` 对象的 `sync.Pool`，
`NewContextBaseFunc` 方法提供自定义 `Context` 创建函数，便于灵活使用 `sync.Pool`。

在 `newContextBaseConfig` 方法中，会从 `context.Context` 获取 `ContextKeyBind`、`ContextKeyRender` 和 `ContextKeyLogger` 的初始配置，
同时还会复制其他辅助配置。

```go
func NewContextBasePool(ctx context.Context) *sync.Pool {
	config := newContextBaseConfig(ctx)
	return &sync.Pool{
		New: func() any {
			return &contextBase{
				config: config,
				params: Params{ParamRoute, ""},
			}
		},
	}
}

func NewContextBaseFunc(ctx context.Context) func() Context {
	config := newContextBaseConfig(ctx)
	return func() Context {
		return &contextBase{
			config: config,
			params: Params{ParamRoute, ""},
		}
	}
}

func newContextBaseConfig(ctx context.Context) *contextBaseConfig {
	bind, _ := ctx.Value(ContextKeyBind).(func(Context, any) error)
	render, _ := ctx.Value(ContextKeyRender).(func(Context, any) error)
	if bind == nil {
		bind = NewHandlerDataBinds(nil)
	}
	if render == nil {
		render = NewHandlerDataRenders(nil)
	}
	return &contextBaseConfig{
		Logger:                 NewLoggerWithContext(ctx),
		Bind:                   bind,
		Render:                 render,
		MaxApplicationFormSize: DefaultContextMaxApplicationFormSize,
		MaxMultipartFormMemory: DefaultContextMaxMultipartFormMemory,
	}
}
```

### 默认实现的 contextBase 字段

```go
type contextBase struct {
	// context
	index          int
	handlers       []HandlerFunc
	params         Params
	config         *contextBaseConfig
	RequestReader  *http.Request
	ResponseWriter ResponseWriter
	context        context.Context
	// data
	contextValues contextBaseValue
	httpResponse  responseWriterHTTP
	wantStatus    int
	cookies       []Cookie
	bodyContent   []byte
}
```

在默认 `Context` 实现的 `contextBase` 结构体中：
- `index` 和 `handlers` 用于管理中间件状态。
- `params` 保存路由参数。
- `config` 复制全局配置。
- `RequestReader` `ResponseWriter` 和 `context.Context`是保存请求上下文数据的主要对象。
- `contextValues` 和 `httpResponse` 分别用于 `context.Context` 和 `ResponseWriter` 的内存复用。
- `wantStatus` 指定期望的响应状态码( `Render` 方法)。
- `cookies` 缓存 `Cookies` 解析数据( `Cookies` 方法)。
- `bodyContent` 缓存请求 `Body` 内容( `Body` 方法)。

### contextBase 的 Reset 方法

在调用 `Reset` 方法时：
- 重置 `context`、`ResponseWriter` 和 `RequestReader` 的初始状态。
- 重置 `contextValues` 和 `httpResponse` 的状态。
- 复用 `params` 和 `cookies` 的内存。
- 清空其他数据状态。

```go
func (ctx *contextBase) Reset(w http.ResponseWriter, r *http.Request) {
	ctx.context = &ctx.contextValues
	ctx.ResponseWriter = &ctx.httpResponse
	ctx.RequestReader = r
	ctx.params = ctx.params[0:2]
	ctx.params[1] = ""
	ctx.contextValues.Reset(r.Context(), ctx.config)
	ctx.httpResponse.Reset(w)
	ctx.wantStatus = StatusOK
	ctx.cookies = ctx.cookies[:0]
	ctx.bodyContent = nil
}
```

### Wrap Context

当你自定义实现了 `Context` 接口，即封装原有 `Context`，重新实现或添加额外行的方法，需要注意：**必须重写 `Next()` 方法**。

原因是：在中间件链执行中，`Next()` 方法会将当前 `Context` 作为参数传递给下一个处理器。如果你只是封装了原始 `Context` 而没有重写 `Next()`，那么下一个中间件收到的仍然是原始 `Context`，而不是你自定义的 `WrapContext`。

默认`contextBase.Next()` 实现代码：

```go
func (ctx *contextBase) Next() {
	ctx.index++
	for ctx.index < len(ctx.handlers) {
		// 注意：这里调用的是原始 ctx
		ctx.handlers[ctx.index](ctx)
		ctx.index++
	}
}
```

在此实现中，`ctx` 是 `contextBase`，会始终以原始类型传递下去，无法使用封装后的 `Context`。


在自定义的 `contextWraper` 中，应重写 `Next()` 方法，以保证中间件调用链传递的是封装后的上下文对象（而非原始 `contextBase`）。
新的 `Next()` 方法通过 `GetHandlers()` 和 `SetHandlers()` 同步执行状态，并始终以当前的 `contextWraper` 实例继续调用处理函数

新的 `Next` 方法定义如下：

```go
func (ctx *contextWraper) Next() {
	for {
		index, handlers := ctx.GetHandlers()
		index++
		if index >= len(handlers) {
			return
		}
		ctx.SetHandlers(index, handlers)
		// ✅ 此处传递的是当前封装后的 ctx（wraper）
		handlers[index](ctx)
	}
}
```

## 请求上下文数据

本部分介绍`请求上下文数据`的主要功能，包括基本数据读写和中间件机制的操作。

接口定义:

```go
type Context interface {
	Reset(w http.ResponseWriter, r *http.Request)
	Context() context.Context
	Request() *http.Request
	Response() ResponseWriter
	Value(key any) any
	SetContext(c context.Context)
	SetRequest(r *http.Request)
	SetResponse(w ResponseWriter)
	SetValue(key any, val any)
	SetHandlers(index int, handlers []HandlerFunc)
	GetHandlers() (int, []HandlerFunc)
	Next()
	End()
	Err() error
	...
}
```

### **基础方法**

- **`Reset(w http.ResponseWriter, r *http.Request)`**  
  重置上下文，使用新的请求和响应对象初始化上下文，同时对slice复用内存。

- **`Context() context.Context`** 和 **`SetContext(c context.Context)`**  
  获取和设置上下文关联的 `context.Context` 对象，用于传递和管理请求的上下文。  
  返回的 `context.Context`与 `eudore.Context` 独立，是并发安全。
  ```go
	func (ctx *contextBase) Context() context.Context {
		base, ok := ctx.context.(*contextBaseValue)
		if ok && base == &ctx.contextValues {
			ctx.context = base.Clone()
		}
		return ctx.context
	}
  ```

- **`Request()` 和 `Response()`**  
  分别返回底层的请求（`*http.Request`）和响应（`ResponseWriter`）对象，支持直接操作。

- **`SetRequest(r *http.Request)` 和 `SetResponse(w ResponseWriter)`**  
  设置新的请求或响应对象，允许在上下文中替换底层对象，例如在实现 Gzip 压缩中间件时使用。

### **数据读写**

- **`Value(key any) any`**  
  获取上下文中的指定键对应的值。

- **`SetValue(key any, val any)`**  
  设置上下文中的键值对，可用于存储临时数据。

### **处理中间件函数链**
  这四个方法是链式责任机制中间件的实现，具体参考文档：[eudore Middleware][eudore-middleware]

- **`SetHandlers(index int, handlers []HandlerFunc)`**  
  设置请求的处理函数链及当前处理索引。  
  通过这个公开方法可以实现动态修改处理函数，例如全局中间件、Host路由器、ContextWrapper。

- **`GetHandlers() (int, []HandlerFunc)`**  
  获取当前的处理函数索引和处理函数链。

- **`Next()`**  
  调用后续处理函数。支持在函数前后实现逻辑插入，例如：

  ```go
  ctx.Println("前处理逻辑")
  ctx.Next()
  fmt.Println("后处理逻辑")
  ```

- **`End()`**  
  终止处理，忽略剩余的处理函数。

### **错误处理**

- **`Err() error`**  
  获取上下文中存储的错误信息，用于判断请求处理是否出现错误。


## 请求信息

以下方法用于读取请求行、请求头和请求体：

```go
type Context interface {
	...
	// 请求信息
	Read(b []byte) (int, error)
	Host() string
	Method() string
	Path() string
	RealIP() string
	Body() ([]byte, error)
	Bind(data any) error
	...
}
```

### **请求内容**

- **`Read([]byte) (int, error)`**  
  实现 `io.Reader` 接口，直接读取请求体数据，等同于`ctx.Request().Body.Read()`。

- **`Body() ([]byte, error)`**  
  读取请求体并缓存结果，可以多次调用。每次调用会重置 `ctx.Request().Body` 为新的 `Reader`。  
  **注意事项：**
  - 通常应避免调用 `Body` 方法，大Body请求影响内存分配。
  - 若使用该方法，应结合 [NewBodyLimitFunc](https://pkg.go.dev/github.com/eudore/eudore/middleware#NewBodyLimitFunc) 限制请求体大小，避免过大的内容占用内存。
  - 如果启用 `[NewBodyLimitFunc]`，`Read` 方法限制Body大小时返回 [http.MaxBytesError](https://pkg.go.dev/net/http#MaxBytesError) 错误。

- **`Bind(data any) error`**  
  根据请求的 `[HeaderContentType]` 解析数据，并将其绑定到指定对象。  
  默认使用 `[NewHandlerDataBinds]`，也可以通过 `[ContextKeyBind]` 配合 `[NewContextBaseFunc]` 自定义绑定逻辑。  
  具体参考: [eudore handler][eudore-handler]


以下示例展示了如何使用 `Bind` 方法解析请求数据：

```go
func main() {
	app := eudore.NewCore()
	app.PostFunc("/", func(ctx eudore.Context) {
		var data map[string]interface{}
		err := ctx.Bind(&data)
		if err != nil {
			ctx.Fatal(err)
		}
		ctx.Write(data)
	})
}
```

### **请求行**

- **`Host() string`**  
  获取请求的主机名。

- **`Method() string`**  
  获取 HTTP 请求的方法。

- **`Path() string`**  
  获取 HTTP 请求的路径。

- **`RealIP() string`**  
  返回客户端的真实 IP 地址，依次读取以下来源：
  - `[HeaderXRealIP]`
  - `[HeaderXForwardedFor]`
  - `http.Request.RemoteAddr`  


其他请求信息：
- 可以通过 `ctx.GetHeader()` 或 `ctx.Request().Header` 方法访问指定的请求Header。
- 框架未提供直接获取其他 Header 值的额外方法，例如 `GetContentType()`，因为无法记住这些方法而不提供。
- Query Form等信息可以查看下一部分文档：[参数](#参数)
- 需要访问其他信息时，应从 `http.Request` 对象中获取。

> [!TIP]
> 如果服务器部署了代理层（如反向代理），需要在代理配置中明确传递以下请求 Header： `X-Real-IP` `X-Forwarded-For`
> 如果服务器未部署代理层，应使用中间件 [NewHeaderDeleteFunc](https://pkg.go.dev/github.com/eudore/eudore/middleware#NewHeaderDeleteFunc) 过滤请求Header，防止伪造真实 IP 地址。

## 参数

参数部分涉及 `Params`、`Querys`、`Header`、`Cookies` 和 `Form` 五个部分的读写操作。
- `Params` 是 `Context` 的请求路由参数，可以修改用来添加额外信息。
- `Querys` 为 HTTP URI 参数。
- `Header` 包括请求和响应Header操作。
- `Cookies` 与 `Header` 类似，读取并解析请求 `Cookie`。
- `Form` 是通过解析表单请求数据来进行读取。

```go
type Context interface {
	...
	Params() *Params
	GetParam(key string) string
	SetParam(key string, val string)
	Querys() (url.Values, error)
	GetQuery(key string) string
	GetHeader(key string) string
	SetHeader(key string, val string)
	Cookies() []Cookie
	GetCookie(key string) string
	SetCookie(cookie *CookieSet)
	SetCookieValue(name string, value string, age int)
	FormValue(key string) string
	FormValues() (map[string][]string, error)
	FormFile(key string) *multipart.FileHeader
	FormFiles() map[string][]*multipart.FileHeader
	...
}
```

### Params

- `Params() *Params`: 获取全部上下文参数，默认数据来源于路由匹配结果，也保存上下文字符串数据。
- `GetParam(key string) string`: 获取单个上下文参数。
- `SetParam(key string, val string)`: 设置单个上下文参数。

### Query

- `Querys() (url.Values, error)`: 获取全部请求参数，解析自 `ctx.Request().URL.RawQuery`。
- `GetQuery(key string) string`: 获取请求 URI 中的指定参数。

### Header

- `GetHeader(key string) string`: 获取请求Header值，等同于 `ctx.Request().Header().Get()`。
- `SetHeader(key string, val string)`: 设置响应Header值，等同于 `ctx.Response().Header().Set()`。

### Cookie

- `Cookies() []*Cookie`: 获取全部请求 Cookies，第一次使用后缓存 `Cookie` 解析数据，可以使用 `ctx.Request().Cookies()` 获取非缓存结构。
- `GetCookie(key string) string`: 获取指定请求 `Cookie` 的值。
- `SetCookie(cookie *CookieSet)`: 设置响应 Cookie，生成一个 `Set-Cookie` 响应头。
- `SetCookieValue(name string, value string, age int)`: `SetCookie` 方法快捷方式，不能设置一些 `Cookie` 选项。

### Form

- `FormValue(key string) string`: 获取指定表单数据。
- `FormValues() (map[string][]string, error)`: 获取全部表单数据。
- `FormFile(key string) *multipart.FileHeader`: 获取指定表单文件。
- `FormFiles() map[string][]*multipart.FileHeader`: 获取全部表单文件。

第一次使用这4个 `Form` 方法时会自动解析数据，不像标准库一样需要调用方法解析数据。

Body为空，则解析 `Query()` 数据，并保存到 `ctx.Request().PostForm`。  
当 `HeaderContentType` 为以下值时解析请求Body：
- `MimeApplicationForm`
- `MimeMultipartForm`
- `MimeMultipartMixed`

## 响应

响应部分的核心是 `Write` 和 `WriteHeader`，其他方法封装了不同类型的响应写入操作。
响应 `Header` 可以通过 `ctx.SetHeader` 或 `ctx.Response().Header()` 进行操作。
其他响应操作可以使用 `ctx.Response()` 获取响应对象操作。

```go
type Context interface {
	...
	// response
	Write(b []byte) (int, error)
	WriteString(s string) (int, error)
	WriteStatus(code int)
	WriteHeader(code int)
	WriteFile(path string) error
	Redirect(code int, url string) error
	Render(data any) error
	...
}
```

- `Write([]byte) (int, error)`: 写入响应数据。如果之前通过 `WriteStatus` 设置了状态码，则会先写入状态码。
- `WriteStatus(int)`: 设置状态码并不直接写入，在第一次 `Write` 时写入，用于设置 `Render` 状态码。 
- `WriteHeader(int)`: 设置并写入状态码和 `Header` ，与 `http.ResponseWriter.WriteHeader` 相同。
- `WriteFile(string) error`: 使用 `http.ServeContent` 写入文件内容到响应，由标准库支持 `304 Range` 等特性。
- `Render(any) error`: 使用渲染器将数据渲染为对应格式，基于请求的 `HeaderAccept` 头选择渲染方式。  
  默认渲染器为 `[NewHandlerDataRenders]`，也可通过 `[ContextKeyRender]` 与 `[NewContextBaseFunc]` 配合实现自定义逻辑。
- `Redirect(int, string)`: 实现重定向，通过返回 `30x` 状态码和设置 `HeaderLocation` 完成。

```go
func (ctx *contextBase) Write(b []byte) (n int, err error) {
	ctx.writeStatus()
	n, err = ctx.ResponseWriter.Write(b)
	if err != nil {
		ctx.internalError("Context.Write", err)
	}
	return
}
```

在 `Render` 时应该使用 `WriteStatus` 设置状态码，先设置状态码然后再 `Render` 写入部分 Header:
```go
ctx.WriteStatus(403)
ctx.Render(data)
```

> [!TIP]
> 在 `Render` 时，一般会设置 `HeaderContentType` 表明数据格式，但由于 `WriteHeader` 写入状态码后将无法设置 Header，因此不使用 `WriteHeader` 设置 `Render` 状态码。
> 而 `Render(code, data)` 方法的参数在 `HandlerDataFunc` 和 `HandlerExtender` 中使用时存在不便，因此定义了独立的 `WriteStatus` 方法，专门用于设置 `Render` 的状态码。

## 日志

`Context.Logger` 与 `App.Logger` 接口基本一致，用于输出日志信息。
在 `App.Logger` 提供完整的 Logger 接口功能，而 `Context.Logger` 则仅包含日志输出方法。

但是两者在 `Fatal/Fatalf` 方法表现不同：
- 在 `App.Fatal` 中：可能终止应用程序运行，并输出 `LevelFatal` 日志。
- 在 `Context.Fatal` 中：终止 `Context` 处理链，记录 `LevelError` 日志；若无响应数据，会自动写入错误响应。

```go
type Context interface {
	...
	// log Logger interface
	Debug(args ...any)
	Info(args ...any)
	Warning(args ...any)
	Error(args ...any)
	Fatal(args ...any)
	Debugf(format string, args ...any)
	Infof(format string, args ...any)
	Warningf(format string, args ...any)
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
	WithField(key string, val any) Logger
	WithFields(keys []string, vals []any) Logger
}
```

`WithField` 和 `WithFields`: 返回带上下文关联的日志对象，非并发安全。
返回实现 `Logger` 接口的 `contextBaseEntry` 类型依赖了 `contextBase.writeFatal` 方法。

如需并发安全的 `Logger` 对象，请从 `ctx.Value(eudore.ContextKeyLogger).(eudore.Logger)` 获取。

```go
func (ctx *contextBase) Fatal(args ...any) {
	err := getMessagError(args)
	ctx.writeFatal(err)
	ctx.wrapLogger().Error(err.Error())
}

func (ctx *contextBase) WithField(key string, value any) Logger {
	return &contextBaseEntry{
		Logger:     ctx.logger().WithField(key, value),
		writeFatal: ctx.writeFatal,
	}
}
```

`writeFatal` 方法在无响应时创建错误响应，将错误设置到 `contextBaseValue` 中，`Context.Err()` 可读取该错误。

```go
func (ctx *contextBase) writeFatal(err error) {
	w := ctx.ResponseWriter
	if w.Size() == 0 {
		msg := NewContextMessgae(ctx, err, nil)
		status := w.Status()
		if status == StatusOK {
			ctx.WriteStatus(getErrorStatus(err))
		}
		_ = ctx.Render(msg)
	}
	base, ok := ctx.context.Value(&baseCtxKey).(*contextBaseValue)
	if ok {
		base.SetValue(ContextKeyError, err)
	}
	// stop Context
	ctx.End()
}
```

可以使用下面方法修改日志对象：

```go
log := ctx.Value(eudore.ContextKeyLogger).(eudore.Logger)
log = log.WithField("x-request-id", requestID).WithField("logger", true)
log.SetLevel(level)
ctx.SetValue(eudore.ContextKeyLogger, log)
```

可以参考: [NewRequestIDFunc](https://pkg.go.dev/github.com/eudore/eudore/middleware#NewRequestIDFunc) 
[NewLoggerLevelFunc](https://pkg.go.dev/github.com/eudore/eudore/middleware#NewLoggerLevelFunc)

## ResponseWriter

`ResponseWriter` 接口在 `http.ResponseWriter` 基础上扩展，增加了类型断言方法和 `Size`、`Status` 等统计功能。


```go
type ResponseWriter interface {
	// The Write method implements the [io.Writer] interface.
	Write(b []byte) (int, error)
	// The WriteString method implements the [io.StringWriter] interface.
	WriteString(s string) (int, error)
	// The WriteHeader method implements writing status code and [http.Header],
	// which will be written only at the first Write.
	WriteHeader(code int)
	// The WriteStatus method records the status code set by [Context] and
	// will not be written automatically.
	WriteStatus(code int)

	Header() http.Header
	// The Flush method implements the [http.Flusher] interface,
	// refreshes and sends the buffer.
	Flush()
	// The Hijack method implements the [http.Hijacker] interface,
	// used for websocket.
	Hijack() (net.Conn, *bufio.ReadWriter, error) // Only http1
	// The Push method implements the [http.Pusher] interface.
	Push(path string, opts *http.PushOptions) error // Only http2

	Size() int
	Status() int
}
```

组合接口:
- **[http.ResponseWriter]**：核心接口，用于写入 HTTP 响应内容。
  - **Write**：写入响应数据，如果未设置状态码，则在第一次写入后自动设置为 200。
  - **WriteHeader**：写入响应 Header 和状态码，调用后不能再次写入 Header 和状态码，仅能写入数据。
  - **Header**：返回当前响应的 Header，用于读取和设置响应 Header。
- **[http.Flusher]**：提供 `Flush` 方法，允许手动刷新缓冲区内容到客户端。典型用途：服务器发送事件（Server-Sent Events, SSE）。
- **[http.Hijacker]**：提供 `Hijack` 方法，用于 HTTP/1.x 连接劫持，获得底层连接。典型用途：WebSocket 升级等场景。
- **[http.Pusher]**：提供 HTTP/2 的 `Push` 方法，允许预推送资源给客户端。
- **[io.StringWriter]**：提供便捷的字符串写入能力（通过 `WriteString` 方法）。简化写入操作，适合构建动态内容。
- **WriteStatus**：记录 HTTP 即将写入的响应状态码，用于提前设置 `Render` 数据的响应状态码。
- **Size**：统计响应体（Body）的实际写入长度，便于监控和日志记录。
- **Status**：返回当前设置的 HTTP 状态码，便于在程序逻辑中检查和处理。

## contextBaseValue

```go
type contextBaseValue struct {
	sync.RWMutex
	context.Context
	Logger
	Error  error
	Values []any
}
```
// TODO：

## 建议阅读
- [中间件机制][eudore-middleware]
- [数据处理]

[eudore-middleware]: zh-eudore-middleware.md
[eudore-handler]: zh-eudore-handler.md
[handler-render]: zh-handler-render.md