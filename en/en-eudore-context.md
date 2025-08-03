# Eudore Context

The `Context` interface defines core methods for the request context object, covering the entire request lifecycle and storing data from the beginning to the end of the request.
It mainly includes five parts: context data, request, parameters, response, and logger output.  
The main code is defined in [context.go](https://github.com/eudore/eudore/blob/master/context.go#L27-L185)
and [contextutil.go](https://github.com/eudore/eudore/blob/master/contextutil.go).

Built-in features include:

- Read and write `context.Context`, `eudore.ResponseWriter`, and `http.Request` objects
- Middleware mechanism execution
- Providing basic request information
- Data binding (Bind) and validation (Validate)
- Support for repeated reading of the request body
- Read/write `Params`, `Querys`, `Header`, `Cookies`, and `Form`
- Multiple response operations: status code, Header, redirect, Push, Body, etc.
- Status code and data writing functionality (Render)
- Five-level log formatting, supporting fielded format attributes
- Automatic handling of Fatal logs

In this article, `Context` refers to `eudore.Context`, and `context` refers to `context.Context`.

The `Context` interface is the core of handling HTTP requests.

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

Inside the `app.ServeHTTP` method, the `Context` is created and finalized:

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

The `NewContextBasePool` function returns a `sync.Pool` that creates `Context` objects.
The `NewContextBaseFunc` provides a customizable function for creating `Context` instances, enabling flexible use of `sync.Pool`.

Inside the `newContextBaseConfig` function, it retrieves the initial configuration of `ContextKeyBind`, `ContextKeyRender`, and `ContextKeyLogger` from the `context.Context`,
and also copies other auxiliary configurations.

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

### Default Fields in `contextBase`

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

In the default `Context` implementation's `contextBase` struct:

- `index` and `handlers` manage middleware state.
- `params` stores route parameters.
- `config` copies global configurations.
- `RequestReader`, `ResponseWriter`, and `context.Context` are the core data holders.
- `contextValues` and `httpResponse` are used for memory reuse of `context.Context` and `ResponseWriter`.
- `wantStatus` specifies the expected HTTP status code (used by `Render`).
- `cookies` caches parsed cookie data (used by `Cookies`).
- `bodyContent` caches the request body content (used by `Body`).

### `Reset` Method of `contextBase`

When calling the `Reset` method:

- It resets the initial state of `context`, `ResponseWriter`, and `RequestReader`.
- Resets `contextValues` and `httpResponse` state.
- Reuses memory for `params` and `cookies`.
- Clears other runtime data.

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

When you implement a custom version of the `Context` interface (i.e., wrapping the original `Context` and redefining or adding methods), **you must override the `Next()` method**.

**Why?** During middleware execution, the `Next()` method passes the current `Context` to the next handler. If you only wrap the original `Context` but don't override `Next()`, the next middleware will receive the original `Context`, not your custom `WrapContext`.

Default `contextBase.Next()` implementation:

```go
func (ctx *contextBase) Next() {
	ctx.index++
	for ctx.index < len(ctx.handlers) {
		// Note: this uses the original ctx
		ctx.handlers[ctx.index](ctx)
		ctx.index++
	}
}
```

Here, `ctx` is of type `contextBase`, and it gets passed down the chain, making your wrapper ineffective.

In your custom `contextWraper`, override the `Next()` method to ensure that your wrapped context is passed to subsequent handlers. The new method uses `GetHandlers()` and `SetHandlers()` to synchronize the state and ensures that the current `contextWraper` is always passed.

New `Next` implementation:

```go
func (ctx *contextWraper) Next() {
	for {
		index, handlers := ctx.GetHandlers()
		index++
		if index >= len(handlers) {
			return
		}
		ctx.SetHandlers(index, handlers)
		// ✅ This passes the wrapped ctx
		handlers[index](ctx)
	}
}
```

## Request Context Data

This section introduces the main functions of **request context data**, including basic data access and middleware chain operations.

Interface definition:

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

### **Basic Methods**

- **`Reset(w http.ResponseWriter, r *http.Request)`**  
  Resets the context using new request and response objects, reuses memory with slices.

- **`Context()` and `SetContext(c context.Context)`**  
  Get and set the associated `context.Context` for managing request scope data. 
  The returned context is independent of `eudore.Context` and is concurrency-safe.

  ```go
    func (ctx *contextBase) Context() context.Context {
    	base, ok := ctx.context.(*contextBaseValue)
    	if ok && base == &ctx.contextValues {
    		ctx.context = base.Clone()
    	}
    	return ctx.context
    }
  ```

- **`Request()` and `Response()`**  
  Return the underlying request (`*http.Request`) and response (`ResponseWriter`) objects for direct use.

- **`SetRequest(r *http.Request)` and `SetResponse(w ResponseWriter)`**  
  Replace the underlying request or response, useful for cases like Gzip middleware.

### **Data Access**

- **`Value(key any) any`**  
  Retrieve a value from the context using the given key.

- **`SetValue(key any, val any)`**  
  Store a key-value pair in the context, useful for temporary data.

### **Middleware Handler Chain**

These four methods implement the chain-of-responsibility middleware mechanism. For more, refer to the documentation: [eudore Middleware][eudore-middleware].

- **`SetHandlers(index int, handlers []HandlerFunc)`**  
  Set the request’s handler chain and the current execution index.  
  Useful for dynamically modifying handlers, such as with global middleware, Host routers, or ContextWrapper.

- **`GetHandlers() (int, []HandlerFunc)`**  
  Get the current handler index and handler chain.

- **`Next()`**  
  Invoke the next handler. You can wrap logic before and after like this:

  ```go
  ctx.Println("Before logic")
  ctx.Next()
  fmt.Println("After logic")
  ```

- **`End()`**  
  Terminates execution, skipping any remaining handlers.

### **Error Handling**

- **`Err() error`**  
  Returns any error stored in the context, useful for checking whether an error occurred during request processing.

## Request Information

The following methods are used to access request line, headers, and body content:

```go
type Context interface {
	...
	// Request info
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

### **Request Body**

- **`Read([]byte) (int, error)`**  
  Implements the `io.Reader` interface to read the request body directly, equivalent to `ctx.Request().Body.Read()`.

- **`Body() ([]byte, error)`**  
  Reads and caches the request body, allowing multiple calls. 
  Each call resets `ctx.Request().Body` with a new `Reader`.  
  **Note:**

  - Avoid calling `Body()` with large request bodies, as it can affect memory usage.
  - If used, combine it with [NewBodyLimitFunc](https://pkg.go.dev/github.com/eudore/eudore/middleware#NewBodyLimitFunc) to limit request size.
  - When body size is limited using `[NewBodyLimitFunc]`, the `Read` method returns a [http.MaxBytesError](https://pkg.go.dev/net/http#MaxBytesError) if the size is exceeded.

- **`Bind(data any) error`**  
  Parses the request body according to `[HeaderContentType]` and binds the data to a target object.  
  By default, it uses `[NewHandlerDataBinds]`, and can be customized via `[ContextKeyBind]` and `[NewContextBaseFunc]`.  
  For details, refer to: [eudore handler][eudore-handler].

  Example:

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

### **Request Line**

- **`Host() string`**  
  Gets the request's host name.

- **`Method() string`**  
  Returns the HTTP method used in the request.

- **`Path() string`**  
  Returns the request path.

- **`RealIP() string`**  
  Returns the client's real IP address by checking the following in order:

  - `X-Real-IP` header
  - `X-Forwarded-For` header
  - `http.Request.RemoteAddr`

Other request info:

- Use `ctx.GetHeader()` or `ctx.Request().Header` to access header values.
- The framework does not provide additional convenience methods for accessing other header values, such as `GetContentType()`, 
  because such methods are hard to remember and thus intentionally omitted.
- For Query/Form data, see the [Parameters](#Parameters) section below.
- Additional information should be retrieved directly from the `http.Request` object.

> [!TIP]
> If the server is behind a reverse proxy, ensure the proxy passes the following headers: `X-Real-IP` `X-Forwarded-For`
> If the server is not deployed behind a proxy layer, 
  the [NewHeaderDeleteFunc](https://pkg.go.dev/github.com/eudore/eudore/middleware#NewHeaderDeleteFunc) middleware should be 
  used to filter request headers and prevent spoofing of the real IP address.



## Parameters

This section covers reading and writing operations for `Params`, `Querys`, `Header`, `Cookies`, and `Form`.

- `Params` are route parameters within `Context`, modifiable to carry extra info.
- `Querys` are parameters from the URI.
- `Header` involves both request and response header operations.
- `Cookies` work similarly to headers and read parsed cookie values.
- `Form` handles form data submitted in the request body.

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

- `Params() *Params`: Retrieves all context parameters, typically from route matching; can also carry extra string data.
- `GetParam(key string) string`: Retrieves a specific context parameter.
- `SetParam(key string, val string)`: Sets a context parameter.

### Query

- `Querys() (url.Values, error)`: Retrieves all query parameters from `ctx.Request().URL.RawQuery`.
- `GetQuery(key string) string`: Retrieves a specific query parameter from the URI.

### Header

- `GetHeader(key string) string`: Gets a request header, equivalent to `ctx.Request().Header().Get()`.
- `SetHeader(key string, val string)`: Sets a response header, equivalent to `ctx.Response().Header().Set()`.

### Cookie

- `Cookies() []*Cookie`: Gets all cookies from the request. The first call caches the parsed data. 
  Use `ctx.Request().Cookies()` to get uncached values.
- `GetCookie(key string) string`: Gets a specific cookie value.
- `SetCookie(cookie *CookieSet)`: Sets a cookie in the response by generating a `Set-Cookie` header.
- `SetCookieValue(name string, value string, age int)`: A shortcut for `SetCookie`, though it doesn't support cookie options.

### Form

- `FormValue(key string) string`: Gets a specific form field value.
- `FormValues() (map[string][]string, error)`: Retrieves all form fields.
- `FormFile(key string) *multipart.FileHeader`: Retrieves a specific uploaded file.
- `FormFiles() map[string][]*multipart.FileHeader`: Retrieves all uploaded files.

The first call to these 4 form methods triggers automatic form parsing (unlike Go's standard library which requires explicit parsing).

If the body is empty, `Query()` data is parsed and saved to `ctx.Request().PostForm`.  
Request body is parsed only if `HeaderContentType` is one of:

- `MimeApplicationForm`
- `MimeMultipartForm`
- `MimeMultipartMixed`

## Response

The core of response handling lies in `Write` and `WriteHeader`, while other methods wrap specific response behaviors.
You can also manipulate response headers using `ctx.SetHeader` or `ctx.Response().Header()`.
Other response operations can be performed using the `ctx.Response()` method to access the response object.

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

- `Write([]byte) (int, error)`: Writes response data. If `WriteStatus` was previously called, it writes the status code first.

- `WriteStatus(int)`: Sets the response status code but delays writing it until the first `Write`. Used to set status before `Render`.

- `WriteHeader(int)`: Immediately writes the status and headers, just like `http.ResponseWriter.WriteHeader`.

- `WriteFile(string) error`: Uses `http.ServeContent` to send a file, supporting features like `304` and `Range`.

- `Render(any) error`: Renders the data to the appropriate format based on `HeaderAccept`.  
  Uses the default renderer from `[NewHandlerDataRenders]`, but you can customize it via `[ContextKeyRender]`.

- `Redirect(int, string)`: Issues a redirect by setting a `30x` status and `Location` header.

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

When using `Render`, you should set the status with `WriteStatus` first:

```go
ctx.WriteStatus(403)
ctx.Render(data)
```

> [!TIP]
> When using `Render`, it's common to set `HeaderContentType` to indicate the data format. However, 
  since calling `WriteHeader` will finalize the headers, it becomes impossible to modify them afterward. 
  Therefore, `WriteHeader` is not used to set the status code for `Render`.
> Additionally, using parameters like `Render(code, data)` can be inconvenient in `HandlerDataFunc` and `HandlerExtender`. 
  To address this, a separate `WriteStatus` method is provided specifically for setting the status code used by `Render`.

## Logging

The `Context.Logger` interface is generally consistent with `App.Logger`, used for outputting log information.
While `App.Logger` offers a complete logging interface, `Context.Logger` includes only logging output methods.

However, `Fatal/Fatalf` behaves differently between them:

- In `App.Fatal`: it may terminate the application and logs a message at `LevelFatal`.
- In `Context.Fatal`: it stops the context’s handler chain, logs at `LevelError`, 
  and automatically writes an error response if none has been sent yet.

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

`WithField` and `WithFields`: Return loggers associated with the context. These are **not thread-safe**.
They return a `Logger` interface implemented by the `contextBaseEntry` type, which relies on the `contextBase.writeFatal` method.

To get a thread-safe `Logger`, retrieve it from:
`ctx.Value(eudore.ContextKeyLogger).(eudore.Logger)`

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

The `writeFatal` method generates an error response (if no response has been sent), 
and stores the error in `contextBaseValue`, which can later be accessed using `Context.Err()`.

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

You can modify the logger like this:

```go
log := ctx.Value(eudore.ContextKeyLogger).(eudore.Logger)
log = log.WithField("x-request-id", requestID).WithField("logger", true)
log.SetLevel(level)
ctx.SetValue(eudore.ContextKeyLogger, log)
```

See also:

- [NewRequestIDFunc](https://pkg.go.dev/github.com/eudore/eudore/middleware#NewRequestIDFunc)
- [NewLoggerLevelFunc](https://pkg.go.dev/github.com/eudore/eudore/middleware#NewLoggerLevelFunc)

## ResponseWriter

The `ResponseWriter` interface extends `http.ResponseWriter` by adding type assertions and tracking features like `Size` and `Status`.

```go
type ResponseWriter interface {
	// Implements [io.Writer]
	Write(b []byte) (int, error)
	// Implements [io.StringWriter]
	WriteString(s string) (int, error)
	// Writes status code and headers; only effective on first Write
	WriteHeader(code int)
	// Records status code but does not send it
	WriteStatus(code int)

	Header() http.Header
	// Implements [http.Flusher]
	Flush()
	// Implements [http.Hijacker] – for websockets (HTTP/1 only)
	Hijack() (net.Conn, *bufio.ReadWriter, error)
	// Implements [http.Pusher] – for HTTP/2 server push
	Push(path string, opts *http.PushOptions) error

	Size() int
	Status() int
}
```

Composition includes:

- **[http.ResponseWriter]**: Core interface for writing HTTP responses.
  - **Write**: Writes response data. If the status code hasn't been set, it defaults to `200` on first write.
  - **WriteHeader**: Writes the response headers and status code. Once called, 
  headers and status code cannot be changed—only the body can be written afterward.
  - **Header**: Returns the current response headers, allowing reading and setting of header fields.
- **[http.Flusher]**: Provides a `Flush` method to manually flush buffered data to the client. Common use case: Server-Sent Events (SSE).
- **[http.Hijacker]**: Provides a `Hijack` method for HTTP/1.x connection hijacking to access the underlying connection. 
  Typically used for WebSocket upgrades.
- **[http.Pusher]**: Provides HTTP/2 `Push` capability to proactively send resources to the client.
- **[io.StringWriter]**: Enables convenient string writing via the `WriteString` method. Useful for building dynamic content.
- **WriteStatus**: Records the HTTP status code to be written later, mainly used to predefine the status for `Render`.
- **Size**: Tracks the actual number of bytes written in the response body—useful for logging and monitoring.
- **Status**: Returns the currently set HTTP status code, useful for conditionally handling response logic.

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

// TODO:

## Recommended Reading

- [Middleware mechanism][eudore-middleware]
- [Data handling][handler]


[eudore-middleware]: en-eudore-middleware.md
[eudore-handler]: en-eudore-handler.md
[handler-render]: en-handler-render.md

