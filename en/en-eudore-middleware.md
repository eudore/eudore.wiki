# Eudore Middleware

The middleware mechanism is a crucial part of web request processing.
It is primarily used to handle **pre-processing** and **post-processing** of requests.

Common middleware mechanisms can be broadly divided into two patterns: **middleware decoration** and **chain of responsibility**,
corresponding to the decorator pattern and the chain of responsibility pattern respectively.

## Middleware Decoration Pattern

The middleware decoration pattern typically uses **function closures** to construct new `Handler` instances.
It wraps the current handler to produce a new one,
and determines whether to call the next handler or insert custom logic before and/or after it.

### Decorator Definition

A `Middleware` type can be defined as follows:

```go
type Middleware = func(Handler) Handler

func NewMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Pre-processing logic
		if r.Method == "GET" {
			next.ServeHTTP(w, r) // Conditionally proceed
		}
		// Post-processing logic
	})
}
```

### Example: Basic Authentication Middleware (BasicAuth)

Below is an implementation of BasicAuth middleware using the standard library’s `http.Handler`:

```go
func NewBasicAuthFunc(next http.Handler, passwords map[string]string) http.Handler {
	checks := make(map[string]string, len(passwords))
	for name, pass := range passwords {
		checks[base64.StdEncoding.EncodeToString([]byte(name+":"+pass))] = name
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if len(auth) > 5 && auth[:6] == "Basic " {
			name, ok := checks[auth[6:]]
			if ok {
				r.Header.Add("Basic-Name", name)
				next.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("WWW-Authenticate", "Basic")
		w.WriteHeader(401)
	})
}
```

The `next http.Handler` allows continuation to the next handler.
You can insert custom logic before or after `next.ServeHTTP`, such as logging, rate-limiting, etc.

To interrupt the request, simply do not call `next.ServeHTTP`, as in the 401 case.

### Example: Access Log Middleware

```go
func NewLoggerFunc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		next.ServeHTTP(w, r)
		log.Println(time.Since(now), r.Method, r.URL.Path)
	})
}
```

Records the request time before `next`, and logs the duration after processing.

### Example: Nested Middleware Usage

Multiple middleware can be combined by nesting:

```go
http.ListenAndServe(":8080", NewLoggerFunc(
	NewBasicAuthFunc(
		http.NewServeMux(),
		map[string]string{
			"user": "password",
		},
	),
))
```

## Chain of Responsibility Pattern

This pattern maintains an array of middleware handlers and an index to track the current position,
progressing through the request step by step.

### Implementation of Chain of Responsibility

Middleware handlers are stored within the `Context` object:

```go
type HandlerFunc func(Context)

type contextBase struct {
	index    int
	handlers []HandlerFunc
}

func (ctx *contextBase) SetHandlers(index int, handlers []HandlerFunc) {
	ctx.index, ctx.handlers = index, handlers
}

func (ctx *contextBase) Next() {
	ctx.index++
	if ctx.index < len(ctx.handlers) {
		ctx.handlers[ctx.index](ctx)
	}
}
```

Each middleware calls `ctx.Next()` to proceed to the next handler functionally equivalent to calling `next()` in the decorator pattern.
You can insert logic before and after `Next()` to control the overall flow:

```go
func(ctx Context) {
	// Pre-processing logic
	if ctx.Method() == "GET" {
		ctx.Next() // Conditional continuation
	}
	// Post-processing logic
}
```

### Auto Execution and Termination

By replacing the `if` statement in `Next()` with a `for` loop, you enable **automatic execution of all remaining middleware**.
In scenarios without "post-processing logic," developers do not need to explicitly call `ctx.Next()`.
The processing flow will automatically proceed to the next `HandlerFunc`.


Use `End()` to manually terminate the middleware chain when needed:

```go
func (ctx *contextBase) Next() {
	ctx.index++
	// Execute all remaining middlewares in sequence until interrupted
	for ctx.index < len(ctx.handlers) {
		ctx.handlers[ctx.index](ctx)
		ctx.index++
	}
}

func (ctx *contextBase) End() {
	// Terminate the middleware chain execution early
	ctx.index = len(ctx.handlers)
}
```

> [!TIP]
> With this approach, there's no need to explicitly call `ctx.Next()` in every middleware. The chain will auto-execute.
> However, **to stop execution mid-chain**, you must call `ctx.End()` at the appropriate point.

```go
func(ctx Context) {
	if ctx.Method() != "GET" {
		ctx.End() // Interrupt further processing
		return
	}
	// ctx.Next() can be omitted; the chain continues automatically
}
```

### Example: Chain-Based Basic Authentication Middleware

```go
func NewBasicAuthFunc(names map[string]string) Middleware {
	checks := make(map[string]string, len(names))
	for name, pass := range names {
		checks[base64.StdEncoding.EncodeToString([]byte(name+":"+pass))] = name
	}
	return func(ctx eudore.Context) {
		auth := ctx.GetHeader(eudore.HeaderAuthorization)
		if len(auth) > 5 && auth[:6] == "Basic " {
			name, ok := checks[auth[6:]]
			if ok {
				ctx.SetParam(eudore.ParamBasicAuth, name)
				// Automatically proceeds to the next handler
				return
			}
		}
		ctx.SetHeader(eudore.HeaderWWWAuthenticate, "Basic")
		writePage(ctx, eudore.StatusUnauthorized, DefaultPageBasicAuth, "")
		// Ends processing
		ctx.End()
	}
}
```

## Implementation Summary

| **Feature**              | **Decoration Pattern**                                   | **Chain of Responsibility**                                 |
| ------------------------ | ----------------------------------------------------------- | ----------------------------------------------------------- |
| **Flexibility**          | Usable in all scenarios, but lacks fine-grained control     | Depends on framework design, but flexible and controllable  |
| **Granularity**          | **Global closure once, repeated closure per route**         | Static slice stores handlers independently                  |
| **Performance Impact**   | **No cost for global closure, dynamic closures may repeat** | Initialized at route registration, minimal runtime overhead |
| **Call Stack Growth**    | Increases stack depth per middleware                        | Increases only when `Next()` is executed                    |
| **Context Modification** | Directly wrap and replace the interface                     | **Relies on context implementation**                        |
| **Data Carrier**         | No external state management required                       | **Depends on context storing `[]HandlerFunc`**              |
| **State Management**     | **Hard to obtain**                                          | Directly retrieved from context state                       |

Both patterns can implement request middleware. They serve different scenarios and have **no inherent superiority or flaw**.
- **Flexibility**
  - **Middleware decoration is a highly versatile approach.** Decorators can be applied to any type of handler function, 
    including those used in chain-of-responsibility patterns, allowing middleware to wrap and nest handler functions seamlessly.
  - Chain of responsibility depends on framework design, where `Next` is explicitly called inside the handler.
- Granularity of Control
  - Middleware decoration, when used globally, cannot target specific routes or route groups.  
    When applied per route, the number of closures grows as `routes × middleware`, and data isn't shared across routes.  
    For example, in the snippet below, `NewMiddleware1` creates a new instance for every route, isolating data (`m`) to a single route. 
    To share data across routes, use `NewMiddleware2`, which generates a middleware via double closure:
  ```go
	type HandlerFunc func(Context)
	type Middleware = func(HandlerFunc) HandlerFunc

	func NewMiddleware1(next eudore.HandlerFunc) eudore.HandlerFunc {
		m := &sync.Map{}
		return func(ctx eudore.Context) {
			next(ctx)
		}
	}

	func NewMiddleware2() Middleware {
		m := &sync.Map{}
		return func(next eudore.HandlerFunc) eudore.HandlerFunc {
			return func(ctx eudore.Context) {
				next(ctx)
			}
		}
	}

	group := app.Group("/api")
	group.AddMiddleware(NewMiddleware1)
	group.AddMiddleware(NewMiddleware2())
	group.AnyFunc("/1", HandlerFunc)
	group.AnyFunc("/2", HandlerFunc)

	m2 := NewMiddleware2()
	app.AnyFunc("/api/1", NewMiddleware1(m2(HandlerFunc)))
	app.AnyFunc("/api/2", NewMiddleware1(m2(HandlerFunc)))
	```

  - Chain of responsibility uses the same `HandlerFunc` for all routes and naturally shares context-aware data across routes.
- Performance
  - Middleware decoration defines middleware as a closure: `type Middleware = func(Handler) Handler`.   
    When applied globally once, it has negligible performance impact. However, in grouped routes, repeated decoration creates multiple closures. 
    Sub-router middleware can dynamically generate `HandlerFunc` closures at runtime for greater flexibility—this approach 
    is used by frameworks like Echo—but it introduces additional CPU overhead.
  - The **chain-of-responsibility** model directly stores multiple middleware and handlers in a `[]HandlerFunc` slice, passing them to the request context. 
    Throughout the process, there are **no closures or `append` operations—only lightweight data passing.**
- Call Stack
  - Middleware decoration increases stack depth per layer.
  - Chain of responsibility only adds stack depth when `Next()` is called or misused.
- Context Modification
  - Middleware decoration can directly wrap and replace the context, example:
  ```go
	func NewLoggerFunc(next eudore.HandlerFunc) http.HandlerFunc {
		return func(ctx eudore.Context) {
			next(myContext{ctx})
		}
	}
  ```

  - In the chain model, `ctx.Next()` passes the same `ctx`. 
    To change the context type, **you must override the `Next` method**:
  ```go
	func (ctx *contextBase) Next() {
		ctx.index++
		for ctx.index < len(ctx.handlers) {
			ctx.handlers[ctx.index](ctx) // This will always pass the same ctx
			ctx.index++
		}
	}
  ```

- Data Carrier
  - The chain model relies heavily on `Context` to carry all `HandlerFunc`. 
    This is not a real issue inside the framework.
- State Management (retrieving function names, for debugging)
  - Middleware decoration would require manually injecting identifiers during runtime, which is inefficient if unused.
  - **Chain of responsibility can directly access all handler functions and extract names**, offering better debug utility.

# Eudore Middleware Package

The [github.com/eudore/eudore/middleware](https://github.com/eudore/eudore/tree/master/middleware) package contains
the default set of middleware provided by the `eudore` framework.

- Fully integrated and consistent with the main `eudore` package
- 100% unit test coverage ensures stability and reliability
- Entries below are sorted alphabetically

**Limitations:**

- These middleware do **not** support multiple replicas: `breaker`, `cache`, `dump`, `rate`
- These middleware do **not** support WebSocket: `compression`, `cache`, `timeout`
- These middleware do **not** support SSE: `cache`, `timeout`

## Options

Some middleware support the use of `Options` parameters to customize their behavior during creation. The `Godoc` defines:

```go
type Option
	func NewOptionCSRFCookie(cookie http.Cookie) Option
	func NewOptionCacheCleanup(ctx context.Context, t time.Duration) Option
	func NewOptionCircuitBreakerConfig(maxSuccesses, maxFailures int, dura, wait time.Duration) Option
	func NewOptionKeyFunc(fn func(eudore.Context) string) Option
	func NewOptionRateCleanup(ctx context.Context, t time.Duration, less int) Option
	func NewOptionRouter(router eudore.Router) Option
```

Each function’s documentation indicates which middleware it applies to.

- `NewOptionKeyFunc(fn func(eudore.Context) string) Option`: Customize how to generate a `Key` — useful for cache keys, 
  circuit breaker group keys, etc.
- `NewOptionRouter(router eudore.Router) Option`: Allows certain middleware to register route rules.
- `NewOptionCacheCleanup(ctx context.Context, t time.Duration) Option`: Customizes how expired cache entries are cleaned up.
- `NewOptionRateCleanup(ctx context.Context, t time.Duration, less int) Option`: Custom rate-limiting cleanup logic.
- `NewOptionCSRFCookie(cookie http.Cookie) Option`: Customize the CSRF cookie settings.
- `NewOptionCircuitBreakerConfig(maxSuccesses, maxFailures int, dura, wait time.Duration) Option`: Define thresholds and timeout behavior for the circuit breaker.

## NewAdminFunc

`NewAdminFunc` creates a management page handler that serves a simple admin dashboard and allows integration of other middleware data.

```go
func NewAdminFunc() Middleware {
	return func(ctx eudore.Context) {
		ctx.SetHeader(eudore.HeaderContentType, eudore.MimeTextHTMLCharsetUtf8)
		http.ServeContent(
			ctx.Response(), ctx.Request(), "",
			eudore.DefaultHandlerEmbedTime,
			strings.NewReader(DefaultPageAdmin),
		)
	}
}
```

Supported middleware with admin views (requires route registration):

- `NewMetadataFunc`
- `NewDumpFunc`
- `NewBlackListFunc`
- `NewCircuitBreakerFunc`
- `NewLookFunc`
- `NewPProfFunc`

**Make sure to apply proper permission control to these APIs to avoid leaking sensitive information.**

![Pprof page](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-af6c9e4f0c61746034bb93660cbf5c5e.png)

## NewBasicAuthFunc

`NewBasicAuthFunc` creates a middleware that performs HTTP Basic Authentication.

1. Converts the username/password `map` into a Base64-encoded `map` for fast lookup.
2. Checks if the `Authorization` header includes a valid `Basic` auth value.
3. On success, stores the username in the context via `eudore.ParamBasicAuth`.
4. On failure, returns a `401 Unauthorized` with a prompt to reauthenticate.

```go
func NewBasicAuthFunc(names map[string]string) Middleware {
	checks := make(map[string]string, len(names))
	for name, pass := range names {
		checks[base64.StdEncoding.EncodeToString([]byte(name+":"+pass))] = name
	}
	return func(ctx eudore.Context) {
		auth := ctx.GetHeader(eudore.HeaderAuthorization)
		if len(auth) > 5 && auth[:6] == "Basic " {
			name, ok := checks[auth[6:]]
			if ok {
				ctx.SetParam(eudore.ParamBasicAuth, name)
				return
			}
		}
		ctx.SetHeader(eudore.HeaderWWWAuthenticate, "Basic")
		writePage(ctx, eudore.StatusUnauthorized, DefaultPageBasicAuth, "")
		ctx.End()
	}
}
```

## NewBlackListFunc

`NewBlackListFunc` creates middleware that implements IP-based black/whitelisting using a [Binary Tree](#binary-tree) for subnet matching.

Each entry in the `data` map uses a CIDR key and a `bool` value: `true` for whitelist, `false` for blacklist.  
If the request’s `ctx.RealIP()` is not whitelisted and appears in the blacklist, it returns a `403 Forbidden` response.  
IPv4 is detected by the presence of a `.`; otherwise it's assumed to be IPv6. IP format is not validated consider using a separate middleware for that.

```go
func NewBlackListFunc(data map[string]bool, options ...Option) Middleware {
	b := &black{
		White4: new(subnetListV4),
		Black4: new(subnetListV4),
		White6: new(subnetListV6),
		Black6: new(subnetListV6),
	}
	applyOption(b, options)
	for k, v := range data {
		list, err := b.find(k, v)
		if err != nil {
			panic(err)
		}
		list.Insert(k)
	}

	return func(ctx eudore.Context) {
		ip := ctx.RealIP()
		if strings.IndexByte(ip, '.') > 0 {
			v := ip2int4(ip)
			if b.White4.Look4(v) || !b.Black4.Look4(v) {
				return
			}
		} else {
			v := ip2int6(ip)
			if b.White6.Look6(v) || !b.Black6.Look6(v) {
				return
			}
		}
		writePage(ctx, eudore.StatusForbidden, DefaultPageBlack, ip)
		ctx.End()
	}
}
```

Among them, `subnetListV4` and `subnetListV6` are 32-order binary trees (excluding root) and 128-order binary trees respectively,
implementing the `subnetList` interface; binary trees are used to represent CIDR network segments.

```go
type subnetListV4 struct {
	Childrens [2]*subnetListV4
	Data      bool
	Count     uint64
}

type subnetListV6 struct {
	Childrens [2]*subnetListV6
	Data      bool
	Count     uint64
}

type subnetList interface {
	Insert(ip string)
	Delete(ip string)
	Look4(ip uint32) bool
	Look6(ip [2]uint64) bool
	List() any
}
```

Example: allow only private IPv4 addresses:

```go
middleware.NewBlackListFunc(map[string]bool{
	"0.0.0.0/0":      false,
	"10.0.0.0/8":     true,
	"172.16.0.0/12":  true,
	"192.168.0.0/16": true,
	"::0/0":          false,
	"::1":            true,
}),
```

## NewBodyLimitFunc

`NewBodyLimitFunc` is used to create a middleware that limits the size of the request body,
limiting the maximum size of uploaded files or data to prevent malicious clients from attacking the server by sending oversized request bodies.

```go
func NewBodyLimitFunc(size int64) Middleware {
	return func(ctx eudore.Context) {
		r := ctx.Request()
		switch {
		case r.ContentLength == -1:
			// Unknown Content-Length
			var w http.ResponseWriter = ctx.Response()
			if ctx.Request().ProtoMajor == 1 {
				// ResponseWriter wrapper that handles HTTP/1
				for {
					unwraper, ok := w.(interface{ Unwrap() http.ResponseWriter })
					if !ok {
						break
					}
					w = unwraper.Unwrap()
				}
			}
			// Use MaxBytesReader to limit the Body size
			r.Body = http.MaxBytesReader(w, r.Body, size)
		case r.ContentLength > size:
			// Request body exceeds the limit
			ctx.SetHeader(eudore.HeaderConnection, "close")
			writePage(ctx, eudore.StatusRequestEntityTooLarge,
				DefaultPageBodyLimit, strconv.FormatInt(size, 10),
			)
			ctx.End()
		}
	}
}
```

1. **Handling Requests with Unknown `Content-Length`**
   - For requests with an unknown `Content-Length`, the request body is wrapped using `http.MaxBytesReader` to enforce a maximum read limit.
   - In HTTP/1, the `Unwrap` method is called recursively to retrieve the underlying `ResponseWriter`, ensuring compatibility with wrapped responses.
2. **Handling Requests that Exceed the Limit**
   - If the `Content-Length` explicitly exceeds the configured size limit, the connection is closed immediately, 
     and a `413 Request Entity Too Large` status code is returned.
   - The `writePage` method is used to return an error page that includes the specific size restriction in the response.
3. **No Processing for Acceptable `Content-Length`**
   - If the request's `Content-Length` is clearly less than or equal to the defined limit, 
    `NewBodyLimitFunc` performs no additional processing and passes the request directly to subsequent middleware or handlers.

The default `ctx.Fatal` will detect `http.MaxBytesError` and return a `413 Request Entity Too Large` response:

```go
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return StatusRequestEntityTooLarge
	}
```

## NewBodySizeFunc

`NewBodySizeFunc` is a middleware constructor designed to measure and record the actual size of the HTTP request body during processing.

It wraps the original request body to count the number of bytes read,
and after the request is handled, it assigns the actual size to the request's `ContentLength` field.
This is primarily used to enhance logging accuracy—such as recording the precise size of the request—without affecting the actual request handling logic.

```go
func NewBodySizeFunc() Middleware {
	return func(ctx eudore.Context) {
		r := ctx.Request()
		if r.ContentLength == -1 {
			reader := &readerLength{r.Body, 0}
			r.Body = reader
			defer reader.release(ctx)
			ctx.Next()
		}
	}
}

type readerLength struct {
	io.ReadCloser
	Length int64
}

func (r *readerLength) release(ctx eudore.Context) {
	r.Close()
	ctx.Request().ContentLength = r.Length
}
```

Notes:

1. Only enabled when `ContentLength == -1`
2. Transparent to client and handler logic
3. The measured size is stored in `ContentLength` after processing

## NewCORSFunc

`NewCORSFunc` is middleware for handling Cross-Origin Resource Sharing (CORS).
It matches allowed `Origin`s and automatically adds the necessary response headers.
See [CORS Process Reference][http-cors].

- `patterns`: List of allowed origins. Supports wildcard matching and defaults to `*` (allow all origins, regardless of scheme). 
  Uses a [Radix Tree](#radix-tree) for efficient origin matching.
- `headers`: Extra CORS-related headers to append upon successful validation (e.g. methods, credentials, max-age, etc.).

```go
func NewCORSFunc(patterns []string, headers map[string]string) Middleware {
	corsHeaders := make(http.Header, len(headers))
	corsHeaders[eudore.HeaderAccessControlAllowMethods] = []string{"*"}
	corsHeaders[eudore.HeaderAccessControlAllowHeaders] = []string{"*"}
	for k, v := range headers {
		// Format Header Name
		corsHeaders[textproto.CanonicalMIMEHeaderKey(k)] = []string{v}
	}

	node := new(radixNode[byte])
	if patterns == nil {
		patterns = []string{"*"}
	}
	for _, pattern := range patterns {
		node.insert(pattern, stateTrue)
	}
	return func(ctx eudore.Context) {
		origin := ctx.GetHeader(eudore.HeaderOrigin)
		host := trimScheme(origin) // Remove scheme
		// Ignore same origin
		if host == "" || host == ctx.Host() {
			return
		}

		h := ctx.Response().Header()
		headerVary(h, eudore.HeaderOrigin)
		// Radix matching
		if node.lookNode(host) == nil {
			writePage(ctx, eudore.StatusForbidden, DefaultPageCORS, host)
			ctx.End()
			return
		}

		// CORS must respond to HeaderAccessControlAllowOrigin
		h.Add(eudore.HeaderAccessControlAllowOrigin, origin)
		if ctx.Method() == eudore.MethodOptions {
			// Option method adds additional Header and returns 204
			headerCopy(h, corsHeaders)
			ctx.WriteHeader(eudore.StatusNoContent)
			ctx.End()
		}
	}
}
```

Example:

```go
app.AddMiddleware("global", middleware.NewCORSFunc(
	[]string{"example.com", "127.0.0.1:*"},
	map[string]string{
		"Access-Control-Allow-Credentials": "true",
		"Access-Control-Allow-Methods":     "GET, POST, PUT, DELETE, HEAD",
		"Access-Control-Allow-Headers":     "Content-Type,X-Request-Id,X-CustomHeader",
		"Access-Control-Expose-Headers":    "X-Request-Id",
		"Access-Control-Max-Age":           "1000",
	},
))
```

> [!WARNING]
> `NewCORSFunc` should be registered as a **global middleware**; otherwise, 
  `OPTIONS` requests may be handled by the [Router] with a `404 or 405` response, 
  preventing proper execution of the `CORS` preflight response.

## NewCSRFFunc

`NewCSRFFunc` provides CSRF protection using a **double-submit token mechanism**:
It verifies that the CSRF token in the request matches the one stored in a cookie.

More details: [CSRF Defense via HTTP Security][http-security]

The CSRF protection mechanism is based on the browser's same-origin policy:
**browsers automatically include cookies in cross-site requests, but do not allow cross-origin pages to read cookie contents**.

Leveraging this behavior, the server writes a CSRF token into a cookie,
while the frontend submits the token back to the server via a custom method (example, URL parameter or HTTP header).
The server then compares the token from the cookie with the one submitted in the request. If they do not match,
the request is considered an unauthorized cross-site attempt and is rejected.

**Implementation**: When a client visits for the first time, the server sets a `_csrf` cookie.
For **non-idempotent HTTP methods** like `POST`, `PUT`, or `DELETE`, the request must include a CSRF token that matches the value stored in the cookie.

```go
func NewCSRFFunc(key string, options ...Option) Middleware {
	c := &csrf{
		GetKeyFunc: func(ctx eudore.Context) string {
			return ctx.GetQuery(key)
		},
		Cookie: http.Cookie{
			Name: "_csrf",
		},
	}
	applyOption(c, options)
	return func(ctx eudore.Context) {
		key := ctx.GetCookie(c.Cookie.Name)
		if key == "" {
			key = eudore.GetStringRandom(32)
			newcookie := c.Cookie
			newcookie.Value = key
			ctx.SetCookie(&newcookie)
		}
		switch ctx.Method() {
		case eudore.MethodGet, eudore.MethodHead, eudore.MethodOptions, eudore.MethodTrace:
			return
		}

		// Compare Cookie and CSRF Token
		have := c.GetKeyFunc(ctx)
		if have != key {
			writePage(ctx, eudore.StatusBadRequest, DefaultPageCSRF, have)
			ctx.End()
		}
	}
}
```

> [!TIP]
> Use `GetKeyFunc` to customize how the token is retrieved from the request.

## NewCacheFunc

`NewCacheFunc` is a middleware designed to cache response content, combining **in-memory caching** with a **SingleFlight request deduplication** mechanism.

The `SingleFlight` mechanism suppresses duplicate function calls by merging concurrent identical requests into a single execution.
When multiple matching requests arrive simultaneously, only the first one is processed; the others wait for the result and reuse it.
A standard implementation is available in the extended package: [golang.org/x/sync/singleflight](https://pkg.go.dev/golang.org/x/sync/singleflight)

When used together (`Cache` + `SingleFlight`), the flow is as follows:

1. **First request** triggers the processing logic and caches the result in memory.
2. **Concurrent matching requests** are merged by `SingleFlight`, executing the handler only once.
3. All waiting requests receive the same response data.
4. **Subsequent requests** hit the cache and return the cached response instantly, skipping handler execution.

This mechanism reduces redundant computation and improves response speed on cache hits—ideal for **high-concurrency, read-only APIs**.

Notes:

- Only suitable for **idempotent interfaces**. Once cached, some requests may never reach downstream handlers.
- When multiple concurrent requests hit the same key, only one `SingleFlight` execution occurs.
- Skips non-`GET` requests, WebSocket, and SSE stream requests by default—**not suitable for long-lived `ResponseWriter` use cases** (example, WebSocket/SSE).
- Cached responses are stored in **local memory**—not recommended for large files or static resource downloads.
- `Cache` uses its own `http.Header`; **subsequent middleware cannot access previously set headers**.
- Not cluster-compatible—the cache is local to a single node and not shared across instances.

```go
func NewCacheFunc(dura time.Duration, options ...Option) Middleware {
	c := newCache(options)
	return func(ctx eudore.Context) {
		key := c.GetKeyFunc(ctx)
		if key == "" {
			return
		}
		// Get a unique Key including the response format and transfer encoding
		fullkey := fmt.Sprintf("%s:%s:%s", key,
			formatAccept(ctx.GetHeader(eudore.HeaderAccept)),
			ctx.GetHeader(eudore.HeaderAcceptEncoding),
		)

		// Get the cache group
		wait := c.load(ctx, fullkey)
		if wait == nil {
			return
		}
		defer func() {
			// waits for done and cleanup
			c.Lock()
			delete(c.waits, fullkey)
			c.Unlock()
			wait.Done()
		}()

		// Set ResponseWriter to record the response content
		now := time.Now()
		w := &responseWriterCache{
			ResponseWriter: ctx.Response(),
			h: http.Header{
				eudore.HeaderLastModified: {now.UTC().Format(http.TimeFormat)},
			},
		}
		ctx.SetResponse(w)
		defer ctx.SetResponse(w.ResponseWriter)
		ctx.Next()

		// Save the response data
		c.storage.SaveData(fullkey, &cacheResponse{
			Expired: now.Add(dura),
			Status:  w.Status(),
			Header:  w.h,
			Body:    w.w.Bytes(),
		})
	}
}
```

Cache and Middleware Ordering Considerations:
- `NewCircuitBreakerFunc`: 
  Place Cache before the circuit breaker so that only the first actual executionis counted in the circuit breaker metrics.
- `NewCompressionFunc`:
  - When Cache is before Compression, different `Accept-Encoding` headers may result in multiple versions of cached data.
  - When Cache is after Compression, it stores the **compressed response**, and cached hits return pre-compressed content directly.
- `NewRateRequestFunc`: 
  Place Cache before to ensure the token bucket is only consumed on the first request. Cache hits will **not affect rate limits**.
- `NewRequestIDFunc`: 
  If Cache is placed before, the **Request-ID of the first request is cached** and reused in all subsequent cache hits.
  This prevents setting a unique Request-ID for each request and logs may not correctly trace individual request IDs.

## NewCircuitBreakerFunc

`NewCircuitBreakerFunc` is a middleware for protecting downstream services using a **circuit breaker** mechanism.
It groups requests by a customizable key and isolates their behavior.
If a group of requests experiences a number of consecutive failures beyond a defined threshold,
the circuit breaker trips, temporarily blocking all requests to that API group.

State Transitions:

```text
             Closed
  (Successes)↑    ↓(Failures)
            Half-Open
       (Wait)↑    ↓(Failures)
              Open
```

- Closed: All requests are processed normally. If the number of consecutive failures reaches a threshold, the circuit transitions to Half-Open.
- Half-Open: A limited number of requests are allowed through as a probe. If they succeed consecutively, 
  the circuit returns to Closed. If they fail, the circuit transitions to Open again.
- Open: All requests are rejected immediately with a 503 Service Unavailable status. 
  After a certain timeout, the circuit attempts to recover by entering Half-Open.

> [!IMPORTANT]
> "Open" means the circuit breaker is triggered, and requests will be blocked. It does **not** mean the API is “open” or accessible.

The `breaker` manager maintains state and mappings for all circuit breaker groups:

```go
type breaker struct {
	sync.RWMutex
	Index              int                                // ID for new breaker group
	Routes             map[string]breakerEntry            // Mapping: group key → breaker unit
	Mapping            map[int]string                     // Mapping: ID → group key
	GetKeyFunc         func(ctx eudore.Context) string    // Returns a key to identify breaker group (default: route pattern)
	GetBreakrEntryFunc func(index int, name string) breakerEntry // Builds new breaker unit
}
```

The `breakerEntry` interface defines the behavior and state transitions of an individual circuit breaker.
It also allows for custom implementations:

```go
type breakerEntry interface {
	OnAccess() bool       // Check if the request should proceed (called before execution)
	OnSucceed() bool      // Triggered after a successful request
	OnFailed() bool       // Triggered after a failed request
	SetState(state int)   // Manually set the circuit breaker's state
}
```

The default implementation follows the state model described above.

```go
func NewCircuitBreakerFunc(options ...Option) Middleware {
	b := &breaker{
		Routes:  make(map[string]breakerEntry),
		Mapping: make(map[int]string),
		GetKeyFunc: func(ctx eudore.Context) string {
			return ctx.GetParam(eudore.ParamRoute)
		},
		GetBreakrEntryFunc: newBreakerEntryfunc(10, 10,
			400*time.Microsecond, 10*time.Second,
		),
	}
	applyOption(b, options)

	return func(ctx eudore.Context) {
		name := b.GetKeyFunc(ctx)
		if name == "" {
			return
		}

		// Get or create a circuit breaker group
		b.RLock()
		entry, ok := b.Routes[name]
		b.RUnlock()
		if !ok {
			b.Lock()
			b.Index++
			entry = b.GetBreakrEntryFunc(b.Index, name)
			b.Routes[name] = entry
			b.Mapping[b.Index] = name
			b.Unlock()
		}

		// Check if it is allowed
		if entry.OnAccess() {
			// ignore panic
			ctx.Next()
			// Record the results
			if ctx.Response().Status() < eudore.StatusInternalServerError {
				if entry.OnSucceed() {
					ctx.Infof("Breaker route %s change state to %s", name, breakerStatues[breakerStatueClosed])
				}
			} else {
				if entry.OnFailed() {
					ctx.Infof("Breaker route %s change state to %s", name, breakerStatues[breakerStatueOpen])
				}
			}
		} else {
			writePage(ctx, eudore.StatusServiceUnavailable, DefaultPageCircuitBreaker, name)
			ctx.End()
		}
	}
}
```

Admin View

Includes a UI for viewing all breaker groups and manually adjusting their states.

![Breaker page](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-4b2e7ef3c1337a9a998d22d4dc7de612.png)

## NewCompressionFunc

The `NewCompressionFunc` function creates a middleware that compresses HTTP responses using a specified compression algorithm.
It takes the name of the algorithm and a corresponding compressor constructor function.

Clients indicate their supported compression formats via the `Accept-Encoding` header,
such as `gzip, deflate, br, zstd`.
The server selects a compatible format and compresses the response accordingly.

Example:

- Client Request: `Accept-Encoding: gzip, deflate, br, zstd`
- Server Response: `Content-Encoding: gzip` and `Vary: Content-Encoding`, with the body compressed using gzip.

`Vary: Content-Encoding` signals that the response body depends on the `Content-Encoding` header.
Therefore, caching systems must include `Content-Encoding` as part of their cache key, alongside `Method+Path`.  
For instance, if one request uses `Content-Encoding: gzip` and another uses `deflate`,
the server must not return a deflate-compressed response to a gzip client, as it would result in decoding errors.
The `HeaderVary` declaration ensures the cache's correctness.

Although Gzip is the most common HTTP compression method,
Brotli (`br`) and Zstandard (`zstd`) offer better performance and are often used in HTTPS scenarios.
Compression is applied **only to server responses**,
not to client request bodies. This is mainly because clients cannot be certain whether the server supports compressed request payloads,
so request compression is disabled by default. Even if the server does support compression,
it must be explicitly negotiated via the `HeaderContentEncoding` header before it can be enabled.

Compression is enabled only if the client supports the given algorithm and the request is not an `Upgrade` request.
The `eudore.ResponseWriter` is replaced to handle compression on-the-fly during response writing:

```go
func NewCompressionFunc(name string, fn func() any) Middleware {
	pool := newCompressPool(name, fn)
	return func(ctx eudore.Context) {
		// check enable compression
		if !strings.Contains(ctx.GetHeader(eudore.HeaderAcceptEncoding), name) ||
			ctx.GetHeader(eudore.HeaderConnection) == eudore.HeaderValueUpgrade {
			return
		}

		handlerCompress(ctx, pool)
	}
}

func handlerCompress(ctx eudore.Context, pool *sync.Pool) {
	// init ResponseWriter
	w := pool.Get().(*responseWriterCompress)
	w.ResponseWriter = ctx.Response()
	w.Buffer = w.Buffer[0:0]
	w.State = compressionStateUnknown
	defer w.Close(pool)

	ctx.SetResponse(w)
	ctx.Next()
}

func newCompressPool(name string, fn func() any) *sync.Pool {
	return &sync.Pool{
		New: func() any {
			return &responseWriterCompress{
				Name:   name,
				Writer: fn().(compressor),
				Buffer: make([]byte, CompressionBufferLength),
			}
		},
	}
}
```

> [!IMPORTANT]
> A `*sync.Pool` is used to cache `*responseWriterCompress` instances, which include a `compressor` that handles compression.

```go
type compressor interface {
	Reset(w io.Writer)
	Write(b []byte) (int, error)
	Flush() error
	Close() error
}
```

All compression writers implement the `compressor` interface, making it suitable for handling any encoding format generically,
such as [gzip.Writer](https://pkg.go.dev/compress/gzip#Writer).

Compression is disabled in the following scenarios:

- The request is an `Upgrade` (example, WebSocket), where the response body is not processed.
- The `HeaderContentEncoding` is not set or is `identity`, indicating compression is disabled.
- The response body is too small—compressing it would increase size. 
  Compression is skipped for body sizes below `CompressionBufferLength` (1024 bytes), including `MethodHead` requests.
- The content is already in a compressed format data(example, `.zip`, `.jpg`, `.mp4`), where recompression offers little benefit.

> [!TIP]
> Since the compressed body length is unpredictable, `HeaderContentLength` is removed and `chunked` transfer encoding is used instead.

## `NewCompressionMixinsFunc`

`NewCompressionMixinsFunc` supports multiple compression methods.
It negotiates based on the client's `Accept-Encoding` header and matches them in order
according to the server-defined encoding priority to select a compression format supported by the client for the response.

```go
func NewCompressionMixinsFunc(compresss map[string]func() any) Middleware {
	names, pools := initCompress(compresss)
	return func(ctx eudore.Context) {
		// Basic compression check
		encoding := ctx.GetHeader(eudore.HeaderAcceptEncoding)
		if encoding == "" ||
			encoding == CompressionNameIdentity ||
			ctx.GetHeader(eudore.HeaderConnection) ==
				eudore.HeaderValueUpgrade {
			return
		}

		// Determine in order of priority whether the client supports this encoding
		for i := range names {
			if strings.Contains(encoding, names[i]) {
				handlerCompress(ctx, pools[i])
				return
			}
		}
	}
}
```

During the `initCompress` initialization process,
compression algorithms are prioritized based on the order defined in `DefaultCompressionOrder`,
which determines the selection sequence among multiple encoding methods:

```go
var DefaultCompressionEncoder = map[string]func() any{
	CompressionNameGzip:    compressionWriterGzip,
	CompressionNameDeflate: compressionWriterFlate,
}
var DefaultCompressionOrder = []string{
	CompressionNameZstandard,
	CompressionNameBrotli,
	CompressionNameGzip,
	CompressionNameDeflate,
}
func initCompress(compresss map[string]func() any) ([]string, []*sync.Pool) {
	if compresss == nil {
		compresss = DefaultCompressionEncoder
	}

	names := make([]string, 0, len(compresss))
	pools := make([]*sync.Pool, 0, len(compresss))
	for name := range compresss {
		names = append(names, name)
	}
	// Encoding Priority
	sort.Slice(names, func(i, j int) bool {
		return getCompresssOrder(names[i]) < getCompresssOrder(names[j])
	})

	for _, name := range names {
		pools = append(pools, newCompressPool(name, compresss[name]))
	}
	return names, pools
}
func getCompresssOrder(val string) int {
	for i := range DefaultCompressionOrder {
		if val == DefaultCompressionOrder[i] {
			return i
		}
	}
	return len(DefaultCompressionOrder)
}
```

The Go standard library supports `compress/flate` and `compress/gzip` by default.
To enable Brotli (`br`) and Zstandard (`zstd`), you need to implement them manually.

Adding support for Brotli and Zstandard:

```go
import "github.com/andybalholm/brotli"
import "github.com/klauspost/compress/zstd"
// Add br and zstd to the global default compression method
func init() {
	middleware.DefaultCompressionEncoder[middleware.CompressionNameBrotli] = func() any {
		return brotli.NewWriter(nil)
	}
	middleware.DefaultCompressionEncoder[middleware.CompressionNameZstandard] = func() any {
		w, _ := zstd.NewWriter(nil)
		return w
	}
}

	// Explicitly pass the 4 compression methods used.
	middleware.NewCompressionMixinsFunc(map[string]func() any{
		CompressionNameGzip: func() any {
			return gzip.NewWriter(nil)
		},
		CompressionNameDeflate: func() any {
			w, _ := flate.NewWriter(nil, flate.DefaultCompression)
			return w
		},
		middleware.CompressionNameBrotli: func() any {
			return brotli.NewWriter(nil)
		},
		middleware.CompressionNameZstandard: func() any {
			w, _ := zstd.NewWriter(nil)
			return w
		},
	})
```

## NewDumpFunc

`NewDumpFunc` is used to create a middleware that intercepts and collects request and response data,
then sends it in real time to all connected clients via WebSocket for debugging and inspection.

The request/response capture logic is only activated when there are active WebSocket client connections.
It gathers request information by reading from `*http.Request`,
and implements a custom `ResponseWriter` interface to intercept and log response data.

```go
func NewDumpFunc(router eudore.Router) Middleware {
	var d dump
	router.GetFunc("/dump/connect", d.handler)
	// Construct and send dump information
	release := func(ctx eudore.Context, w *responseWriterDump) {
		req := ctx.Request()
		body, _ := ctx.Body()
		msg := &dumpMessage{
			Time:           time.Now().Format(eudore.DefaultContextFormatTime),
			Path:           ctx.Path(),
			Host:           ctx.Host(),
			RemoteAddr:     req.RemoteAddr,
			Proto:          req.Proto,
			Method:         req.Method,
			RequestURI:     req.RequestURI,
			RequestHeader:  req.Header,
			RequestBody:    body,
			Status:         w.Status(),
			ResponseHeader: w.Header(),
			ResponseBody:   w.GetBodyData(),
			Params:         *ctx.Params(),
			Handlers:       getContextHandlerName(ctx),
		}

		// Handling panic messages
		r := recover()
		if r != nil {
			msg.Status = eudore.StatusInternalServerError
			msg.ResponseBody = fmt.Appendf(nil, "panic: %v", r)
			d.writeMessage(msg)
			panic(r)
		}
		// Send request data
		d.writeMessage(msg)
	}
	return func(ctx eudore.Context) {
		// Skip if no listening client
		if d.number() == 0 {
			return
		}

		// Wraps the response writer to intercept the response content
		w := &responseWriterDump{ResponseWriter: ctx.Response()}
		defer release(ctx, w)
		_, err := ctx.Body()
		if err != nil {
			ctx.Fatal(err)
			return
		}

		ctx.SetResponse(w)
		ctx.Next()
	}
}
```

> [!WARNING]
> This is an **experimental middleware**. Use with caution and enforce access control.
> The request and response bodies will be fully loaded into memory, which may lead to high memory usage for large requests.

Example Dump Output:

![Dump page](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-cdd79f5907716410c3e0252e1cda44ae.png)

## NewGzipFunc

`NewGzipFunc` creates middleware that compresses the response body using the **gzip** algorithm.
It is a simplified wrapper over [NewCompressionFunc](#newcompressionfunc):

```go
func NewGzipFunc() Middleware {
	return NewCompressionFunc(CompressionNameGzip, compressionWriterGzip)
}
```

## NewHeaderAddFunc

`NewHeaderAddFunc` creates middleware that **appends specific HTTP headers** to every response.

It accepts an `http.Header` object `h`. For each request, it appends all the key-value pairs in `h` to the response headers.
If a header already exists, it uses `append` rather than replacing the value to ensure existing headers are preserved.

Common use cases include setting `Server`, `Cache-Control`, or custom metadata headers.

```go
func NewHeaderAddFunc(h http.Header) Middleware {
	if len(h) == 0 {
		return nil
	}
	return func(ctx eudore.Context) {
		header := ctx.Response().Header()
		for k, v := range h {
			header[k] = append(header[k], v...)
		}
	}
}
```

## NewHeaderAddSecureFunc

`NewHeaderAddSecureFunc` is an enhanced version of `NewHeaderAddFunc`.
It automatically injects **standard security headers** in addition to user-provided headers, improving browser-side security.

Default headers added:

- `X-Content-Type-Options: nosniff` — prevents MIME type sniffing
- `X-Frame-Options: SAMEORIGIN` — prevents clickjacking
- `X-XSS-Protection: 1; mode=block` — enables basic XSS filtering in browsers

The user-provided headers (parameter `h`) will be merged into the default security headers.
If a key already exists, the values will be appended rather than overwritten.

The final header writing is performed using `NewHeaderAddFunc`.

```go
func NewHeaderAddSecureFunc(h http.Header) Middleware {
	header := http.Header{
		eudore.HeaderXContentTypeOptions: []string{"nosniff"},
		eudore.HeaderXFrameOptions:       []string{"SAMEORIGIN"},
		eudore.HeaderXXSSProtection:      []string{"1; mode=block"},
	}
	headerCopy(header, h)
	return NewHeaderAddFunc(header)
}
```

## NewHeaderDeleteFunc

`NewHeaderDeleteFunc` creates a middleware that determines whether to remove specific request headers based on the client's IP address,
in order to prevent spoofed headers from being passed to the server.

The core purpose of this middleware is to intercept forged upstream proxy headers (such as `X-Real-IP`, `X-Forwarded-For`, etc.) sent by clients.
These headers are typically set by reverse proxies like Nginx or Envoy and should not be directly sent by external clients.

The middleware checks whether the request's source IP is in a trusted IP list (which defaults to internal and localhost ranges).
If not, the specified headers will be stripped from the request.

Default protected headers:

- `X-Real-IP`
- `X-Forwarded-For`
- `X-Forwarded-Host`
- `X-Forwarded-Proto`
- `X-Request-ID`
- `X-Trace-ID`

```go
func NewHeaderDeleteFunc(iplist, names []string) Middleware {
	if iplist == nil {
		iplist = []string{
			"127.0.0.1", "10.0.0.0/8", "172.16.0.0/12", "192.0.0.0/24",
		}
	}
	if names == nil {
		names = []string{
			eudore.HeaderXRealIP, eudore.HeaderXForwardedFor,
			eudore.HeaderXForwardedHost, eudore.HeaderXForwardedProto,
			eudore.HeaderXRequestID, eudore.HeaderXTraceID,
		}
	}

	// The IP segment matching algorithm of [NewBlackListFunc] is reused.
	list := &subnetListMixin{
		V4: &subnetListV4{},
		V6: &subnetListV6{},
	}
	for _, ip := range iplist {
		list.Insert(ip)
	}
	return func(ctx eudore.Context) {
		addr := ctx.Request().RemoteAddr
		if addr == "pipe" {
			return
		}
		addr = addr[:strings.LastIndexByte(addr, ':')]
		// ipv6
		if len(addr) > 1 && addr[0] == '[' {
			addr = addr[1 : len(addr)-1]
		}

		if list.Look(addr) {
			return
		}
		h := ctx.Request().Header
		for _, name := range names {
			h.Del(name)
		}
	}
}
```

This middleware is suitable for scenarios where the service is deployed behind a proxy layer.
It ensures that only requests from trusted proxies can retain proxy-related headers,
thereby protecting the service from header spoofing attacks.

## NewHealthCheckFunc

`NewHealthCheckFunc` creates middleware for a **health check endpoint**.

It inspects registered components in `context.Context` using `eudore.ContextKeyAppValues`.
If any component implements a `Metadata() any` method and has a `Health=false` field, the server responds with `503`.

- On **unhealthy** components: returns `503 Service Unavailable`, along with the component name
- On all **healthy**: responds with `200 OK` and body `OK`
- This is a simplified version of [`NewMetadataFunc`](#newmetadatafunc).

```go
func NewHealthCheckFunc(app context.Context) Middleware {
	return func(ctx eudore.Context) {
		vals := app.Value(eudore.ContextKeyAppValues).([]any)
		for i := 0; i < len(vals); i += 2 {
			meta := anyMetadata(vals[i+1])
			if meta != nil && !handlerHealthValue(meta) {
				// Health=false exists
				writePage(ctx, eudore.StatusServiceUnavailable, DefaultPageHealth, fmt.Sprint(vals[i]))
				return
			}
		}
		_, _ = ctx.WriteString("OK")
	}
}
```

Registering the route:

```go
app.GetFunc("/health", middleware.NewHealthCheckFunc(app))
```

## NewLoggerFunc

`NewLoggerFunc` creates a middleware that outputs access logs for requests.
It records core information of each HTTP request, along with optional fields, in a structured logging format.

Default Fields (`middleware.DefaultLoggerFixedFields`):

- `host` – Host header
- `method` – HTTP method
- `path` – Request path
- `proto` – HTTP protocol version
- `realip` – Client real IP
- `route` – Matched route pattern
- `status` – Response status code
- `bytes-out` – Response body length
- `duration` – Time to process the request (seconds)

Optional Fields (`middleware.DefaultLoggerOptionalFields`) via `params`:

- `param:<name>` – Parameter from `ctx.GetParam(name)`
- `request:<Header>` – Request header value
- `response:<Header>` – Response header value
- `cookie:<name>` – Cookie value
- `remote-addr` – connect remote addr
- `scheme` – `http` or `https`
- `querys` – Raw query string
- `byte-in` – Request body length

> [!TIP]
> The default configuration params are: `response:X-Request-Id` and `response:X-Trace-Id`.
> For custom values such as URI parameters or GEO data, 
  they can be passed into `Params` by a preceding middleware and then logged in the access logs for analysis.
> If the client's request body uses `chunked` transfer encoding, the `byte-in` field may not capture the full request body size. 
  In such cases, [NewBodySizeFunc](#newbodysizefunc) can be used to improve message statistics.

```go
func NewLoggerFunc(log eudore.Logger, params ...string) Middleware {
	call := loggerInit(log, params)
	return func(ctx eudore.Context) {
		now := time.Now()
		ctx.Next()
		call(ctx, now)
	}
}
func loggerInit(log eudore.Logger, params []string) func(eudore.Context, time.Time) {
	log = log.WithField(eudore.ParamDepth, eudore.DefaultLoggerDepthKindDisable).
		WithField("logger", true)
	if params == nil {
		params = []string{"response:X-Request-Id", "response:X-Trace-Id"}
	}
	return func(ctx eudore.Context, now time.Time) {
		r, w := ctx.Request(), ctx.Response()
		status := w.Status()
		// const fields
		out := log.WithField("time", now).
			WithFields(DefaultLoggerFixedFields[:], []any{
				r.Host, r.Method, r.URL.Path, r.Proto,
				ctx.RealIP(), ctx.GetParam(eudore.ParamRoute),
				status, w.Size(),
				eudore.GetStringDuration(time.Since(now) / 1000),
			})

		// Adding dynamic fields
		rh, wh := r.Header, w.Header()
		for _, key := range params {
			pos := strings.IndexByte(key, ':')
			switch pos {
			case 5: // param:
				key = key[6:]
				out = loggerValue(out, loggerName(key), ctx.GetParam(key))
			case 7: // request:
				key = key[8:]
				out = loggerValue(out, loggerName(key), rh.Get(key))
			case 8: // response:
				key = key[9:]
				out = loggerValue(out, loggerName(key), wh.Get(key))
			case 6: // cookie:
				key = key[7:]
				out = loggerValue(out, loggerName(key), ctx.GetCookie(key))
			default:
				fields := DefaultLoggerOptionalFields
				switch key {
				case fields[0]:
					out = out.WithField(fields[0], loggerRemote(r.RemoteAddr))
				case fields[1]:
					out = out.WithField(fields[1], loggerScheme(r.TLS != nil))
				case fields[2]:
					out = out.WithField(fields[2], r.URL.RawQuery)
				case fields[3]:
					out = out.WithField(fields[3], r.ContentLength)
				}
			}
		}

		// Setting the level
		if status < 500 {
			out.Info()
		} else {
			if err := ctx.Err(); err != nil {
				out = out.WithField("error", err.Error())
			}
			out.Error()
		}
	}
}
```

Notes:

- When the response status code is in the 5xx range (example, 500, 502), 
  the log level is automatically elevated to `LoggerError`, and an error field is included. 
  In other cases, the output is at `LoggerInfo` level.
- If multiple parameters generate fields with the same name, it may cause duplicate fields in the log output, 
  leading to parsing failures in structured logs (such as JSON).
- This middleware **does not handle panics** and should be placed before `NewRecoveryFunc`.
- The log timestamp represents the moment the request was received, not when it was completed.
- The recorded request duration is the time before `ctx.Next()` is called, representing the full execution time of the middleware chain.

**Example usage:**

```go
middleware.NewLoggerFunc(app,
	"remote_addr",
	"scheme",
	"querys",
	"byte_in",
	"response::X-Request-Id",
	"response:response:X-Trace-Id",
	"response:Location",
	"param:path",
	"cookie:sessionid",
)
```

**Sample logs:**

```json
{
	"time": "none",
	"level": "INFO",
	"host": "internalhost",
	"method": "GET",
	"path": "/",
	"proto": "HTTP/1.1",
	"realip": "172.17.0.1",
	"route": "",
	"status": 404,
	"bytes_out": 208,
	"duration": 0.000038,
	"remote_addr": "pipe",
	"scheme": "http",
	"querys": "",
	"byte_in": 0,
	"x_forwarded_for": "172.17.0.1",
	"x_request_id": "cd74890f83d8fe916984cce05477a209"
}
{
	"time": "none",
	"level": "ERROR",
	"host": "internalhost",
	"method": "POST",
	"path": "/500",
	"proto": "HTTP/1.1",
	"realip": "127.0.0.1",
	"route": "/500",
	"status": 500,
	"bytes_out": 211,
	"duration": 0.00006,
	"remote_addr": "pipe",
	"scheme": "http",
	"querys": "",
	"byte_in": 0,
	"x_request_id": "485dec27401baf019ff1ce999b2c9fa3",
	"error": "test error"
}
```

> [!TIP]
> The `duration` is always measured in seconds, with a precision of either 3 or 6 decimal places. 
  It is processed by the [eudore.GetStringDuration] function for easier viewing and analysis.

## NewLoggerWithEventFunc

`NewLoggerWithEventFunc` creates an access logging middleware optimized for Server-Sent Events (SSE) requests.
Its behavior is similar to `NewLoggerFunc`, with the key difference being: **it writes logs earlier for SSE requests to avoid distorted metrics**.

When using `NewLoggerFunc` with regular requests, the `duration` field records the total time from
when the request was received to when the response finishes.
However, for SSE requests (`Accept: text/event-stream`), the connection may remain open for minutes or hours.
Logging only occurs when the connection closes, resulting in:

- `duration` values far exceeding normal ranges.
- Significant logging delay—logs are written only upon disconnection.
- Log analysis systems may misjudge request performance.

To address this, the middleware detects SSE requests and records the access log when `Flush()` is first called—i.e.,
when data is first pushed to the client.
All other behaviors remain consistent with `NewLoggerFunc`.

- For non-SSE requests: logs are recorded immediately after `ctx.Next()`.
- For SSE requests: the `ResponseWriter` is wrapped to intercept `Flush()`, and logs are recorded on its first call.
- Subsequent `Flush()` calls do not trigger duplicate log entries.

```go
func NewLoggerWithEventFunc(log eudore.Logger, params ...string) Middleware {
	call := loggerInit(log, params)
	return func(ctx eudore.Context) {
		now := time.Now()
		// Non-SSE requests: process normally
		if ctx.GetHeader(eudore.HeaderAccept) != eudore.MimeTextEventStream {
			ctx.Next()
			call(ctx, now)
			return
		}

		// SSE requests: wrap ResponseWriter and intercept Flush
		w := &responseWriteFlush{
			ResponseWriter: ctx.Response(),
			ctx:            ctx,
			now:            now,
			call:           call,
		}
		ctx.SetResponse(w)
		ctx.Next()
		// Manual flush to write the log
		w.flush()
	}
}

type responseWriteFlush struct {
	eudore.ResponseWriter
	ctx  eudore.Context
	now  time.Time
	call func(eudore.Context, time.Time)
}

func (w *responseWriteFlush) Flush() {
	w.flush()
	w.ResponseWriter.Flush()
}

func (w *responseWriteFlush) flush() {
	if w.call != nil {
		// Write the log only once
		w.call(w.ctx, w.now)
		w.call = nil
	}
}
```

This middleware accepts the same parameters as [NewLoggerFunc](#newloggerfunc) and is fully compatible in usage.
It simply adds extra handling for SSE requests. For example:

```go
middleware.NewLoggerWithEventFunc(app,
	"response:X-Request-Id",
)
```

## `NewLoggerLevelFunc`

`NewLoggerLevelFunc` creates a middleware that dynamically sets the log level for [Context].

The middleware uses a user-defined function `fn` to determine the desired `LoggerLevel` for the current request context.
The supported log levels are:

- `0`: `LoggerDebug`
- `1`: `LoggerInfo`
- `2`: `LoggerWarning`
- `3`: `LoggerError`
- `4`: `LoggerFatal`

By default, the conversion function checks the `eudore_debug` query parameter in the URI to determine the log level. For example:

```
GET /api/foo?eudore_debug=1
```

This sets the log level for the current request to `LoggerInfo`.

If the returned value from the conversion function is outside the range `[0–5)`, the middleware will ignore it and leave the log level unchanged.

```go
func NewLoggerLevelFunc(fn func(ctx eudore.Context) int) Middleware {
	if fn == nil {
		fn = func(ctx eudore.Context) int {
			level := ctx.GetQuery("eudore_debug")
			if level != "" {
				return eudore.GetAnyByString[int](level)
			}
			return -1
		}
	}
	return func(ctx eudore.Context) {
		l := fn(ctx)
		if -1 < l && l < 6 {
			log := ctx.Value(eudore.ContextKeyLogger).(eudore.Logger)
			level := eudore.LoggerLevel(l)
			if log.GetLevel() != level {
				log = log.WithField("logger", true)
				log.SetLevel(level)
				ctx.SetValue(eudore.ContextKeyLogger, log)
			}
		}
	}
}
```

This middleware is ideal for development or debugging environments,
allowing you to adjust the **log level of individual requests** via query parameters without modifying the global log configuration.
It’s helpful for troubleshooting or tracing specific workflows.

In production environments, use this middleware with caution and implement strict security controls.
Recommended practices for a custom conversion function `fn(ctx)` include:

- **Source restriction**: Only allow requests from trusted IPs or with specific headers/tokens.
- **Path restriction**: Apply dynamic log control only to specific routes.
- **Level restrictions**: Prevent log levels from being elevated to `Debug` to avoid information leakage.

For any request that does not meet the security conditions, `fn(ctx)` should return `-1`, and the middleware will skip log level modification,
ensuring the default logging policy remains intact.

## `NewLookFunc`

`NewLookFunc` produces a handler for **inspectable data views** on your web pages.
It supports multiple rendering formats:

```go
func NewLookFunc(data any) Middleware {
	// Support passing in dynamic functions to generate data
	fn, ok := data.(func(eudore.Context) any)
	if !ok {
		fn = func(eudore.Context) any {
			return data
		}
	}
	return func(ctx eudore.Context) {
		doc := strings.TrimSuffix(ctx.GetQuery("godoc"), "/")
		look := &lookValue{
			lookConfig: &lookConfig{
				Depth:   eudore.GetAnyByString(ctx.GetQuery("d"), 10), // Show maximum level
				ShowAll: eudore.GetAnyByString(ctx.GetQuery("all"), false), // Whether to include non-exported fields
				Godoc:   eudore.GetAnyByString(doc, eudore.DefaultGodocServer), // godoc link address
				Refs:    make(map[uintptr]*lookValue),
				Depths:  make(map[uintptr]int),
			},
		}

		v := fn(ctx)
		if look.ShowAll && v != nil {
			v = reflect.ValueOf(v)
		}
		// Use GetValueByPath to process path information
		val, err := eudore.GetValueByPath(v, strings.ReplaceAll(ctx.GetParam("*"), "/", "."), nil)
		if err != nil {
			ctx.Fatal(err)
			return
		}
		if val.CanAddr() {
			val = val.Addr()
		}
		// Scan and construct data structures
		look.Scan(val, 0)

		path := strings.TrimSuffix(ctx.Path(), "/")
		raw := ctx.Request().URL.RawQuery
		// Return data in different formats according to the request header or format parameter
		switch getRequestFormat(ctx) {
		case QueryFormatJSON:
			_ = eudore.HandlerDataRenderJSON(ctx, look)
		case QueryFormatHTML:
			data := viewData{
				ctx.GetParam("*"),
				eudore.GetAnyByString(ctx.GetQuery("width"), 60),
				look,
			}
			tmpl := getLookTemplate(path, raw)
			ctx.SetHeader(headerContentType, eudore.MimeTextHTMLCharsetUtf8)
			err := tmpl.ExecuteTemplate(ctx, "view", data)
			fmt.Println(err)
		default:
			tmpl := getLookTemplate(path, raw)
			ctx.SetHeader(headerContentType, eudore.MimeTextPlainCharsetUtf8)
			_ = tmpl.ExecuteTemplate(ctx, "text", look)
		}
	}
}
```

Route example:

```go
admin.GetFunc("/look/*", middleware.NewLookFunc(app))
```

> [!TIP]
> If you register the `NewLookFunc` route, 
  it is strongly recommended to implement access control to prevent unauthorized access 
  from exposing metadata or internal state of application components, which could lead to sensitive data leakage.

The `/eudore/debug/look/` page displays data structures in HTML format. The `Logger` field on line 6 is collapsed by default.
For composite structures, you can expand or collapse fields using the `+` and `-` icons, allowing for quick navigation and inspection of data content.

Field names are clickable to expand their sub-properties,
and type names link to the corresponding `godoc` type definitions for in-depth exploration of the structure.

![Look page](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-721245ab94b49cda4a03f270d41b00e0.png)

Developers can configure the following URI parameters to control the display behavior
as needed (you can view the available parameters using the browser's F12 developer tools):

- `d=10`: Controls the maximum depth of nested structures displayed.
- `all=false`: Determines whether to show unexported (private) fields.
- `format=html/json/text`: Sets the response output format.
- `godoc=https://golang.org`: Sets the base URL for type links that point to `godoc`.
- `width=60`: Sets the indentation width for each level in HTML format.

## NewMetadataFunc

`NewMetadataFunc` creates middleware that returns metadata of all components registered in the current application.

It fetches `eudore.ContextKeyAppValues` from the application’s `context.Context` and renders it as output. Two query modes are supported:

- **Single metadata query**: Uses the route parameter `name` to return the metadata of a specific component.
- **All metadata**: If `name` is not provided, returns the full metadata map.

If any metadata contains the field `Health=false`, the response status will be set to `503 Service Unavailable`,
but the metadata will still be returned.

```go
func NewMetadataFunc(app context.Context) Middleware {
	return func(ctx eudore.Context) {
		// Metadata of the specified object
		name := ctx.GetParam("name")
		if name != "" {
			meta := anyMetadata(app.Value(eudore.NewContextKey(name)))
			if meta != nil {
				_ = ctx.Render(meta)
			} else {
				eudore.HandlerRouter404(ctx)
			}
			return
		}

		vals := app.Value(eudore.ContextKeyAppValues).([]any)
		healthy := true
		// Get all Metadata
		metas := make(map[string]any, len(vals)/2)
		for i := 0; i < len(vals); i += 2 {
			meta := anyMetadata(vals[i+1])
			if meta != nil {
				if healthy {
					// Check Status
					healthy = handlerHealthValue(meta)
				}
				metas[fmt.Sprint(vals[i])] = meta
			}
		}
		if !healthy {
			// Setting 503
			ctx.WriteStatus(eudore.StatusServiceUnavailable)
		}
		_ = ctx.Render(metas)
	}
}
```

The function `anyMetadata(i any)` attempts to call the component's `Metadata() any` method to extract its metadata.
This interface is optional, and components may choose not to implement it.

```go
func anyMetadata(i any) any {
	metaer, ok := i.(interface{ Metadata() any })
	if ok {
		return metaer.Metadata()
	}
	return nil
}
```

The `handlerHealthValue(i any)` function extracts a `Health` field using reflection:

- If a `Health` field exists and is of type `bool`, its value is used.
- If not, the default is `true` (healthy).
- It supports dereferencing pointers and interfaces.

```go
func handlerHealthValue(i any) bool {
	iValue := reflect.ValueOf(i)
	for {
		switch iValue.Kind() {
		case reflect.Ptr, reflect.Interface:
			iValue = iValue.Elem()
		case reflect.Struct:
			iValue = iValue.FieldByName("Health")
			if iValue.Kind() == reflect.Bool {
				return iValue.Bool()
			}
			return true
		default:
			return true
		}
	}
}
```

Route registration:

```go
admin.GetFunc("/metadata/*", middleware.NewMetadataFunc(app))
```

> [!TIP]
> You should apply permission control when registering this route to prevent unauthorized users from accessing sensitive internal metadata.

Sample JSON output:

```json
{
	"client": {
		"health": true,
		"name": "eudore.clientStd",
		"transport": "*http.Transport",
		"hooks": [
			"timeout timeout=30s",
			"redirect"
		]
	},
	"config": {
		"health": true,
		"name": "eudore.configStd"
	},
	"router": {
		"health": true,
		"name": "eudore.routerStd",
		"core": "*eudore.routerCoreMux",
		"allMethod": [
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"HEAD",
			"PATCH",
			"OPTIONS",
			"CONNECT",
			"TRACE"
		],
		"methods": [
			"GET",
			"GET",
			"404",
			"405",
			"GET"
		],
		"paths": [
			"/metrics",
			"/health",
			"",
			"",
			"/custom"
		],
		"params": [
			[
				"route",
				"/metrics"
			],
			[
				"route",
				"/health"
			],
			[
				"route",
				""
			],
			[
				"route",
				""
			],
			[
				"route",
				"/custom"
			]
		],
		"handlerNames": [
			[
				"github.com/prometheus/client_golang/prometheus/promhttp.InstrumentHandlerCounter.func1(NewHandlerHTTPFunc1)"
			],
			[
				"github.com/eudore/eudore/middleware.NewHealthCheckFunc.func1"
			],
			[
				"github.com/eudore/eudore.HandlerRouter404"
			],
			[
				"github.com/eudore/eudore.HandlerRouter405"
			],
			[
				"main.main.NewPreFunc.func7",
				"main.main.NewPostFunc.func8",
				"main.main.NewPrePostFunc.func9"
			]
		]
	},
	"server": {
		"health": true,
		"name": "eudore.serverStd",
		"ports": [
			"[::]:8088"
		],
		"errorCount": 0
	}
}
```

> [!TIP]
> To save space, the `router` section of the data has been manually removed.

## NewPProfFunc

`NewPProfFunc` creates a handler for the `net/http/pprof` profiling tool,
and enhances it with `handlerPProfGoroutine` and `handlerPPorfIndex` to support multiple response formats and clickable links to `godoc`.

```go
var DefaultPProfHandlers = map[string]http.Handler{
	"cmdline": http.HandlerFunc(pprof.Cmdline),
	"profile": http.HandlerFunc(pprof.Profile),
	"symbol":  http.HandlerFunc(pprof.Symbol),
	"trace":   http.HandlerFunc(pprof.Trace),
	...
}

func NewPProfFunc() Middleware {
	return func(ctx eudore.Context) {
		name := ctx.GetParam("*")
		if handler, ok := DefaultPProfHandlers[name]; ok {
			handler.ServeHTTP(ctx.Response(), ctx.Request())
			return
		}
		switch name {
		case "goroutine":
			handlerPProfGoroutine(ctx)
		default:
			handlerPPorfIndex(ctx)
		}
	}
}
```

Register with:

```go
admin.GetFunc("/pprof/*", middleware.NewPProfFunc())
```

The `/eudore/debug/pprof/goroutine?debug=1` page displays the current runtime goroutine stack traces.
The content is rendered in HTML and supports navigation features:

- The left side shows the function's definition location in `godoc`.
- The right side provides clickable `godoc` source code links (blue text indicates clickable addresses).

The page also supports multiple response formats, such as JSON or plain text,
making it adaptable for various use cases like debugging, data collection, or visualization.

![Pprof page](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-f60d67e9e4bd8cae58a3cf3161c994d3.png)

> [!TIP]
> The default godoc link is `https://golang.org`, which may not reflect older versions accurately.
> You can override this via the `godoc` query parameter or set `eudore.DefaultGodocServer`.

## NewRateRequestFunc

`NewRateRequestFunc` is a rate-limiting middleware based on the [Token Bucket](#token-bucket) algorithm.

The `*rate` object acts as the control center of the limiter.
It maintains a map of `rateBucket`s identified by a key,
allowing rate limiting to be applied per user or other dimensions.

By default, the key is the user's IP address, but it can be customized to use user IDs or a combination of identifiers.

```go
func newRate(speed, total int64, options []Option) *rate {
	r := &rate{
		visitors: make(map[string]*rateBucket),
		GetKeyFunc: func(ctx eudore.Context) string {
			return ctx.RealIP()
		},
		speed: int64(time.Second) / speed,
		total: int64(time.Second) / speed * total,
	}
	applyOption(r, options)

	return r
}
```

During the rate-limiting process, the middleware first extracts a unique identifier from
the request (such as IP, user ID, or token)to select the corresponding token bucket.
The bucket then determines whether the request should be allowed, based on the configured rate and burst capacity.

The result of rate limiting is conveyed through HTTP headers,
indicating status information (example, whether rate-limited, remaining tokens, next allowed access time),
making it easier for the client to understand and handle retries accordingly.

```go
func NewRateRequestFunc(speed, total int64, options ...Option) Middleware {
	r := newRate(speed, total, options)
	return func(ctx eudore.Context) {
		key := r.GetKeyFunc(ctx)
		if key == "" {
			return
		}
		now, at, ok := r.GetVisitor(key).Allow()
		state := now - at
		ctx.SetHeader(eudore.HeaderXRateLimit, fi64(r.total/r.speed))
		ctx.SetHeader(eudore.HeaderXRateReset, fi64((at+r.total)/1000000000))
		if ok {
			ctx.SetHeader(eudore.HeaderXRateRemaining, fi64(state/r.speed))
			return
		}

		retry := int((r.speed - state) / 1000000000)
		if retry < DefaultRateRetryMin {
			retry = DefaultRateRetryMin
		}
		ctx.SetHeader(eudore.HeaderRetryAfter, strconv.Itoa(retry))
		writePage(ctx, eudore.StatusTooManyRequests, DefaultPageRate, key)
		ctx.End()
	}
}
```

The following four headers describe the current state of the token bucket:

- `HeaderXRateLimit`: Indicates the bucket’s capacity (i.e., the maximum number of tokens it can hold).
- `HeaderXRateReset`: Indicates how long until the bucket is fully refilled—usually a timestamp or number of seconds.
- `HeaderXRateRemaining`: Shows the number of tokens remaining in the bucket.
- `HeaderRetryAfter`: If the bucket is empty, tells the client how many seconds to wait before retrying.

Example response headers:

```
X-Rate-Limit: 30
X-Rate-Remaining: 30
X-Rate-Reset: 1752042641
X-Request-Id: 2f8800cb-255f-41ee-a24f-2e1bdf607566
```

## NewRateSpeedFunc

`NewRateSpeedFunc` is a **traffic rate-limiting middleware** based on the [Token Bucket](#token-bucket) algorithm.
It shares the same token bucket implementation with [`NewRateRequestFunc`](#newraterequestfunc),
using identical bucket parameters, but is specifically designed to limit
the **read rate of the request body and the write rate of the response body**.

Although this feature is not commonly used in typical HTTP applications,
it is fully supported in this library due to the low implementation cost,
as the token bucket mechanism is already in place.

```go
func NewRateSpeedFunc(speed, total int64, options ...Option) Middleware {
	r := newRate(speed, total, options)
	return func(ctx eudore.Context) {
		key := r.GetKeyFunc(ctx)
		if key == "" {
			return
		}
		rate := r.GetVisitor(key)
		httpctx := ctx.Context()
		req := ctx.Request()
		if req.ContentLength != 0 {
			// Modifying io.Reader
			req.Body = &requqestReaderRate{
				ReadCloser: req.Body,
				Context:    httpctx,
				rateBucket: rate,
			}
		}
		// Modifying io.Writer
		ctx.SetResponse(&responseWriterRate{
			ResponseWriter: ctx.Response(),
			Context:        httpctx,
			rateBucket:     rate,
		})
	}
}
```

> [!WARNING]
> The `speed` value should not be lower than the underlying `io.Reader` buffer size (4KB), otherwise it may cause blocking.
> If [`NewTimeoutFunc`](#newtimeoutfunc) is also enabled, read/write operations may be interrupted due to timeout. 
  It's important to configure both parameters appropriately to avoid premature termination of requests, 
  or consider skipping the timeout middleware when necessary.

Core: Overriding `io.Reader` / `io.Writer` Interfaces for Rate Limiting

To control the rate of request and response bodies, `NewRateSpeedFunc` wraps
the original `io.ReadCloser` and `eudore.ResponseWriter`, overriding their read and write methods and injecting `WaitN()` logic.

Before each read/write operation, it calls `WaitN(ctx, n)` to attempt acquiring and waiting for `n` tokens (in bytes).
If the `context` is cancelled or times out, the operation will be aborted and an error will be returned.


```go
type requqestReaderRate struct {
	io.ReadCloser
	context.Context
	*rateBucket
}

type responseWriterRate struct {
	eudore.ResponseWriter
	context.Context
	*rateBucket
}

func (r *requqestReaderRate) Read(body []byte) (int, error) {
	length := len(body)
	if r.WaitN(r.Context, int64(length)) {
		n, err := r.ReadCloser.Read(body)
		if length != n {
			// If the buffer is not full, the remaining tokens are returned
			r.Put(int64(length - n))
		}
		return n, err
	}
	return 0, r.Err()
}

func (r *responseWriterRate) Write(data []byte) (int, error) {
	if r.WaitN(r.Context, int64(len(data))) {
		return r.ResponseWriter.Write(data)
	}
	return 0, r.Err()
}
```

## NewRecoveryFunc

`NewRecoveryFunc` creates a middleware that captures any `panic` that occurs during request processing,
logs the error and stack trace, and renders a `500 Internal Server Error` response.

```go
func NewRecoveryFunc() Middleware {
	type m interface {
		Unwrap() error
		Stack() []string
	}
	fields := []string{"stack", "error"}
	release := func(ctx eudore.Context) {
		r := recover()
		if r == nil {
			return
		}

		var err error
		stack := eudore.GetCallerStacks(3)
		switch v := r.(type) {
		case error:
			err = v
		case m:
			err = v.Unwrap()
			stack = append(v.Stack(), stack[1:]...)
		default:
			err = fmt.Errorf("%v", r)
		}
		if ctx.Response().Size() == 0 {
			ctx.WriteStatus(eudore.StatusInternalServerError)
			_ = ctx.Render(eudore.NewContextMessgae(ctx, err, stack))
		}
		ctx.WithFields(fields, []any{stack, err}).Error()
		ctx.End()
	}
	return func(ctx eudore.Context) {
		defer release(ctx)
		ctx.Next()
	}
}
```

> [!TIP]
> The `m` interface is used to retrieve an additional call stack to supplement context information during a `panic`. 
  This design is intended to pass the call stack from `NewTimeoutFunc`.
> A closure function named `release` is used instead of dynamically creating closures inside a `defer func() {}` block, 
  thereby reducing runtime overhead.

When the `NewRecoveryFunc` middleware catches a `panic`, it generates the following response and log output:

```json
{
	"time": "none",
	"host": "example.com",
	"method": "GET",
	"path": "/p",
	"route": "/p",
	"status": 500,
	"xRequestId": "1736455126166754075-99352e",
	"error": "panic error",
	"message": [
		"runtime/panic.go:914 runtime.gopanic",
		"github.com/eudore/eudore.wiki/app.go:48 main.main.func1",
		"github.com/eudore/eudore/context.go:378 eudore.(*contextBase).Next",
		"github.com/eudore/eudore/app.go:216 eudore.(*App).serveContext",
		"github.com/eudore/eudore/context.go:378 eudore.(*contextBase).Next",
		"github.com/eudore/eudore/middleware/all.go:448 middleware.NewRecoveryFunc.func2",
		"github.com/eudore/eudore/context.go:378 eudore.(*contextBase).Next",
		"github.com/eudore/eudore/middleware/logger.go:32 middleware.NewLoggerFunc.func1",
		"github.com/eudore/eudore/context.go:378 eudore.(*contextBase).Next",
		"github.com/eudore/eudore/app.go:209 eudore.(*App).ServeHTTP",
		"net/http/server.go:2943 http.serverHandler.ServeHTTP",
		"net/http/server.go:2014 http.(*conn).serve"
	]
}
{
	"time": "none",
	"level": "ERROR",
	"x_request_id": "1736455126166754075-99352e",
	"stack": [
		"runtime/panic.go:914 runtime.gopanic",
		"github.com/eudore/eudore.wiki/app.go:48 main.main.func1",
		"github.com/eudore/eudore/context.go:378 eudore.(*contextBase).Next",
		"github.com/eudore/eudore/app.go:216 eudore.(*App).serveContext",
		"github.com/eudore/eudore/context.go:378 eudore.(*contextBase).Next",
		"github.com/eudore/eudore/middleware/all.go:448 middleware.NewRecoveryFunc.func2",
		"github.com/eudore/eudore/context.go:378 eudore.(*contextBase).Next",
		"github.com/eudore/eudore/middleware/logger.go:32 middleware.NewLoggerFunc.func1",
		"github.com/eudore/eudore/context.go:378 eudore.(*contextBase).Next",
		"github.com/eudore/eudore/app.go:209 eudore.(*App).ServeHTTP",
		"net/http/server.go:2943 http.serverHandler.ServeHTTP",
		"net/http/server.go:2014 http.(*conn).serve"
	],
	"error": "panic error"
}
```

## NewRefererCheckFunc

`NewRefererCheckFunc` is a middleware that validates the `Referer` request header, commonly used to
prevent cross-site requests or unauthorized hotlinking. It uses a [Radix Tree](#radix-tree) to match `Referer` values.

In this Radix Tree usage, `*` acts as a wildcard separator:

- An internal `*` matches up to the next `.`, `/`, or `:`.
- A trailing `*` matches any succeeding path. 
  It also differentiates the scheme, domain, port, and path.

> [!TIP]
> For example, in the case of static resource access, 
  `NewRefererCheckFunc` can be used to enforce that the `Referer` must be from the same origin, 
  preventing hotlinking from external domains.

Referer matching rules use `key => allowed` pairs, ordered by descending priority:

| Key             | Meaning                                                                |
| --------------- | ---------------------------------------------------------------------- |
| `"origin"`      | Matches a Referer with the same origin as the current request’s `Host` |
| `"example.com"` | Exact match                                                            |
| `"example.*"`   | Wildcard match                                                         |
| `"*"`           | Any Referer value                                                      |
| `""`            | Empty Referer header (not sent by the client)                     |

`value` is a boolean: `true` means allow; `false` means deny.

```go
func NewRefererCheckFunc(data map[string]bool) Middleware {
	originvalue, origin := data["origin"]
	delete(data, "origin")

	node := new(radixNode[byte])
	for k, v := range data {
		var state []byte
		if v {
			state = stateTrue
		} else {
			state = stateFalse
		}

		if strings.HasPrefix(k, schemeHTTP) || strings.HasPrefix(k, schemeHTTPS) || k == "" || k == "*" {
			node.insert(k, state)
		} else {
			// When no scheme is specified
			node.insert(schemeHTTP+k, state)
			node.insert(schemeHTTPS+k, state)
		}
	}

	return func(ctx eudore.Context) {
		referer := ctx.GetHeader(eudore.HeaderReferer)
		if origin && refererCheckOrigin(ctx, referer) { // same origin check
			if originvalue {
				return
			}
		} else if len(node.lookNode(referer)) == 1 { // Radix match
			return
		}
		writePage(ctx, eudore.StatusForbidden, DefaultPageReferer, referer)
		ctx.End()
	}
}
```

Browsers don’t always send a `Referer`. For example, they often omit it on non-HTTPS requests. To ensure it’s included, use one of:
- Configure the page’s `<meta>` tag: `<meta name="referrer" content="always">`
- Set the response header in the HTML page: `Referrer-Policy: no-referrer-when-downgrade`

example:

```go
middleware.NewRefererCheckFunc(map[string]bool{
	"":               true,  // Allow requests without a Referer
	"origin":         true,  // Allow same-origin requests
	"*":              false, // Deny all Referers not explicitly listed
	"example.com":    true,  // Allow example.com
	"cdn.example.com": true, // Allow CDN domain
	"malicious.com":  false, // Explicitly deny a specific domain
}),
```

## NewRequestIDFunc

`NewRequestIDFunc` creates middleware that injects a unique request identifier (`X-Request-ID`) into both
the response headers and request-context-specific logs.

Once enabled:

- Each HTTP response will include a unique `X-Request-ID`.
- All logs within that request’s context will contain the same ID, making it easy to trace request handling end-to-end.

```go
func NewRequestIDFunc(fn func(eudore.Context) string) Middleware {
	if fn == nil {
		fn = func(eudore.Context) string {
			randkey := make([]byte, 3)
			_, _ = io.ReadFull(rand.Reader, randkey)
			return fmt.Sprintf("%d-%x", time.Now().UnixNano(), randkey)
		}
	}
	key := strings.ToLower(eudore.HeaderXRequestID)
	key = strings.ReplaceAll(key, "-", string([]byte{DefaultLoggerJoinChar}))
	return func(ctx eudore.Context) {
		// Get the X-Request-ID in the request header
		requestID := ctx.GetHeader(eudore.HeaderXRequestID)
		if requestID == "" {
			// If the request header is not set, generate a new Request ID
			requestID = fn(ctx)
		}
		ctx.SetHeader(eudore.HeaderXRequestID, requestID)

		// Add Request ID to logs
		log := ctx.Value(eudore.ContextKeyLogger).(eudore.Logger)
		log = log.WithField(key, requestID).WithField("logger", true)
		ctx.SetValue(eudore.ContextKeyLogger, log)
	}
}
```

**Customize ID generation**, example, using UUIDs:

```go
import "github.com/google/uuid"

app.AddMiddleware(middleware.NewRequestIDFunc(func(eudore.Context) string {
	return uuid.New().String()
}))
```

> [!TIP]
> When distributed tracing tools like `OpenTelemetry` or `Jaeger` are enabled, the `NewRequestIDFunc` middleware may no longer be necessary.
> In this case, `HeaderXTraceID` already provides a unique identifier for tracing the request chain, making `HeaderXRequestID` redundant. 
  It is recommended to standardize on using `TraceID` for traceability.
> By default, the implementation attempts to obtain [HeaderXRequestID] from the current request—for example, 
  Nginx can pass the `$request_id` variable. However, if [HeaderXRequestID] is not passed, 
  it is important to use the `NewHeaderDeleteFunc` middleware to sanitize external headers and prevent ID spoofing.

## NewRewriteFunc

`NewRewriteFunc` returns middleware that rewrites the request URL path according to configured rules. It enables internal redirection,
API versioning, or URL remapping before router matching, leveraging a [Radix Tree](#radix-tree).

Rules:

- In the pattern, `*` acts as a wildcard and captures a path segment:
  - A single `*` matches one segment.
  - A trailing `*` matches the remainder of the path.
- Rewrite targets can include placeholders `$0` ~ `$9` based on captured segments.
- Up to 10 captured segments are supported.

For example:

```
"/public/*"     → "/static/$0"
"/api/v1/*"     → "/api/v3/$0"
"/user/*/icon"  → "/users/icon/$0"
```

The implementation builds a Radix Tree using all **matching patterns** as keys,
where each node's value is the corresponding **concatenation template**.
When a request path matches a given pattern, the template associated with that node is retrieved,
and a new path is constructed based on the matched parameters.

```go
func NewRewriteFunc(data map[string]string) Middleware {
	// Using Radix
	node := new(radixNode[string])
	for k, v := range data {
		node.insert(k, splitRewritePattern(v, strings.Count(k, "*")))
	}
	return func(ctx eudore.Context) {
		params := []string{}
		pattern := node.lookNodeParams(ctx.Path(), &params)
		if pattern != nil {
			// Building a new path
			buf := bytes.NewBuffer(nil)
			for _, p := range pattern {
				// p[0] is the index stored in byte, index(0)=byte(0)
				if len(p) == 1 && int(p[0]) < len(params) {
					buf.WriteString(params[p[0]])
				} else {
					buf.WriteString(p)
				}
			}
			path := buf.String()
			r := ctx.Request()
			r.URL.Path = path
			r.RequestURI = r.URL.String()
		}
	}
}
```

When debugging path rewriting logic,
you can copy the implementation of the `splitRewritePattern` function and run the following code:

```go
fmt.Println(splitRewritePattern("/$0-$0-$1-$", 1))
```

This function parses a rewrite pattern string (example, `/user/$0/info`) into a set of segments. The returned `[]string` contains two types of data:

- Index: If the string length is 1 and the character is a byte value between `0` and `9`, 
  it is treated as a **parameter reference placeholder**,corresponding to the value in `params[index]`.
- Constant: Any other strings, regardless of length or format, are treated as constant text to be concatenated directly.

Sample output:

```go
[]string{"/", byte(0), "-", byte(0), "-$1-", "$"}
```

Explanation:

- `"/"`: Constant
- `byte(0)`: Index `$0` (non-printable character)
- `"-"`: Constant
- `byte(0)`: Reuse of `$0`
- `"-\$1-"`: Could not be parsed as an index, treated as constant
- `"$"`: Leftover dollar sign at the end, treated as constant

These constants and references are then concatenated to form the rewritten path string.

It allows **modifying the request path before router matching**, ensuring that routing, authentication, logging,
and other downstream logic operate on the rewritten path.

This middleware can be added as a global middleware using:

```go
app.AddMiddleware("global", middleware.NewRewriteFunc(map[string]string{
	"/public/*":    "/static/$0",
	"/api/v1/*":    "/api/v3/$0",
	"/api/v2/*":    "/api/v3/$0",
	"/user/*":      "/users/$0",
	"/user/*/icon": "/users/icon/$0",
	"/split1/*":    "$0",
	"/split2/*":    "/$0-$0-$1-$",
	"/u1":          "",
	"/u2":          "",
}))
```

## NewRouterFunc

`NewRouterFunc` wraps any `eudore.RouterCore` implementation and turns it into middleware that matches requests and executes the corresponding handlers.

On each request:

1. Retrieve the request's method and path, then call `router.Match(...)` to get handlers.
2. Based on the number of handlers:
   - `0 handlers`: do nothing.
   - `1 handler`: invoke directly.
   - `>1`: treat them as a middleware chain—call `ctx.Next()` to iterate through them, with support for `ctx.End()` to abort early.
3. If the ParamRoute parameter was previously set in the context, it will be reset after processing to keep the context clean.
4. When there is more than one handler, 
  the current handler state will be recorded before invocation and restored afterward to prevent the handler chain from being polluted or lost.

```go
func NewRouterFunc(router eudore.RouterCore) Middleware {
	release := func(ctx eudore.Context, index int, handlers []Middleware) {
		i, _ := ctx.GetHandlers()
		if i > eudore.DefaultContextMaxHandler {
			index = i
		}
		ctx.SetHandlers(index, handlers)
	}
	return func(ctx eudore.Context) {
		route := ctx.GetParam(eudore.ParamRoute)
		// reset ParamRoute
		if route != "" {
			defer ctx.SetParam(eudore.ParamRoute, route)
		}

		h := router.Match(ctx.Method(), ctx.Path(), ctx.Params())
		switch len(h) {
		case 0:
		case 1:
			h[0](ctx)
		default:
			// reset handlers
			index, handlers := ctx.GetHandlers()
			defer release(ctx, index, handlers)
			ctx.SetHandlers(-1, h)
			ctx.Next()
		}
	}
}
```

This middleware is commonly used to integrate standalone routing logic into the main middleware chain,
supporting modular route design. For example:

```go
sub := eudore.NewRouter()
sub.AddHandler("GET", "/admin", handler)

// Mount as middleware
app.AddMiddleware(NewRouterFunc(sub))
```

This approach allows routing logic to be flexibly embedded under different path prefixes or context environments,
enabling more powerful route composition capabilities.

You can also use `NewRouterFunc` along with custom routing rules to implement path mapping behavior similar to `NewRewriteFunc`.
However, `NewRewriteFunc` is better suited for scenarios focused solely on path rewriting without binding handlers.

## NewRoutesFunc

`NewRoutesFunc` is used to create and register middleware routes based on a `map[string]any` route configuration structure,
and is then used as part of [`NewRouterFunc`](#newrouterfunc).

```go
func NewRoutefunc NewRoutesFunc(routes map[string]any) Middleware {
	router := eudore.NewRouterCoreMux()
	// disable default 404/405 handlers
	router.HandleFunc("404", "", []eudore.HandlerFunc{})
	router.HandleFunc("405", "", []eudore.HandlerFunc{})
	for k, v := range routes {
		h := eudore.DefaultHandlerExtender.CreateHandlers(k, v)
		// differentiate routing methods
		pos := strings.IndexByte(k, '/')
		if pos > 1 {
			router.HandleFunc(strings.TrimSpace(k[:pos]), k[pos:], h)
		} else {
			router.HandleFunc(eudore.MethodAny, k, h)
		}
	}
	return NewRouterFunc(router)
}
```

## NewServerTimingFunc

`NewServerTimingFunc` is a debugging middleware that adds `Server-Timing` information to the response headers,
recording the time elapsed on the server from the start of the request to the first response write.

```go
func NewServerTimingFunc() Middleware {
	return func(ctx eudore.Context) {
		ctx.SetResponse(&responseWriterTiming{ctx.Response(), time.Now(), true})
	}
}

func (w *responseWriterTiming) Write(p []byte) (int, error) {
	w.writeTiming()
	return w.ResponseWriter.Write(p)
}

func (w *responseWriterTiming) writeTiming() {
	if w.timing {
		w.timing = false
		dura := float64(time.Since(w.Now)) / float64(time.Millisecond)
		tims := w.Header()[eudore.HeaderServerTiming]
		tims = append(tims, "total;dur="+strconv.FormatFloat(dura, 'f', 2, 64))
		w.Header().Set(eudore.HeaderServerTiming, strings.Join(tims, ", "))
	}
}
```

When the middleware is active, the response header will include a field like:
`server-timing: total;dur=1.49`
In Chrome DevTools, you can view the recorded `server-timing` data (`total 1.49ms`) at the bottom of the **Timing** tab:

![Chrome Timing](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-971b9e03c372124a6aecb2c5c256d2d2.png)

> [!TIP]
> You can add custom `HeaderServerTiming` entries to the response to record the duration of specific operations.

## NewSkipNextFunc

`NewSkipNextFunc` is used to create middleware that skips the next handler when specific conditions are met.

It dynamically adjusts the index of `HandlerFuncs` using the `SetHandlers` method,
thereby skipping a specified number of `HandlerFunc` executions.

```go
func NewSkipNextFunc(key string, values map[string]struct{}) Middleware {
	exclude := strings.HasPrefix(key, "!")
	key = strings.TrimPrefix(key, "!")
	switch {
	case key == "path":
		return func(ctx eudore.Context) {
			_, ok := values[ctx.Path()]
			if ok != exclude {
				index, hs := ctx.GetHandlers()
				ctx.SetHandlers(index+1, hs)
			}
		}
	default:
		return nil
	}
}
```

The following demonstrates two ways to bypass `NewBodyLimitFunc` for specific paths.  
One approach wraps the original function in a closure with conditional logic;
the other uses `NewSkipNextFunc` to skip the middleware,
effectively disabling body size limits for the `/` path.

**Option A:** Use `Decoration wrap`:

```go
func NewBodyLimitFuncWithPath(size int, data map[string]struct{}) eudore.Middleware {
	fn := middleware.NewBodyLimitFunc(size)
	return func(ctx eudore.Context) {
		if _, ok := data[ctx.Path()]; !ok {
			fn(ctx)
		}
	}
}
app.AddMiddleware(NewBodyLimitFuncWithPath("path", map[string]struct{}{"/": {}}))
```

**Option B:** Use `NewSkipNextFunc`:

```go
app.AddMiddleware(
	middleware.NewSkipNextFunc("path", map[string]struct{}{"/": {}}),
	middleware.NewBodyLimitFunc(4<<20),
)
```

Both approaches produce the same effect, but `NewSkipNextFunc` uses the middleware mechanism to skip execution,
resulting in cleaner state management. Additionally,
this method allows skipping any number of subsequent handlers based on conditions.

> [!TIP]
> You can define custom matching conditions and dynamically adjust the handler chain using [Context.SetHandlers].
> In certain scenarios, this middleware can be used to skip operations like permission checks—for example, 
  bypassing IP whitelist checks for specific paths.

## NewTimeoutFunc

`NewTimeoutFunc` creates a middleware that sets a request processing time limit for the given handler.
If the handler exceeds the timeout, it returns a `503 eudore.StatusServiceUnavailable` status code.

While timeout middleware is effective in restricting request processing time,
the following issues arise in actual implementations:

1. **Incorrect status code after partial write**  
   If a child goroutine writes partial data to the response, but the main goroutine detects a timeout and writes a `503` status, 
   the client may receive mixed results—part of the content with a misleading status code.

2. **Concurrent read/write on `http.Header`**  
   Both the child and main goroutines may operate on the response `Header`, causing race conditions and risking data inconsistency or crashes.

3. **Inaccessible panic stack traces**  
   Panics and stack traces from child goroutines cannot be directly caught by the main goroutine’s `recover` middleware, 
   making debugging more difficult.

4. **Data races on shared `Context`**  
   Concurrent use of the same `Context` object in two goroutines may trigger data race issues and fail unit tests.

5. **`sync.Pool` reuse of `Context`**  
   If the main goroutine finishes and returns the `Context` to `sync.Pool` while the child goroutine is still accessing it, 
   this can lead to data corruption or crashes.

Most frameworks do not implement timeout middleware for request handling,
but Go’s standard library offers such a feature via [TimeoutHandler](https://pkg.go.dev/net/http#TimeoutHandler).
Here’s how the standard `TimeoutHandler` deals with timeout-related issues:

1. Buffers the entire response in `[]byte` and only writes it to the client after the handler completes—though 
  this can consume a lot of memory for large responses.
2. Uses a temporary header map instead of directly modifying the original `ResponseWriter` headers. 
3. Catches panics in the child goroutine and uses a channel to pass error messages back to the main goroutine, 
  which then re-raises the panic stack traces are not preserved. 
  To avoid showing `net/http` stack traces, place your `recover` middleware inside the timeout wrapper.
4. Avoids data races by making deep copies of `ResponseWriter` and `Request`, instead of using the shared `Context`.
5. Does not rely on `sync.Pool`, thus avoiding lifecycle issues with pooled objects.

The `NewTimeoutFunc` implementation draws inspiration from the standard `TimeoutHandler` and includes the following features:

- Buffers the response body in a `[]byte`.
- Creates a separate temporary `Header` during timeout handling to avoid conflicts with the original header.
- Catches panics in the child goroutine and passes the stack trace and error through a `panicMessage`, 
  no matter where the `recover` middleware is located, it can run normally and catch exceptions.
- Implements `http.Pusher` in `responseWriterTimeout` to support HTTP/2 server push. It does **not support** `http.Hijacker` or `http.Flusher`, 
  limiting low-level connection handling and streaming.
- Uses `sync.Pool` to create and recycle isolated `Context` instances, avoiding race conditions via data copying.

These features allow `NewTimeoutFunc` to offer robust timeout control while addressing concurrency and resource management concerns.

The implementation of `NewTimeoutFunc` is as follows:

```go
func NewTimeoutFunc(pool *sync.Pool, timeout time.Duration) Middleware {
	release := func(c2 eudore.Context, done chan any) {
		r := recover()
		if r != nil {
			err, ok := r.(error)
			if !ok {
				err = fmt.Errorf("%v", r)
			}
			// pass the Call Stack to the NewRecoveryFunc middleware.
			done <- &panicMessage{eudore.GetCallerStacks(3), err}
			c2.End()
		}
		// clean up temporary files created by new Request using Form.
		if c2.Request().MultipartForm != nil {
			_ = c2.Request().MultipartForm.RemoveAll()
		}
		close(done)
		pool.Put(c2)
	}
	start := func(c2 eudore.Context, done chan any) {
		defer release(c2, done)
		c2.Next()
	}
	return func(c1 eudore.Context) {
		done := make(chan any)
		w := &responseWriterTimeout{c: 200, h: http.Header{}, p: c1.Response()}
		ctx, cancel := context.WithTimeout(c1.Context(), timeout)
		defer cancel()
		defer c1.End()

		// create a new eudore.Context and copy all data.
		c2 := pool.Get().(eudore.Context)
		c2.Reset(nil, c1.Request().WithContext(c1.Request().Context()))
		c2.SetContext(ctx)
		c2.SetResponse(w)
		c2.SetHandlers(c1.GetHandlers())
		p2 := c2.Params()
		*p2 = append((*p2)[0:0], *c1.Params()...)
		go start(c2, done)

		select {
		case msg, ok := <-done:
			// copy the modified parameters
			p1 := c1.Params()
			*p1 = append((*p1)[0:0], *c2.Params()...)
			// dealing with panic
			if ok {
				panic(msg)
			}

			// return response content
			to := c1.Response()
			headerCopy(to.Header(), w.h)
			to.WriteHeader(w.c)
			if w.w.Len() != 0 {
				_, _ = to.Write(w.w.Bytes())
			}
		case <-ctx.Done():
			// handling timeouts or context cancellation
			err := ctx.Err()
			writePage(c1, eudore.StatusServiceUnavailable, DefaultPageTimeout, timeout.String())
			w.Lock()
			defer w.Unlock()
			if errors.Is(err, context.DeadlineExceeded) {
				w.e = http.ErrHandlerTimeout
			} else {
				w.e = err
			}
		}
	}
}
```

## NewTimeoutSkipFunc

`NewTimeoutSkipFunc` creates a middleware that **conditionally skips timeout enforcement**,
serving as an enhanced version of [`NewTimeoutFunc`](#newtimeoutfunc).

By default, it skips the following types of requests:

- **WebSocket** (`Connection: upgrade`)
- **Server-Sent Events (SSE)** (`Accept: text/event-stream`)

These are **long-lived connections**, and forcibly applying a timeout may cause the connection to terminate prematurely,
disrupting communication stability. Therefore, timeout restrictions are skipped by default for such requests.

```go
func NewTimeoutSkipFunc(pool *sync.Pool, timeout time.Duration, fn func(eudore.Context) bool) Middleware {
	if fn == nil {
		fn = func(ctx eudore.Context) bool {
			// skip websocket and sse
			return ctx.GetHeader(eudore.HeaderConnection) ==
				eudore.HeaderValueUpgrade ||
				ctx.GetHeader(eudore.HeaderAccept) ==
					eudore.MimeTextEventStream
		}
	}
	fntimeout := NewTimeoutFunc(pool, timeout)
	return func(ctx eudore.Context) {
		if !fn(ctx) {
			fntimeout(ctx)
		}
	}
}
```

Compared to `NewTimeoutFunc`, this version adds an extra parameter: `fn(ctx)`,
a user-defined function that returns `true` to skip timeout handling.
If set to `nil`, the default skip rules (WebSocket and SSE) are applied.

```go
middleware.NewTimeoutSkipFunc(pool, 30*time.Second, nil)
```

You can also define custom skip conditions, such as skipping timeout handling for specific endpoints only.

```go
middleware.NewTimeoutSkipFunc(pool, 10*time.Second, func(ctx eudore.Context) bool {
	return strings.HasPrefix(ctx.Path(), "/stream/")
})
```

You can also refer to [`NewSkipNextFunc`](#newskipnextfunc) to skip `NewTimeoutFunc` within the middleware chain.

```go
	app.AddMiddleware(
		NewSkipConFunc(),
		middleware.NewTimeoutFunc(pool, 30*time.Second),
	)

func NewSkipConFunc() eudore.HandlerFunc {
	return func(ctx eudore.Context) {
		if ctx.GetHeader(eudore.HeaderConnection) == eudore.HeaderValueUpgrade || ctx.GetHeader(eudore.HeaderAccept) == eudore.MimeTextEventStream {
			index, hs := ctx.GetHandlers()
			ctx.SetHandlers(index+1, hs)
		}
	}
}
```

# Structure and Algorithm

## Radix Tree

A Radix Tree is an efficient **prefix-matching data structure** that optimizes storage and lookup by merging common prefixes in paths,
making it especially suitable for fast matching across multiple routes.

This implementation is a variant that supports the `*` wildcard,
which matches a segment between two `//` or the end of a path—useful for partial or fuzzy path matching scenarios.
The implementation approach is aligned with [Router Radix][eudore-radix],
and specific techniques and logic are discussed in that article.

This Radix Tree structure is used in the following scenarios:

- [`NewCORSFunc`](#newcorsfunc): for matching multiple `HeaderOrigin` sources
- [`NewRefererCheckFunc`](#newreferercheckfunc): for validating the `HeaderReferer` in request headers
- [`NewRewriteFunc`](#newrewritefunc): for matching and rewriting request paths

> [!TIP]
> The **Trie Tree** and the **Radix Tree** are conceptually similar, both being prefix-based tree structures.
> The difference lies in how nodes are stored: Trie nodes hold one character per node, 
  whereas Radix nodes can store multiple consecutive characters (substrings).
> As a result, the **Radix Tree**, also known as a “compressed prefix tree,” 
  is more space-efficient and well-suited for handling route structures with many shared prefixes.

```go
type radixNode[T comparable] struct {
	path     string           // segment of the path (can be more than one char)
	data     []T              // stored data at this node
	child    []*radixNode[T]  // const child nodes
	wildcard *radixNode[T]    // wildcard child node (for `*` matches)
}
```

> [!IMPORTANT]
> `NewRewriteFunc` uses the `[]string` data type, so the `data` field in `radixNode` is defined generically as `[]T`.
> This allows it to store data of type `[]string` (such as rewrite rules) as well as other types like `[]byte(string)`, 
  maintaining flexibility and reusability of the structure.

The `insert` method is used to insert a given path into the Radix Tree and attach the corresponding data.
The `*` character is used as a node delimiter in paths:

- `"/user/*"`: the `*` matches **everything after** `/user/`, including multiple path segments.
- `"/user/*/icon"`: the `*` matches only **one segment** between `/user/` and the next `/`, and does not span across levels.

```go
func (node *radixNode[T]) insert(path string, data []T) {
	for i, route := range strings.Split(path, "*") {
		if i != 0 {
			node = node.insertNode(&radixNode[T]{path: "*"})
		}
		node = node.insertNode(&radixNode[T]{path: route})
	}
	node.data = data
}
func (node *radixNode[T]) insertNode(next *radixNode[T]) *radixNode[T] {
	if next.path == "" {
		return node
	}

	// wildcards
	if next.path == "*" {
		if node.wildcard == nil {
			node.wildcard = next
		}
		return node.wildcard
	}

	// constant
	for i := range node.child {
		prefix, find := getSubsetPrefix(next.path, node.child[i].path)
		if find {
			if prefix != node.child[i].path {
				node.child[i].path = node.child[i].path[len(prefix):]
				node.child[i] = &radixNode[T]{
					path:  prefix,
					child: []*radixNode[T]{node.child[i]},
				}
			}
			next.path = next.path[len(prefix):]
			return node.child[i].insertNode(next)
		}
	}
	node.child = append(node.child, next)
	for i := len(node.child) - 1; i > 0; i-- {
		if node.child[i].path[0] < node.child[i-1].path[0] {
			node.child[i], node.child[i-1] = node.child[i-1], node.child[i]
		}
	}
	return next
}
```

The `lookNode(path string) []T` method is used to retrieve the node data that matches a given path.
It supports both exact matches and wildcard (`*`) matches.
This is used in middleware to match fields like `Origin` and `Referer`.

```go
func (node *radixNode[T]) lookNode(path string) []T {
	if path == "" && node.data != nil {
		return node.data
	}

	// constant
	if path != "" {
		char := path[0]
		for _, child := range node.child {
			if child.path[0] < char {
				continue
			}

			if child.path[0] == char && strings.HasPrefix(path, child.path) {
				data := child.lookNode(path[len(child.path):])
				if data != nil {
					return data
				}
			}
			break
		}
	}

	if node.wildcard != nil {
		// parameters
		if node.wildcard.child != nil {
			// diff split char
			pos := indexBytes(path)
			data := node.wildcard.lookNode(path[pos:])
			if data != nil {
				return data
			}
		}
		// End of wildcard
		if node.wildcard.data != nil {
			return node.wildcard.data
		}
	}
	return nil
}

```
 
Unlike paths, `Origin` and `Referer` are full URL formats,
and their structure isn't necessarily separated by `'/'`.
To accommodate these fields, the `indexBytes()` function supports the following three delimiters,
making it easier to customize domain and port matching:

```go
[]byte{'.', '/', ':'}
```

example data:

```
Origin: <scheme>://<hostname>:<port>
Referer: <url>
Origin: https://developer.mozilla.org
Origin: https://developer.mozilla.org:80
Referer: https://developer.mozilla.org/en-US/docs/Web/JavaScript
Referer: https://example.com/page?q=123
Referer: https://example.com/
```

example match:

```
Origin: *.mozilla.org
Origin: developer.mozilla.org:*
Referer: https://*.mozilla.org/en-US/docs/Web/JavaScript
Referer: https://*.mozilla.org:*/en-US/docs/Web/JavaScript
Referer: https://example.com/*
```

## Binary Tree

A binary tree is a fundamental and efficient data structure.
Its bitwise expansion naturally aligns with IP subnet partitioning,
making it highly suitable for storing and matching multiple IP ranges.

This binary tree structure is used in the following scenarios:

- [`NewBlackListFunc`](#newblacklistfunc): match IPs against a blacklist
- [`NewHeaderDeleteFunc`](#newheaderdeletefunc): check if an IP is from a private network
- [`NewSkipNextFunc`](#newskipnextfunc): conditionally skip further processing based on IP

Compared to `map[string]bool`, which can only match individual IP addresses,
the binary tree supports entire subnet matching.
Compared to the standard library’s [`net.IPNet.Contains`](https://pkg.go.dev/net#IPNet.Contains),
the binary tree offers faster matching across multiple subnets—particularly beneficial at scale.

Below is a simplified visualization of IPv4 subnet expansion,
illustrating how a binary tree is built from bitwise segments:

```
00000000(0).0.0.0/0
	├─ 00000000(0).0.0.0/1
	│   ├─ 00000000(0).0.0.0/2
	│   └─ 01000000(64).0.0.0/2
	└─ 10000000(128).0.0.0/1
			├─ 10000000(128).0.0.0/2
			└─ 11000000(192).0.0.0/2
```

The equivalent abstract bitmap representation is as follows:

```
	0
	├─ 00
	│   ├─ 000
	│   └─ 001
	└─ 01
			├─ 010
			└─ 011
```

Each level of the tree represents a single bit: the left child represents `0`,
and the right child represents `1`. By connecting multiple levels,
you reconstruct the binary prefix of an IP subnet, which corresponds to the address represented by the path.
The depth of a node corresponds to the subnet mask.
A node marked as `true` indicates that a valid CIDR block exists at that level.

Tree structure definition and insertion example:

Example: After inserting `192.0.0.0/8`, the resulting path is `11000000`, with a node depth of 8.
You can use the [NewLookFunc](#newlookfunc) tool to visualize this tree structure.

```go
type subnetListV4 struct {
	Data      bool
	Childrens [2]*subnetListV4
}

// The Insert method adds a CIDR to the blacklist node.
func (node *subnetListV4) Insert(ip, mask int) {
	for start, end := 31, 32-mask; start >= end; start-- {
		bit := ip >> start & 0x01
		if node.Childrens[bit] == nil {
			node.Childrens[bit] = new(subnetListV4)
		}
		node = node.Childrens[bit]
	}
	node.Data = true
}

 
	v := &subnetListV4{}
	v.Insert(192<<24, 8)
	admin.GetFunc("/look/*", middleware.NewLookFunc(v))
```

```block
main.subnetListV4{
	Childrens: [2]*main.subnetListV4[
		1: main.subnetListV4{
			Childrens: [2]*main.subnetListV4[
				1: main.subnetListV4{
					Childrens: [2]*main.subnetListV4[
						0: main.subnetListV4{
							Childrens: [2]*main.subnetListV4[
								0: main.subnetListV4{
									Childrens: [2]*main.subnetListV4[
										0: main.subnetListV4{
											Childrens: [2]*main.subnetListV4[
												0: main.subnetListV4{
													Childrens: [2]*main.subnetListV4[
														0: main.subnetListV4{
															Childrens: [2]*main.subnetListV4[
																0: main.subnetListV4{
																	Data: bool(true), <---------- here 1100000 192/8
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	},
}
```

> [!TIP]
> Empty values shown in `Look` were manually removed by me, so the output may differ slightly from actual runtime results.
> By default, the display depth is limited—use the URI parameter `/eudore/debug/look/?d=30` to increase the depth for better visualization.

Then, add a few more values:

```go
	v.Insert(192<<24, 8)
	v.Insert(128<<24, 8) // Any value written
	v.Insert(147<<24, 8)
	v.Insert(147<<24, 4)
```

The final structure is a multi-path branch that supports matching multiple network segments.

```block
main.subnetListV4{
	Childrens: [2]*main.subnetListV4[
		1: main.subnetListV4{
			Childrens: [2]*main.subnetListV4[
				0: main.subnetListV4{
					Childrens: [2]*main.subnetListV4[
						0: main.subnetListV4{
							Childrens: [2]*main.subnetListV4[
								0: main.subnetListV4{
									Childrens: [2]*main.subnetListV4[
										0: main.subnetListV4{
											Childrens: [2]*main.subnetListV4[
												0: main.subnetListV4{
													Childrens: [2]*main.subnetListV4[
														0: main.subnetListV4{
															Childrens: [2]*main.subnetListV4[
																0: main.subnetListV4{
																	Data: bool(true), <---------- here 10000000 128/8
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
								1: main.subnetListV4{
									Data: bool(true), <---------- here 1001 144/4
									Childrens: [2]*main.subnetListV4[
										0: main.subnetListV4{
											Childrens: [2]*main.subnetListV4[
												0: main.subnetListV4{
													Childrens: [2]*main.subnetListV4[
														1: main.subnetListV4{
															Childrens: [2]*main.subnetListV4[
																1: main.subnetListV4{
																	Data: bool(true), <---------- here 10010011 147/8
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
				1: main.subnetListV4{
					Childrens: [2]*main.subnetListV4[
						0: main.subnetListV4{
							Childrens: [2]*main.subnetListV4[
								0: main.subnetListV4{
									Childrens: [2]*main.subnetListV4[
										0: main.subnetListV4{
											Childrens: [2]*main.subnetListV4[
												0: main.subnetListV4{
													Childrens: [2]*main.subnetListV4[
														0: main.subnetListV4{
															Childrens: [2]*main.subnetListV4[
																0: main.subnetListV4{
																	Data: bool(true), <---------- 这里 1100000 192/8
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	},
}
```

In essence, an IP address is a 32-bit (IPv4) or 128-bit (IPv6) binary value.
The string representation (e.g., `"192.168.0.1"`) is primarily for human readability.
In code, an IPv4 address could be represented as `[32]bool` to reflect each bit individually,
but this approach is less efficient than using a `uint32`.
The latter enables faster processing through bitwise operations and shifts,
making it more suitable for checks, extraction, and path construction.

```go
func ip2int4mask(ip string) (uint32, int) {
	bit := 32
	// split ip mask
	if pos := strings.LastIndexByte(ip, '/'); pos != -1 {
		v, err := strconv.Atoi(ip[pos+1:])
		if err == nil && -1 < v && v < bit {
			bit = v
		}
		ip = ip[:pos]
	}
	return ip2int4(ip), bit
}

func ip2int4(ip string) uint32 {
	var fields [4]uint32
	var val, pos int
	// parse 4 part
	for i := 0; i < len(ip); i++ {
		if ip[i] >= '0' && ip[i] <= '9' {
			val = val*10 + int(ip[i]) - '0'
		} else if ip[i] == '.' {
			fields[pos] = uint32(val)
			pos++
			val = 0
		}
	}
	fields[3] = uint32(val)

	// Merge 4 uint8 bits into uint32
	return fields[0]<<24 | fields[1]<<16 | fields[2]<<8 | fields[3]
}
```

> [!TIP]
> The `ip2int4` function is the performance bottleneck of this feature.

During the `Insert` operation, the program processes the IP address bit by bit starting from the most significant bit (bit 31):
Each bit determines whether to move left (`0`) or right (`1`) in the binary tree.
If the corresponding child node does not exist, a new node is created; if it does exist, it is reused.
Once the depth reaches the mask length, the node is marked as a valid subnet.

During the `Look` operation, the path is traversed bit by bit up to 32 times.
If a child node is missing at any step, the current IP is not part of any recorded subnet,
and the function returns no match immediately.
If a marked node is encountered along the way, it means the IP matches a subnet,
and the function can return early.

```go
// subnetListV4 defines the blacklist storage tree node.
type subnetListV4 struct {
	Childrens [2]*subnetListV4
	Data      bool
	Count     uint64
}

// The Insert method adds a CIDR to the blacklist node.
func (node *subnetListV4) Insert(addr string) {
	if strings.Contains(addr, ".") {
		ip, mask := ip2int4mask(addr)
		for start, end := 31, 32-mask; start >= end; start-- {
			bit := ip >> start & 0x01
			if node.Childrens[bit] == nil {
				node.Childrens[bit] = new(subnetListV4)
			}
			node = node.Childrens[bit]
		}
		node.Data = true
	}
}

func (node *subnetListV4) Look4(ip uint32) bool {
	for mask := 31; mask >= 0; mask-- {
		if node.Data {
			atomic.AddUint64(&node.Count, 1)
			return true
		}
		bit := ip >> mask & 0x01
		if node.Childrens[bit] == nil {
			return false
		}
		node = node.Childrens[bit]
	}
	atomic.AddUint64(&node.Count, 1)
	return true
}
```

> [!IMPORTANT]
> The tree uses a `for` loop instead of recursion to avoid the performance overhead of function call stacks.

The implementation logic for IPv6 is identical to IPv4,
with the only difference being that the mask length is expanded from `32` to `128`.
The structure, traversal, and lookup logic remain unchanged.

Memory and CPU Consumption:

In this scenario, whether performing 32 or 128 bit-level operations during binary tree lookup,
the main performance cost lies in converting IP strings into `uint32` or `uint128`.
The binary tree algorithm itself offers limited room for optimization,
and variants like folded binary trees do not provide consistent performance improvements.

```
goos: linux
goarch: amd64
cpu: AMD EPYC 7763 64-Core Processor                
BenchmarkBlackCompare4          	    1240	    995446 ns/op	   48001 B/op	    3000 allocs/op
BenchmarkBlackNetsString4       	    3396	    353109 ns/op	   16000 B/op	    1000 allocs/op
BenchmarkBlackNodeString4       	   48178	     24728 ns/op	       0 B/op	       0 allocs/op
BenchmarkBlackNodeInteger4      	  141099	      8361 ns/op	       0 B/op	       0 allocs/op
BenchmarkBlackCompare6          	    2607	    460845 ns/op	   16000 B/op	    1000 allocs/op
BenchmarkBlackNetsString6       	    2734	    443211 ns/op	   16000 B/op	    1000 allocs/op
BenchmarkBlackNodeString6       	    6202	    192034 ns/op	       0 B/op	       0 allocs/op
BenchmarkBlackNodeInteger6      	   50258	     23615 ns/op	       0 B/op	       0 allocs/op
```

> [!IMPORTANT]
> When running via GitHub Actions, the `Compare` test only checks for matching accuracy. 
  `NetsString` uses a `map` to match IPs and the `net` library to match CIDRs. 
  `NodeString` tests using IP strings, while `NodeInteger` tests use `uint32` or `uint128` formatted IPs.

Storing a single IP like `192.168.1.0` requires 32 `subnetListV4` nodes and performs 32 lookups from the root downward.
If any lookup step goes beyond the binary tree’s range, it indicates the IP is not recorded.
Only when the 32nd lookup results in `Node.Data = true` is the IP considered matched.

For a subnet like `192.168.1.0/24`, the search can stop after the 24th lookup when `Node.Data = true`,
indicating that the CIDR `192.168.1.0/24` matches `192.168.1.0`.

In terms of memory:

- Each individual IP may require up to 32 × 32 = 1024 bytes.
- For IPv6, it can be up to 128 × 32 = 4096 bytes (4 KB).
- If node structures are reused, the minimum memory required is 32 bytes.
- The more data stored, the higher the chance of reusing nodes, resulting in fewer newly created nodes per insertion.

In an 8-ary binary tree (including the root), a reference mathematical expression for the probability
of creating a new node at level `m` for the `k`th distinct data (where `k` ranges from 1–8) is:

![Node Num](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-65fa987f6980722595edeb330d6b6359.png)

Below is a line chart showing the number of nodes created when inserting `m` entries into an 8-level binary tree.
The relationship is similar for 32-level and 128-level trees.
The X-axis represents the insertion of the `m`-th distinct entry,
and the Y-axis represents the number of nodes created and the total number of nodes, respectively.

![Node Create](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-d99114a836d2a59b3de4aa4dc318d9e5.png "创建Node数量")

![Node Count](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-483973bab863918aa77a2b4ac6d87f1d.png "Node总数")

<!-- =IF(ROW()-1 > 256-2^(8-COLUMN()), 0, COMBIN(256-2^(8-COLUMN()), ROW()-1)/COMBIN(255, ROW()-1)) -->

## Token Bucket

`rateBucket` is a **token bucket rate limiter** based on timestamps, designed to control request rates and support burst traffic regulation.
This limiter can be flexibly applied to various throttling scenarios:

- [`NewRateRequestFunc`](#newraterequestfunc): rate-limiting based on request frequency
- [`NewRateSpeedFunc`](#newratespeedfunc): rate-limiting based on data processing speed (e.g., request body size)

Compared to the standard implementation provided by `golang.org/x/time/rate`, this custom version removes some unnecessary complexity.
It is more lightweight and suitable for use cases like API protection, middleware throttling, or write limiting.

Type definition:

```go
type rateBucket struct {
	sync.Mutex
	speed int64 // Minimum time interval between requests (in nanoseconds)
	max   int64 // Maximum allowable delay time (in nanoseconds), effectively the bucket capacity
	last  int64 // Timestamp of the last allowed request (in nanoseconds)
}
```

- `sync.Mutex`: ensures thread safety during concurrent access
- `speed`: time required to generate one token (e.g., `speed = 1000` allows one request per 1ms)
- `max`: max allowable delay time, which controls the **burst limit**; max burst count = `max / speed`
- `last`: the timestamp of the last allowed request, used to calculate current available tokens as: `(now - last) / speed`

> [!TIP]
> Go time units: Second (s), Millisecond (ms), Microsecond (µs), Nanosecond (ns). 
  They follow **base-1000 conversions**: `1s = 1000ms = 1,000,000µs = 1,000,000,000ns`.

Relative time axis:

```
speed=200ms max=1000ms
Time ──────────────────────────────────────────────▶

  |        |        |        |        |        |        
  0ms    200ms    400ms    600ms    800ms   1000ms
  ^                                            ^
last (First)                                  now
Available tokens: (1000ms - 0ms) / 200ms = 5

           ^                                   ^
         last (Second time)                   now
Available tokens: (1000ms - 200ms) / 200ms = 4
```

The `GetVisitor` method retrieves or creates a new `rateBucket`.
When created, `last` is initialized as `now - max`, effectively making the token bucket full.
If an existing `rateBucket` is retrieved and its `last` is earlier than `now - max`,
it means the token count exceeds the allowed maximum, and it needs to be reset during subsequent usage.

```go
func (r *rate) GetVisitor(key string) *rateBucket {
	r.mu.RLock()
	v, exists := r.visitors[key]
	r.mu.RUnlock()
	if !exists {
		limiter := &rateBucket{
			speed: r.speed,
			max:   r.total,
			last:  time.Now().UnixNano() - r.total,
		}
		r.mu.Lock()
		r.visitors[key] = limiter
		r.mu.Unlock()
		return limiter
	}
	return v
}
```

The `Allow` method performs rate limiting by determining whether a token can be acquired at
the current state and returns the status of the token bucket.

1. Lock the state and get the current time `now` (in nanoseconds).
2. Calculate the next allowable timestamp: `next = last + speed`.
3. If `now` has passed `next`, it means a token is available:
   - Update `last = next`
   - Check if the token count exceeds the limit and reset the capacity if necessary
   - Return allowed (`ok = true`)
4. Otherwise, the token creation interval hasn't passed, indicating the request is too fast — deny access (`ok = false`)

```go
func (r *rateBucket) Allow() (int64, int64, bool) {
	r.Lock()
	defer r.Unlock()
	now := time.Now().UnixNano()
	next := r.last + r.speed
	if next < now {
		r.last = next
		if r.last < now-r.max {
			r.last = now - r.max
		}
		return now, r.last, true
	}
	return now, next, false
}
```

The `WaitN()` method is used for rate limiting based on throughput—for example,
writing `N` bytes periodically. It attempts to "acquire" `n` consecutive tokens.
If tokens are temporarily unavailable, it blocks the current operation until tokens become available or the context is canceled.

1. Lock the state and get the current time `now` (in nanoseconds).
2. Calculate the time when `n` tokens will be available: `next = last + n * speed`.
3. If `now` has already passed `next`, tokens are available and it proceeds similarly to `Allow`.
4. If the `context` has a `Deadline`, and the deadline is earlier than `next`, 
  then the context will expire before tokens are ready—`Wait` will time out.
5. Perform the wait:
   - If the wait completes, the operation proceeds.
   - If the context expires first, the operation is aborted.

```go
func (r *rateBucket) WaitN(ctx context.Context, n int64) bool {
	r.Lock()
	now := time.Now().UnixNano()
	n = r.last + n*r.speed
	if n < now {
		r.last = n
		now -= r.max
		if r.last < now {
			r.last = now
		}
		r.Unlock()
		return true
	}

	dead, ok := ctx.Deadline()
	if ok && dead.UnixNano() < n {
		r.Unlock()
		return false
	}

	// prepay token and wait for it to become available
	ticker := time.NewTicker(time.Duration(n - now))
	defer ticker.Stop()
	r.last = n
	r.Unlock()
	select {
	case <-ticker.C:
		return true
	case <-ctx.Done():
		// cancelling the context does not return the token
		return false
	}
}
```

Suitable for rate-limiting scenarios, such as reading or writing data streams at a fixed speed:

```go
func (r *requqestReaderRate) Read(body []byte) (int, error) {
	length := len(body)
	// Reading consumes N tokens
	if r.WaitN(r.Context, int64(length)) {
		n, err := r.ReadCloser.Read(body)
		if length != n {
			r.Put(int64(length - n))
		}
		return n, err
	}
	return 0, r.Err()
}
```

[http-cors]: en-http-cors.md
[http-security]: en-http-security.md#跨站请求伪造-csrf
[eudore-radix]: en-eudore-radix.md