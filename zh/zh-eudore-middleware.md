# Eudore Middleware

中间件机制在Web请求处理中是非常重要的一部分，其主要用于对请求的前置和后置操作进行处理。

常见的中间件机制大致可以分为 **中间件装饰** 和 **链式责任** 两种模式，对应装饰器模式和责任链模式。

## 中间件装饰模式

中间件装饰模式通常基于 **函数闭包** 构造新的 `Handler` 实例。
通过包装当前处理对象得到新的处理对象，在包装的过程中决定是否调用后续处理，是否在后续处理前后添加自定义逻辑。

### 装饰器定义

可以按以下方式定义 `Middleware` 类型：

```go
type Middleware = func(Handler) Handler

func NewMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 前置逻辑
		if r.Method == "GET" {
			next.ServeHTTP(w, r) // 条件触发下一步
		}
		// 后置逻辑
	})
}
```

### 示例: 装饰器基础认证中间件 (BasicAuth)

以下是使用标准库装饰 `http.Handler` 的 BasicAuth 中间件的实现：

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

使用 `next http.Handler` 实现对后续处理器的调用；  
可以在 `next` 调用前后插入自定义逻辑，例如日志记录、限流等。

如果需要中断请求处理，可以选择不调用 `next.ServeHTTP`，例如401时。

### 示例: 装饰器日志中间件 (Access Log)

```go
func NewLoggerFunc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		next.ServeHTTP(w, r)
		log.Println(time.Since(now), r.Method, r.URL.Path)
	})
}
```

在调用 `next` 前记录请求时间，在调用 `next` 后记录处理耗时。

### 嵌套使用示例

多个中间件可以通过嵌套的方式组合使用：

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

## 链式责任模式

链式责任模式通过维护一个中间件数组和当前执行索引，实现请求处理的逐步推进。

### 链式责任实现

将中间件处理函数链存储于 `Context` 对象中：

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

每个中间件在执行时通过调用 `ctx.Next()` 进入下一个处理器，等效于在装饰器模式中调用 `next()`。你也可以在 `Next()` 调用前后添加逻辑，实现统一的流程控制。

```go
func(ctx Context) {
	// 前置逻辑
	if ctx.Method() == "GET" {
		ctx.Next() // 条件触发下一步
	}
	// 后置逻辑
}
```

### 自动调用与中断机制

通过将 `Next()` 方法中的 `if` 判断替换为 `for` 循环，可以实现**自动调用下一个中间件**的效果。
这样在没有“后置逻辑”的场景中，开发者无需显式调用 `ctx.Next()`，处理流程将自动传递至下一个 `HandlerFunc`。

此外需要使用 `End()` 方法，用于手动终止中间件链的 `for` 执行。

```go
func (ctx *contextBase) Next() {
	ctx.index++
	// 依次执行所有剩余中间件，直到被中断
	for ctx.index < len(ctx.handlers) {
		ctx.handlers[ctx.index](ctx)
		ctx.index++
	}
}

func (ctx *contextBase) End() {
	// 提前终止中间件链的执行
	ctx.index = len(ctx.handlers)
}
```

> [!TIP]
> 该实现方式不再要求每个中间件显式调用 `ctx.Next()`，中间件链会自动顺序执行。但**若希望中途终止执行**，则需在适当时机调用 `ctx.End()` 手动结束调用链。



```go
func(ctx Context) {
	if ctx.Method() != "GET" {
		ctx.End() // 中断后续执行
		return
	}
	// 可省略 ctx.Next()，会自动进入下一个处理器
}
```

### 示例: 链式责任基础认证中间件 (BasicAuth)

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
				// Next for自动调用下一个处理函数
				return
			}
		}
		ctx.SetHeader(eudore.HeaderWWWAuthenticate, "Basic")
		writePage(ctx, eudore.StatusUnauthorized, DefaultPageBasicAuth, "")
		// 结束处理
		ctx.End()
	}
}
```

## 实现总结

| **特性**				| **中间件装饰**													| **链式责任**														|
|---------------|---------------------------------------|---------------------------------------|
| **灵活性**			| 无论什么场景都可以使用，但是无法操作细节	| 依赖框架实现，但是使用灵活、控制方便			|
| **影响粒度**		| **全局闭包一次、局部反复闭包**						| 独立的静态Slice保存数据									|
| **性能影响**		| **全局闭包无影响，动态闭包会重复计算**		| 路由注册完成初始化，运行时消耗较少				|
| **调用栈增长**	| 每层中间件增加一次调用栈深度							| 执行 `Next()` 时增长一次								|
| **修改上下文**	| 直接重新实现接口												| **依赖 Context 实现方法**								|
| **数据载体**		| 不需要额外的状态管理										| **依赖 Context 保存 `[]HandlerFunc`**	|
| **状态管理**		| **几乎无法获取**												| 从上下文记录获取当前执行状态。						|

这两种机制都可以实现请求中间件，两者场景不同，**没有明显的差距和缺陷**。
- 活性
  - **中间件装饰是一种非常通用的方法，**装饰器可以对任意处理函数类型使用，对链式责任的处理函数也可以使用中间件装饰嵌套处理函数。
  - 链式责任这种方法的实现是依赖框架的内置设计，将 `Next` 调用方法放置的处理函数请求之中。
- 影响粒度
  - 中间件装饰机制如果放在全局包装路由器，那么不能实现只对单个路由或组路由生效；  
    如果中间件装饰在注册路由时，使用全部匹配的中间件对处理函数闭包，那么闭包次数为路由数量乘中间件数量，并且在不同路由之间使用的中间件数据可能不互通。  
    下面示例中NewMiddleware1每次路由都会重新创建，导致变量m只在一个路由内使用，
    就需要示例NewMiddleware2使用两次闭包创建的中间件，才能在不同路由中间件之间共享数据。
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
	app.AnyFunc("/api/1", NewMiddleware1(m2(HandlerFunc))
	app.AnyFunc("/api/1", NewMiddleware1(m2(HandlerFunc))
	```

  - 链式责任无论在什么粒度下，都是使用同一个 `HandlerFunc`，并对所有使用这个中间件的处理函数共享数据。
- 性能影响
  - 中间件装饰定义的中间件格式是 `type Middleware = func(Handler) Handler` 一种闭包格式。  
    如果使用一次全局闭包无性能影响，但是在组路由使用中间件多次闭包，子路由中间件装饰也可以在运行时闭包创建 `HandlerFunc` 可能更灵活，但是会额外消耗处理器时间，例如echo。
  - 链式责任直接将多个中间件和多个处理函数直接保存为[]HandlerFunc，再传递给请求上下文，在整个过程中没有闭包和append，**只有简单的数据传递操作。**
- 调用栈
  - 中间件装饰每次必增加一次。
  - 链式责任在每次有after逻辑时或错误使用时才增加一次。
- 修改上下文
  - 中间件装饰如果需要修改传递的请求上下文，直接wrap一层即可，例如下面使用的中间件装饰实现：
  ```go
func NewLoggerFunc(next eudore.HandlerFunc) http.HandlerFunc {
	return func(ctx eudore.Context) {
		next(myContext{ctx})
	}
}
	```

  - 链式责任使用 `ctx.Next()` 调用一个处理函数时，传递的 `Context` 一定是ctx本身，**需要重新实现 `Next` 方法才能修改传递的上下文。**
  ```go
func (ctx *contextBase) Next() {
	ctx.index++
	for ctx.index < len(ctx.handlers) {
		ctx.handlers[ctx.index](ctx) // 这里调用的Context一定是ctx本身
		ctx.index++
	}
}
	```

- 数据载体
  - 链式责任将使用的全部处理函数保存在Context，这样的实现严重**依赖Context的存在，但是这个缺点对于框架完全不存在。**
- 状态管理 例如获得处理函数的名称，虽然不影响使用但是可以稍微方便Debug。
  - 中间件装饰可能需要每个中间件执行时写入名称才能获取执行的处理函数，不仅不方便反而在不需要时浪费性能，或者干脆不实现。
  - **链式责任可以直接获取全部处理函数然后转换成名称。**


# Eudore Middleware Package

[github.com/eudore/eudore/middleware](https://github.com/eudore/eudore/tree/master/middleware) 包是 `eudore` 默认内置的中间件集合。
- 与 `eudore` 主包保持一致性，确保功能的无缝集成。
- 所有中间件均通过 100% 单元测试覆盖，保证稳定性和可靠性。
- 下列文档按字母顺序排序。

这些中间件不支持多副本: breaker cache dump rate  
这些中间件不支持 Websocket: compression cache timeout  
这些中间件不支持 SSE: cache timeout

## Options

部分中间件允许使用 `Options` 参数来修改部分创建选项，Godoc定义：

```go
type Option
	func NewOptionCSRFCookie(cookie http.Cookie) Option
	func NewOptionCacheCleanup(ctx context.Context, t time.Duration) Option
	func NewOptionCircuitBreakerConfig(maxSuccesses, maxFailures int, dura, wait time.Duration) Option
	func NewOptionKeyFunc(fn func(eudore.Context) string) Option
	func NewOptionRateCleanup(ctx context.Context, t time.Duration, less int) Option
	func NewOptionRouter(router eudore.Router) Option
```

Godoc 函数上也都记录了中间件有些可用Options，Options记录了可用于那些中间件。

- `NewOptionKeyFunc(fn func(eudore.Context) string) Option` 自定义获取 `Key` 值数据，例如：缓存Key、熔断组Key等。
- `NewOptionRouter(router eudore.Router) Option` 允许部分中间件注册管理路由规则。
- `NewOptionCacheCleanup(ctx context.Context, t time.Duration) Option` 自定义Cahce清理过期数据。
- `NewOptionRateCleanup(ctx context.Context, t time.Duration, less int) Option` 自定义Rate清理过期数据。
- `NewOptionCSRFCookie(cookie http.Cookie) Option` 自定义设置CSRF Cookie的配置。
- `NewOptionCircuitBreakerConfig(maxSuccesses, maxFailures int, dura, wait time.Duration) Option` 自定义熔断器的阈值和关机等待时间。

## NewAdminFunc

`NewAdminFunc` 用于创建一个管理页面的响应函数，提供简单的后台管理页面，同时可以集成其他中间件的数据管理功能。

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

已实现以下中间件的管理页面，需注册对应的 API 路由以启用功能：
- NewMetadataFunc
- NewDumpFunc
- NewBlackListFunc
- NewCircuitBreakerFunc
- NewLookFunc
- NewPProfFunc

**请确保为这些 API 路由配置必要的权限控制，以避免敏感信息泄露或被滥用。**

![Pprof page](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-af6c9e4f0c61746034bb93660cbf5c5e.png)  

## NewBasicAuthFunc

`NewBasicAuthFunc` 用于创建一个 `BasicAuth` 中间件，用于对请求进行简单的用户名和密码验证。

1. 将用户名和密码的 `map` 转换为 `Base64` 编码的 `map`，用于快速匹配。
2. 检查请求头中的 `Authorization` 是否包含 `Basic` 验证信息。
3. 验证成功时，将用户名存储到上下文参数 `eudore.ParamBasicAuth` 中，供后续逻辑使用。
4. 验证失败时，返回 `401 Unauthorized` 响应，并提示用户输入正确的认证信息。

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

## NewBearerAuthFunc

```go
type TokenPayload struct {
	Issuer         string `json:"iss,omitempty"` // Issuer（发行者）：指定 JWT 的发行者
	Subject        string `json:"sub,omitempty"` // Subject（主题）：JWT 的主题
	Audience       string `json:"aud,omitempty"` // Audience（受众）：JWT 的受众
	IssuedAt       int64  `json:"iat,omitempty"` // IssuedAt（签发时间）：JWT 的签发时间，时间戳
	NotBefore      int64  `json:"nbf,omitempty"` // NotBefore（生效时间）：JWT 可被使用的最早时间，时间戳
	ExpirationTime int64  `json:"exp,omitempty"` // ExpirationTime（过期时间）：JWT 的过期时间，时间戳
	JWTID          string `json:"jti,omitempty"` // JWTID（JWT ID）：JWT 的唯一标识符，用于防止重放攻击
}
```

## NewBlackListFunc

`NewBlackListFunc` 函数创建中间件，用于实现 IP 黑名单和白名单匹配，使用 [Binary Tree](#binary-tree) 算法实现IP段匹配。

data key为 `CIDR`，使用布尔值 true 表示白名单，false 表示黑名单。  
当请求的 `ctx.RealIP()` 值不在白名单且在黑名单时，返回状态码 [eudore.StatusForbidden] 和响应 `403 Forbidden: your IP is blacklisted 43.227.136.119.`。  
当IP值包含 `.` 时判断为ipv4，否则是ipv6，未校验ip格式是否有效，可前置一个中间件自定义实现IP校验。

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

其中 `subnetListV4` 和 `subnetListV6` 分别未32阶二叉树(不包含root)和128阶二叉树，实现subnetList接口；使用二叉树来表示CIDR网段。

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

example 仅允许IPv4内网地址访问：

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

`NewBodyLimitFunc` 用于创建一个限制请求Body大小的中间件，限制上传文件或数据的最大尺寸，防止恶意客户端通过发送超大请求体攻击服务器。

```go
func NewBodyLimitFunc(size int64) Middleware {
	return func(ctx eudore.Context) {
		r := ctx.Request()
		switch {
		case r.ContentLength == -1:
			// 未知 Content-Length 的情况  
			var w http.ResponseWriter = ctx.Response()
			if ctx.Request().ProtoMajor == 1 {
				// 处理 HTTP/1 的 ResponseWriter 包装
				for {
					unwraper, ok := w.(interface{ Unwrap() http.ResponseWriter })
					if !ok {
						break
					}
					w = unwraper.Unwrap()
				}
			}
			// 使用 MaxBytesReader 限制 Body 大小
			r.Body = http.MaxBytesReader(w, r.Body, size)
		case r.ContentLength > size:
			// 请求体超过限制的情况
			ctx.SetHeader(eudore.HeaderConnection, "close")
			writePage(ctx, eudore.StatusRequestEntityTooLarge,
				DefaultPageBodyLimit, strconv.FormatInt(size, 10),
			)
			ctx.End()
		}
	}
}
```

1. **处理未知 `Content-Length` 的请求**
	- 对于 `Content-Length` 未知的请求，使用 `http.MaxBytesReader` 包装请求体，从而限制其最大读取字节数。
	- 在 HTTP/1 中，通过递归调用 `Unwrap` 方法获取底层的 `ResponseWriter` 对象以兼容包装的响应。

2. **处理超过限制的请求**
	- 如果 `Content-Length` 明确超出设定的大小限制，直接关闭连接并返回 `413 Request Entity Too Large` 状态码。
	- 使用 `writePage` 方法返回错误页面，并在响应中包含限制的具体大小信息。

3. **`Content-Length` 不大于限制时不做处理**
	- 如果请求的 `Content-Length` 明确小于或等于设定的限制值，`NewBodyLimitFunc` 不会对请求体进行任何额外的处理，直接交由后续中间件或处理函数处理。

在默认的 `ctx.Fatal` 实现中，当捕获到 `http.MaxBytesError` 错误时，会返回 HTTP 状态码 `413 Request Entity Too Large`。

```go
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return StatusRequestEntityTooLarge
	}
```

## NewBodySizeFunc

`NewBodySizeFunc` 是一个中间件构造函数，用于在HTTP请求处理过程中计算并记录请求Body的实际大小。
它通过包装原始请求体来统计读取的字节数，并在请求处理完成后将实际大小赋值给请求的 `ContentLength` 字段。
这主要用于完善日志统计信息，例如记录准确的请求大小，而不会影响实际的请求处理逻辑。

```go
func NewBodySizeFunc() Middleware {
	return func(ctx eudore.Context) {
		r := ctx.Request()
		if r.ContentLength == -1 {
			// 使用 readerLength 包装请求体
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

注意事项：
1. 仅当原始请求的 `ContentLength` 为 -1（表示长度未知）时才会启用统计
2. 统计过程对客户端和后续处理逻辑完全透明
3. 最终统计的长度会反映到请求对象中，但不会影响实际的传输行为

## NewCORSFunc

`NewCORSFunc` 是一个用于处理跨域请求（CORS）的中间件，支持根据配置匹配允许的 `Origin`，并自动添加所需的响应头字段，[COSR流程参考][http-cors]。

参数 `patterns`：设置允许访问的 `Origin` 列表，支持通配符匹配，默认使用 `*`，表示允许任意跨域源，不区分scheme。使用 [Radix Tree](#radix-tree) 实现 `Origin` 匹配。  
参数 `headers`：设置跨域验证通过后，附加到响应中的 `CORS` 相关 Header，例如允许的方法、头字段、是否支持凭据等。

```go
func NewCORSFunc(patterns []string, headers map[string]string) Middleware {
	corsHeaders := make(http.Header, len(headers))
	corsHeaders[eudore.HeaderAccessControlAllowMethods] = []string{"*"}
	corsHeaders[eudore.HeaderAccessControlAllowHeaders] = []string{"*"}
	for k, v := range headers {
		// 格式化 Header Name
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
		host := trimScheme(origin) // 移除scheme
		// 忽略同源
		if host == "" || host == ctx.Host() {
			return
		}

		h := ctx.Response().Header()
		headerVary(h, eudore.HeaderOrigin)
		// Radix 匹配
		if node.lookNode(host) == nil {
			writePage(ctx, eudore.StatusForbidden, DefaultPageCORS, host)
			ctx.End()
			return
		}

		// CORS 必须响应 HeaderAccessControlAllowOrigin
		h.Add(eudore.HeaderAccessControlAllowOrigin, origin)
		if ctx.Method() == eudore.MethodOptions {
			// Option方法添加附加Header 并返回204
			headerCopy(h, corsHeaders)
			ctx.WriteHeader(eudore.StatusNoContent)
			ctx.End()
		}
	}
}
```

example:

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
> `NewCORSFunc` 应当注册为**全局中间件**，否则 `OPTIONS` 请求可能被路由器返回 `404 405`，从而无法执行 `CORS` 的预检响应。

## NewCSRFFunc

`NewCSRFFunc` 是一个实现 CSRF（跨站请求伪造）防护的中间件，基于**双重验证机制**：在 Cookie 和请求参数中同时验证 CSRF Token 是否一致，从而防止跨站请求攻击。

详细技术描述参考：[HTTP网络安全防范 CSRF][http-security]

CSRF 防护机制基于浏览器的同源策略：**浏览器在跨站请求中会自动携带 Cookie，但无法让跨域页面读取 Cookie 内容**。

利用这一特性，服务器将 CSRF Token 写入 Cookie，前端通过自定义方式（如 URL 参数、Header）将 Token 提交回服务端；
服务端对比 Cookie 中的 Token 与请求中提交的 Token，若不一致，则认为该请求是非法跨域发起，拒绝处理。

实现方法：在首次访问的客户端自动设置一个 `_csrf` Cookie，对于 `POST`、`PUT`、`DELETE` 等**非幂等请求方法**，要求请求中提供的 CSRF 参数必须与 Cookie 中的值一致。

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

		// 比较Cookie 与 CSRF Token
		have := c.GetKeyFunc(ctx)
		if have != key {
			writePage(ctx, eudore.StatusBadRequest, DefaultPageCSRF, have)
			ctx.End()
		}
	}
}
```

> [!TIP]
> 可以使用 `GetKeyFunc` 函数修改获得CSRF Token的方法。

## NewCacheFunc

`NewCacheFunc` 是一个用于缓存响应内容的中间件，具备**内存缓存**和**SingleFlight合并请求**的双重效果。

`SingleFlight` 提供了**重复函数调用抑制机制**，用于将并发的相同请求合并为一次处理。
多个请求到达时，如果它们是同一组，只有第一个请求会真正执行，其余请求将等待结果并用来返回。
标准实现可参考扩展库：[golang.org/x/sync/singleflight](https://pkg.go.dev/golang.org/x/sync/singleflight)

`Cache` + `SingleFlight` 机制组合时：

1. **首次请求**触发处理逻辑，并将结果缓存在内存中；
2. **多个请求同时到达**，`SingleFlight` 会合并它们，只执行一次处理；
3. 所有等待中的请求收到同一份响应数据；
4. **后续请求**命中缓存后，直接返回缓存响应，无需再进入处理逻辑。

这种机制既减少了重复计算，又提升了缓存命中时的响应效率，适合一些**高并发的只读接口场景**。

注意事项：

- 只能用于一些**幂等接口**，使用 `Cache` 中间件后，部分请求可能不会进入后续处理流程。
- 多个并发请求命中相同 key 时，仅执行一次实际的 `SingleFlight` 请求处理。
- 默认跳过非 `GET` 请求、WebSocket 和 SSE 流式请求，**不支持**需要长期持有 `ResponseWriter` 的场景（如 `WebSocket` 和 `SSE`）。
- 缓存结果保存在**本地内存**中，不建议用于大文件缓存或静态资源下载。
- Cache 使用独立的 `http.Header`，**后续中间件将无法访问此前设置的 Header 信息**。
- 不支持集群模式（缓存为单机级别，节点间不共享缓存数据）。

```go
func NewCacheFunc(dura time.Duration, options ...Option) Middleware {
	c := newCache(options)
	return func(ctx eudore.Context) {
		key := c.GetKeyFunc(ctx)
		if key == "" {
			return
		}
		// 获得唯一Key 包含响应格式 传输编码
		fullkey := fmt.Sprintf("%s:%s:%s", key,
			formatAccept(ctx.GetHeader(eudore.HeaderAccept)),
			ctx.GetHeader(eudore.HeaderAcceptEncoding),
		)

		// 获得缓存组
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

		// 设置ResponseWriter 记录响应内容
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
		// 保存响应数据
		c.storage.SaveData(fullkey, &cacheResponse{
			Expired: now.Add(dura),
			Status:  w.Status(),
			Header:  w.h,
			Body:    w.w.Bytes(),
		})
	}
}
```

Cache 与其他中间件的组合顺序
- `NewCircuitBreakerFunc`：Cache 放在之前，使熔断器只统计实际执行的一次请求。
- `NewCompressionFunc`：
	- Cache 放在之前时，不同的 `Accept-Encoding` 会导致生成多份缓存；
	- Cache 放在之后时，将缓存压缩后的响应内容，命中缓存直接返回压缩结果。
- `NewRateRequestFunc`：Cache 放在之前，令牌桶仅在首次请求时消耗，命中缓存则不计入限流。
- `NewRequestIDFunc`：Cache 放在之前，会导致响应中缓存的是**首次请求的 Request-ID**，后续命中缓存的请求无法设置自己的请求 ID，日志也不会记录当前请求的 ID。

## NewCircuitBreakerFunc

`NewCircuitBreakerFunc` 是一个用于保护下游服务的熔断器中间件。它基于自定义 key 对请求分组进行隔离管理，当某组请求连续失败次数超过阈值时自动触发熔断，短时间内拒绝这组API的所有请求。

状态机转换：

```text
           正常(Closed)
  (连续成功)↑    ↓(连续失败)
       半开(Half-Open)
  (等待时间)↑    ↓(连续失败)
           熔断(Open)
```

- Closed 正常处理所有请求；若连续失败达到阈值，则进入 Half-Open 状态。
- Half-Open 限制性放行部分请求用于试探。若连续成功达到阈值，回到 Closed；若连续失败，重新进入 Open。
- Open 拒绝所有请求，直接返回状态码 503。等待一定时间后自动进入 Half-Open 状态以尝试恢复。

> [!IMPORTANT]
> `Open` 表示“熔断器处于打开状态”，意味着请求将被拒绝处理；它并不表示 API 被“打开”或可用。

`breaker` 熔断管理器，维护所有熔断单元的状态与路由映射：

```go
type breaker struct {
	sync.RWMutex
	Index              int                                // 新熔断组的编号
	Routes             map[string]breakerEntry            // 熔断组对应的熔断单元
	Mapping            map[int]string                     // 熔断组 ID 到名称映射
	GetKeyFunc         func(ctx eudore.Context) string    // 获取熔断组的 key（默认按路由规则），返回相同Key就是一个熔断组
	GetBreakrEntryFunc func(index int, name string) breakerEntry // 构造熔断单元
}
```

而 `breakerEntry` 接口定义熔断策略，支持自定义实现：

```go
type breakerEntry interface {
	OnAccess() bool       // 请求前检查是否允许
	OnSucceed() bool      // 请求成功时触发恢复统计
	OnFailed() bool       // 请求失败时触发失败统计
	SetState(state int)   // 手动切换熔断状态
}
```

默认熔断器功能实现：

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

		// 获取或创建熔断组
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

		// 检查是否允许
		if entry.OnAccess() {
			// ignore panic
			ctx.Next()
			// 记录结果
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

简易状态管理页面：

显示各个熔断组的统计详细和允许手动跳转熔断状态。

![Breaker page](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-4b2e7ef3c1337a9a998d22d4dc7de612.png)

## NewCompressionFunc

`NewCompressionFunc` 函数使用指定压缩算法名称和对应的 `compressor` 创建函数，创建一个对于算法的响应压缩处理函数。

客户端在请求的 Header 中通过 `Accept-Encoding: gzip, deflate, br, zstd` 表明其支持的压缩编码格式，服务端可据此选择对应的压缩方式返回响应内容。

例如：

- 客户端请求：`Accept-Encoding: gzip, deflate, br, zstd`
- 服务端响应：`Content-Encoding: gzip` 和 `Vary: Content-Encoding`，Body 内容为 gzip 编码。

`Vary: Content-Encoding` 表示响应内容与 `HeaderContentEncoding` 有关。因此在缓存服务中，不能仅以 `Method+Path` 作为缓存的唯一键，还应包含 `HeaderContentEncoding`。  
举例来说，请求分别为 `Content-Encoding: gzip` 与 `Content-Encoding: deflate`，由于返回内容的编码不同，若缓存服务错误地将 deflate 响应内容返回给 gzip 请求，Body 将因无法正确解码而损坏。因此必须通过 `HeaderVary` 进行声明以确保缓存有效性。

常说的 Gzip 只是 HTTP 支持的压缩方式之一，实际还有效率更高的 br（Brotli）和 zstd（Zstandard），这两种通常在 HTTPS 场景中使用。压缩仅用于服务端的响应内容，客户端的请求内容不进行压缩，主要因为客户端无法确定服务端是否支持压缩，因此默认禁用。即使服务端支持，也需通过 `HeaderContentEncoding` 协商才能启用压缩。

在客户端支持该压缩算法并且不是 `Upgrade` 请求时启用压缩，并替换 `eudore.ResponseWriter` 实例，在写入数据时进行压缩：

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
> 使用 `*sync.Pool` 直接缓存 `*responseWriterCompress` 实例，其中包括 `compressor` 接口的实现压缩 `Writer`。

```go
type compressor interface {
	Reset(w io.Writer)
	Write(b []byte) (int, error)
	Flush() error
	Close() error
}
```

所有压缩编码器都实现了 `compressor` 接口，因此该接口可以用于泛指任意编码格式的压缩 `Writer`，例如：[gzip.Writer](https://pkg.go.dev/compress/gzip#Writer)。

在以下几种情况下，服务端不会启用压缩编码：

* `Upgrade` 请求，例如 WebSocket，不处理响应内容。
* 未设置 `HeaderContentEncoding` 或其值为 `identity`，表示禁用压缩。
* 响应内容太小，压缩反而增加体积；当 Body 长度小于 `CompressionBufferLength`（1024）时不会启用压缩，包括 `MethodHead` 请求。
* 原始数据已经是压缩格式（如 `.zip`, `.jpg`, `.mp4` 等），二次压缩效果不佳。

> [!TIP]
> 压缩后的 Body 长度不可预估，因此会删除 `HeaderContentLength` 并改用 `chunked` 传输方式。

## NewCompressionMixinsFunc

`NewCompressionMixinsFunc` 支持多种压缩方式，依据客户端 `Accept-Encoding` 中的内容进行协商，并根据服务端设定的编码优先级依次匹配，选择被客户端支持的压缩格式用于响应。

```go
func NewCompressionMixinsFunc(compresss map[string]func() any) Middleware {
	names, pools := initCompress(compresss)
	return func(ctx eudore.Context) {
		// 基本的是否压缩检查
		encoding := ctx.GetHeader(eudore.HeaderAcceptEncoding)
		if encoding == "" ||
			encoding == CompressionNameIdentity ||
			ctx.GetHeader(eudore.HeaderConnection) ==
				eudore.HeaderValueUpgrade {
			return
		}

		// 按优先顺序判断，客户端是否支持这个编码
		for i := range names {
			if strings.Contains(encoding, names[i]) {
				handlerCompress(ctx, pools[i])
				return
			}
		}
	}
}
```

在 `initCompress` 初始化过程中，压缩算法会根据 `DefaultCompressionOrder` 中的顺序设置优先级，决定多种编码方式中的选择顺序：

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
	// 编码优先级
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

Go 标准库默认支持 `compress/flate` 和 `compress/gzip`，若需启用 Brotli（br）和 Zstandard（zstd）需自行扩展。  
以下是添加 br 与 zstd 支持的示例：

```go
import "github.com/andybalholm/brotli"
import "github.com/klauspost/compress/zstd"
// 给全局默认压缩方法中添加br和zstd
func init() {
	middleware.DefaultCompressionEncoder[middleware.CompressionNameBrotli] = func() any {
		return brotli.NewWriter(nil)
	}
	middleware.DefaultCompressionEncoder[middleware.CompressionNameZstandard] = func() any {
		w, _ := zstd.NewWriter(nil)
		return w
	}
}

	// 显式传递使用的4种压缩方法。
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

`NewDumpFunc` 用于创建一个中间件，**拦截并收集请求和响应数据**，并通过 WebSocket 实时发送给所有客户端进行调试查看。

仅当存在 WebSocket 客户端连接时，才会启用请求/响应捕获逻辑。
它通过读取 `*http.Request` 获取请求相关信息，并实现自定义 `ResponseWriter` 接口来拦截和记录响应数据。

```go
func NewDumpFunc(router eudore.Router) Middleware {
	var d dump
	router.GetFunc("/dump/connect", d.handler)
	// 构造并发送 dump 信息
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

		// 处理 panic 信息
		r := recover()
		if r != nil {
			msg.Status = eudore.StatusInternalServerError
			msg.ResponseBody = fmt.Appendf(nil, "panic: %v", r)
			d.writeMessage(msg)
			panic(r)
		}
		// 发送请求数据
		d.writeMessage(msg)
	}
	return func(ctx eudore.Context) {
		// 无监听客户端时跳过
		if d.number() == 0 {
			return
		}

		// 包装响应 writer 以截获响应内容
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
> 这是一个实验性质的中间件，谨慎使用！！并需要添加权限控制防止暴露用户信息。
> 请求体和响应体会被完整加载到内存中，大体积请求可能导致较高内存占用。

显示请求：

![Dump page](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-cdd79f5907716410c3e0252e1cda44ae.png)

## NewGzipFunc 

`NewGzipFunc` 创建一个使用 gzip 算法压缩响应 Body 的中间件，参考 [NewCompressionFunc](#newcompressionfunc)

```go
func NewGzipFunc() Middleware {
	return NewCompressionFunc(CompressionNameGzip, compressionWriterGzip)
}
```

## NewHeaderAddFunc

`NewHeaderAddFunc` 创建一个中间件，在响应中追加指定的 HTTP Header。

该函数接收一个 `http.Header` 类型的参数 `h`，若 `h` 非空，则在处理每个请求时，会将其中的所有 Header 键值对追加到响应中。若某个 Header 已存在，则使用 `append` 将新的值追加而不是覆盖，确保原有 Header 不被破坏。

示例用途包括添加响应Header ，如 `Server`, `Cache-Control` 等。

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

`NewHeaderAddSecureFunc` 创建一个增强版本的 Header 添加中间件，在追加用户传入的 Header 基础上，默认附加常用的基础安全 Header，提升响应的浏览器安全性。

默认添加的安全 Header 包括：

* `X-Content-Type-Options: nosniff` 防止浏览器 MIME 类型猜测
* `X-Frame-Options: SAMEORIGIN` 防止点击劫持
* `X-XSS-Protection: 1; mode=block` 启用浏览器的 XSS 过滤

用户传入的 Header（参数 `h`）将被合并进默认安全 Header 中，若存在同名键值，则追加而非覆盖。

最终使用 `NewHeaderAddFunc` 进行 Header 写入。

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

`NewHeaderDeleteFunc` 创建一个中间件，用于根据客户端 IP 判断是否删除指定的请求 Header，以防止伪造请求头带入服务端。

该中间件的核心作用是拦截客户端伪造的上游代理头信息（如 `X-Real-IP`、`X-Forwarded-For` 等）。这些 Header 通常由 Nginx、Envoy 等反向代理设置，不应由外部客户端直接发送。

中间件会检查请求来源 IP 是否在允许的可信 IP 列表中（默认为内网和本地地址段）。若不在，则清除指定的 Header。

默认的受保护 Header 包括：

* `X-Real-IP`
* `X-Forwarded-For`
* `X-Forwarded-Host`
* `X-Forwarded-Proto`
* `X-Request-ID`
* `X-Trace-ID`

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

	// 复用了[NewBlackListFunc]的IP段匹配算法。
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

该中间件适用于服务部署在代理层之后的场景，确保只有来自可信代理的请求可以保留代理头信息，从而保护服务不受 Header 伪造干扰。

## NewHealthCheckFunc

`NewHealthCheckFunc` 创建一个中间件，用于实现应用的健康检查接口（Health Check）。

该中间件从应用上下文 `context.Context` 中读取注册的元信息（`eudore.ContextKeyAppValues`），依次检查每个组件是否实现 `Metadata() any` 方法，并从返回的元数据中判断是否存在 `Health=false` 字段，用于确定该组件的健康状态。

- 如果任一组件标记为 `Health=false`，返回 `503 Service Unavailable` 状态码，并输出组件名称；
- 若所有组件健康，则响应 `200 OK`，输出文本 `"OK"`。
- 实现为 [NewMetadataFunc](#newmetadatafunc) 的简化。

```go
func NewHealthCheckFunc(app context.Context) Middleware {
	return func(ctx eudore.Context) {
		vals := app.Value(eudore.ContextKeyAppValues).([]any)
		for i := 0; i < len(vals); i += 2 {
			meta := anyMetadata(vals[i+1])
			if meta != nil && !handlerHealthValue(meta) {
				// 存在 Health=false
				writePage(ctx, eudore.StatusServiceUnavailable, DefaultPageHealth, fmt.Sprint(vals[i]))
				return
			}
		}
		_, _ = ctx.WriteString("OK")
	}
}
```

注册路由：

```go
	app.GetFunc("/health", middleware.NewHealthCheckFunc(app))
```

## NewLoggerFunc

`NewLoggerFunc` 创建一个中间件，用于输出请求访问日志（access log），以结构化日志形式记录每次 HTTP 请求的核心信息及可选字段。

默认输出字段为 `middleware.DefaultLoggerFixedFields`，包括：

- `host`：请求 Host
- `method`：请求方法
- `path`：请求路径
- `proto`：HTTP 协议版本
- `realip`：客户端真实 IP
- `route`：匹配路由信息
- `status`：响应状态码
- `bytes-out`：响应内容大小
- `duration`：请求处理耗时（单位：s）

可配置输出字段为 `middleware.DefaultLoggerOptionalFields`，可通过传入 `params` 参数自定义额外日志字段，支持以下形式：

- `param:<name>`：路径参数 `ctx.GetParam(name)` 的值
- `request:<Header>`：输出请求 Header 中的指定字段
- `response:<Header>`：输出响应 Header 中的指定字段
- `cookie:<name>`：输出请求 Cookie 中指定名称的值
- `remote-addr`：输出客户端原始 IP 地址
- `scheme`：输出协议（http/https）
- `querys`：输出原始查询字符串
- `byte-in`：输出请求体长度（Content-Length）

> [!TIP]
> 默认配置的参数为：`response:X-Request-Id`、`response:X-Trace-Id`。
> 例如 URI 参数、GEO数据等自定义值，可以前置中间件传递到 `Params`，然后输出到访问日志进行分析。
> 如果客户端请求 Body 是 `chunked` 传输，`byte-in` 可能没有记录请求Body长度，可用使用 [NewBodySizeFunc](#newbodysizefunc) 完善统计消息。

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

		// 添加动态参数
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

		// 设置等级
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

注意事项：

- 当响应状态码为 5xx（如 500、502）时，自动提升日志等级为 `LoggerError`，并附加错误信息字段，其他情况下输出为 `LoggerInfo`。
- 若多个参数配置生成了同名字段，会导致日志输出字段重复，结构化日志（如 JSON）解析失败；
- 中间件**不会处理 panic**，需要将其放在 `NewRecoveryFunc` 之前；
- 日志输出时间为接受请求的时刻，不是处理结束时间。
- 请求时间为 `ctx.Next()` 执行前的时间，表示整个中间件链执行时长。

example:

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

日志输出示例：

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
> `duration` 单位固定为秒，精度为小数点后3位或6位，由 [eudore.GetStringDuration] 函数处理，方便查看和统计。

## NewLoggerWithEventFunc

`NewLoggerWithEventFunc` 创建一个针对 Server-Sent Events（SSE）请求优化的访问日志中间件。
其行为与 `NewLoggerFunc` 类似，区别在于：**对 SSE 请求提前写入日志，避免统计数据失真。**

在使用 `NewLoggerFunc` 处理普通请求时，`duration` 字段记录的是从请求进入到响应完成的总耗时。
但对于 SSE 请求（`Accept: text/event-stream`），连接可能持续数分钟甚至数小时，日志记录在连接断开时才执行，导致：

- `duration` 远超正常范围。
- 日志延迟严重，在断开时才写入日志。
- 日志分析系统误判请求性能。

因此该中间件在检测到 SSE 请求时，将日志输出至第一次调用 `Flush()` 时执行，即响应首次推送数据时记录访问日志，其它请求行为与 `NewLoggerFunc` 保持一致。

- 对非 SSE 请求：立即执行 `ctx.Next()` 后记录日志并写入日志；
- 对 SSE 请求：包装 `ResponseWriter`，在首次调用 `Flush()` 时执行日志记录；
- 后续所有 `Flush()` 调用均不再触发日志重复输出。

```go
func NewLoggerWithEventFunc(log eudore.Logger, params ...string) Middleware {
	call := loggerInit(log, params)
	return func(ctx eudore.Context) {
		now := time.Now()
		// 非SSE请求，正常处理
		if ctx.GetHeader(eudore.HeaderAccept) != eudore.MimeTextEventStream {
			ctx.Next()
			call(ctx, now)
			return
		}

		// SSE 请求，替换 ResponseWriter，拦截 Flush
		w := &responseWriteFlush{
			ResponseWriter: ctx.Response(),
			ctx:            ctx,
			now:            now,
			call:           call,
		}
		ctx.SetResponse(w)
		ctx.Next()
		// 手动flush，写入日志。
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
		// 实际写入一次日志
		w.call(w.ctx, w.now)
		w.call = nil
	}
}
```

中间件接收与 [NewLoggerFunc](#newloggerfunc) 相同的参数，用法完全兼容，只是会针对SSE请求增加额外处理。例如：

```go
middleware.NewLoggerWithEventFunc(app,
	"response:X-Request-Id",
)
```

## NewLoggerLevelFunc 

`NewLoggerLevelFunc` 创建一个中间件，用于在每个请求中动态设置日志级别。

该中间件根据传入的转换函数 `fn` 的返回值，设置当前请求上下文中的 `LoggerLevel`。日志级别范围为：

- `0`: `LoggerDebug`
- `1`: `LoggerInfo`
- `2`: `LoggerWarning`
- `3`: `LoggerError`
- `4`: `LoggerFatal`

默认转换函数通过解析 URI 查询参数 `eudore_debug` 来判断日志级别。例如：

```
GET /api/foo?eudore_debug=1
```

将把当前请求的日志级别设置为 `LoggerInfo`。

如果转换函数返回值不在 `[0-5)` 区间，中间件将忽略设置。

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

此中间件适用于开发或调试阶段，可通过请求参数动态调整**单个请求**的日志详细程度，无需修改全局日志配置，便于排查问题或追踪特定调用流程。

在生产环境中使用时，应格外注意安全控制。推荐通过自定义转换函数 `fn(ctx)` 实现如下策略：

- **限制来源**：仅允许来自可信 IP 或具备特定 Header、Token 的请求；
- **限定路径**：仅对部分接口启用动态日志调整；
- **控制等级范围**：防止日志级别被提升至 `Debug` 导致信息泄露。

对于不满足条件的请求，`fn(ctx)` 应返回 `-1`，中间件会自动忽略该请求的日志级别变更，确保默认日志策略不被破坏。

## NewLookFunc

`NewLookFunc` 函数用于创建一个响应处理器，用于在 Web 页面中查看对象的详细数据信息，支持多种展示格式。

```go
func NewLookFunc(data any) Middleware {
	// 支持传入动态函数生成数据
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
				Depth:   eudore.GetAnyByString(ctx.GetQuery("d"), 10), // 显示最大层级
				ShowAll: eudore.GetAnyByString(ctx.GetQuery("all"), false), // 是否包含非导出字段
				Godoc:   eudore.GetAnyByString(doc, eudore.DefaultGodocServer), // godoc 链接地址
				Refs:    make(map[uintptr]*lookValue),
				Depths:  make(map[uintptr]int),
			},
		}

		v := fn(ctx)
		if look.ShowAll && v != nil {
			v = reflect.ValueOf(v)
		}
		// 使用GetValueByPath处理路径信息
		val, err := eudore.GetValueByPath(v, strings.ReplaceAll(ctx.GetParam("*"), "/", "."), nil)
		if err != nil {
			ctx.Fatal(err)
			return
		}
		if val.CanAddr() {
			val = val.Addr()
		}
		// 扫描并构造数据结构
		look.Scan(val, 0)

		path := strings.TrimSuffix(ctx.Path(), "/")
		raw := ctx.Request().URL.RawQuery
		// 根据请求头或format参数返回不同格式的数据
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

	// 访问 /look/* 需要添加相应权限控制
	admin.GetFunc("/look/*", middleware.NewLookFunc(app))
```

> [!TIP]
> 如果注册了 `NewLookFunc` 路由，建议务必添加权限控制，防止未授权访问暴露应用内部组件的元信息或状态，避免泄露敏感数据。

页面 `/eudore/debug/look/` 使用 HTML 格式展示数据结构，第 6 行的 `Logger` 字段是被折叠状态。
对于复合结构，支持通过点击 `+` 和 `-` 控制展开或折叠，便于快速定位和查看数据内容。

字段名可点击展开子属性；类型名称可跳转至对应的 `godoc` 类型定义，便于深入查看结构定义。

![Look page](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-721245ab94b49cda4a03f270d41b00e0.png)

开发者可按需设置以下 URI 参数以控制展示行为（可通过浏览器 F12 查看提示参数）：

- `d=10`：控制显示的最大嵌套层数；
- `all=false`：是否展示未导出的私有字段；
- `format=html/json/text`：设置响应的展示格式；
- `godoc=https://golang.org`：设置类型链接跳转的 `godoc` 地址；
- `width=60`：设置 HTML 格式下每一级的缩进宽度。

## NewMetadataFunc

`NewMetadataFunc` 创建一个中间件，用于返回当前应用中注册的所有组件元数据（metadata）。

该函数同样从 `context.Context` 中获取 `eudore.ContextKeyAppValues` 注册信息，并渲染输出。支持两种模式：

- **单个元数据查询**：通过路由参数 `name` 指定 key，返回对应组件的元信息；
- **全部元数据查询**：若未指定 `name`，将返回所有组件的元信息集合。

如果任一组件的元信息中包含 `Health=false` 字段，返回状态码将设置为 `503 Service Unavailable`，但仍会返回完整内容。

```go
func NewMetadataFunc(app context.Context) Middleware {
	return func(ctx eudore.Context) {
		// 指定对象的 Metadata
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
		// 获取全部 Metadata
		metas := make(map[string]any, len(vals)/2)
		for i := 0; i < len(vals); i += 2 {
			meta := anyMetadata(vals[i+1])
			if meta != nil {
				if healthy {
					// 检查状态
					healthy = handlerHealthValue(meta)
				}
				metas[fmt.Sprint(vals[i])] = meta
			}
		}
		if !healthy {
			// 设置 503
			ctx.WriteStatus(eudore.StatusServiceUnavailable)
		}
		_ = ctx.Render(metas)
	}
}
```

函数 `anyMetadata(i any)` 会尝试调用组件的 `Metadata() any` 方法，提取其元信息。该接口为非强制实现，组件可选择不提供。

```go
func anyMetadata(i any) any {
	metaer, ok := i.(interface{ Metadata() any })
	if ok {
		return metaer.Metadata()
	}
	return nil
}
```

函数 `handlerHealthValue(i any)` 会使用反射提取元信息中的 `Health` 字段：

* 若存在 `Health` 字段且为 `bool` 类型，则使用其值作为健康标志；
* 若不存在，默认认为健康（返回 `true`）；
* 支持指针、接口等嵌套结构自动解引用。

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

路由注册：

```go
	admin.GetFunc("/metadata/*", middleware.NewMetadataFunc(app))
```

> [!TIP]
> 如果注册了 `NewMetadataFunc` 路由，建议务必添加权限控制，防止未授权访问暴露应用内部组件的元信息或状态，避免泄露敏感数据。

数据展示:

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
> 为节省篇幅其中 `router` 部分数据被手动删除了。

## NewPProfFunc

`NewPProfFunc` 函数用于创建一个 `net/http/pprof` 页面响应处理函数，并扩展了 `handlerPProfGoroutine` 和 `handlerPPorfIndex`，支持多种数据格式的返回以及跳转到 `godoc` 的链接功能。

```go
var DefaultPProfHandlers = map[string]http.Handler{
	"cmdline":      http.HandlerFunc(pprof.Cmdline),
	"profile":      http.HandlerFunc(pprof.Profile),
	"symbol":       http.HandlerFunc(pprof.Symbol),
	"trace":        http.HandlerFunc(pprof.Trace),
	"allocs":       pprof.Handler("allocs"),
	"block":        pprof.Handler("block"),
	"heap":         pprof.Handler("heap"),
	"mutex":        pprof.Handler("mutex"),
	"threadcreate": pprof.Handler("threadcreate"),
	"expvar":       expvar.Handler(),
}
func NewPProfFunc() Middleware {
	return func(ctx eudore.Context) {
		name := ctx.GetParam("*")
		handler, ok := DefaultPProfHandlers[name]
		if ok {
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

	// example
	// 注册 pprof 路由，建议结合权限控制使用
	admin.GetFunc("/pprof/*", middleware.NewPProfFunc())
```

页面 `/eudore/debug/pprof/goroutine?debug=1` 会展示当前运行时的 goroutine 栈信息。页面内容通过 HTML 渲染，支持跳转功能：

* 左侧显示函数在 `godoc` 中的定义位置；
* 右侧为对应的 `godoc` 源码跳转链接（蓝色文字为可点击的地址）。

页面同时支持多格式响应输出，例如 JSON 或纯文本，便于在不同场景下使用（调试、采集、展示等）。

![Pprof page](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-f60d67e9e4bd8cae58a3cf3161c994d3.png)  

> [!TIP]
> 默认的 `godoc` 链接地址为 `https://golang.org`。但请注意：对于非最新版的标准库，跳转到的代码行可能不准确。
> 你可以通过 URL 参数 `godoc` 或设置全局变量 `eudore.DefaultGodocServer`，将链接修改为自建的 `godoc` 服务，以确保跳转位置正确。

## NewRateRequestFunc

`NewRateRequestFunc` 是一个使用的[Token Bucket](#token-bucket)实现限流中间件。 

`*rate` 作为限流器的控制中心，它通过维护一个按 Key 区分的 `rateBucket` 映射来实现按用户或其他维度限流。

Key默认使用用户IP，也可以自定义按照用户ID或用户ID多种混合Key。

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

在限流控制过程中，首先根据请求提取用户唯一标识（如 IP、用户 ID、Token 等），用于选择对应的令牌桶，然后由该令牌桶判断当前是否允许请求通过（基于速率和突发策略）。

限流结果会通过 HTTP Header 记录状态信息（如是否被限流、桶容量剩余、下一次可访问时间等），便于客户端感知，方便客户端进行重试。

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

下面四个Header记录当前令牌桶的状态：
- HeaderXRateLimit 表示令牌桶的容量，即桶中可以存放的最大令牌数量。
- HeaderXRateReset 表示令牌桶将在多长时间后完全填满。通常是一个时间戳或剩余的秒数。
- HeaderXRateRemaining 表示当前令牌桶中剩余的令牌数量。
- HeaderRetryAfter  表示当令牌桶中令牌不足时，客户端需要等待的时间（以秒为单位）。

例如响应Header：
```
X-Rate-Limit: 30
X-Rate-Remaining: 30
X-Rate-Reset: 1752042641
X-Request-Id: 2f8800cb-255f-41ee-a24f-2e1bdf607566
```

## NewRateSpeedFunc

`NewRateSpeedFunc` 是一个基于 [Token Bucket](#token-bucket) 算法实现的**流量限速中间件**。
它与 [`NewRateRequestFunc`](#newraterequestfunc) 共用令牌桶实现，使用一样的令牌桶参数，用于限制**请求体读取和响应体写入的速率**。

虽然这个功能在常规 HTTP 应用中不算常见，但由于底层已实现令牌桶算法，实现起来成本极低，因此本库中提供了完整支持。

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
			// 修改 io.Reader
			req.Body = &requqestReaderRate{
				ReadCloser: req.Body,
				Context:    httpctx,
				rateBucket: rate,
			}
		}
		// 修改 io.Writer
		ctx.SetResponse(&responseWriterRate{
			ResponseWriter: ctx.Response(),
			Context:        httpctx,
			rateBucket:     rate,
		})
	}
}
```

> [!WARNING]
> `speed` 不应低于底层 `io.Reader` 缓冲区大小（ 4KB），否则可能出现阻塞。
> 如果同时启用了 [`NewTimeoutFunc`](#newtimeoutfunc)，可能会因超时而中断请求的读写操作。应合理配置两者参数避免请求时间过长强制终止请求，或跳过 Timeout 中间件。

限速的核心重写 `io.Reader` / `io.Writer` 接口

为了对请求和响应 `Body` 进行速率控制，`NewRateSpeedFunc` 中通过嵌套原始 `io.ReadCloser` 和 `eudore.ResponseWriter`，重写了读写接口，并在其中加入了 `WaitN()` 逻辑。

在每次读/写操作前，调用 `WaitN(ctx, n)` 尝试申请并等待 `n` 个令牌（单位：字节），若 `context` 结束后操作将中断并返回错误。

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
			// 若未读取满 buffer，则归还剩余令牌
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

`NewRecoveryFunc` 创建一个中间件，用于捕获请求处理过程中发生的 panic，记录错误信息和调用栈，同时渲染 `500 Internal Server Error` 响应。  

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
> `m` 接口用于获取额外的调用栈（Call Stack），以补充 `panic` 时的上下文信息，此设计用于传递 `NewTimeoutFunc` 的调用栈。
> 使用闭包函数 `release`，代替在 `defer func() {}` 中动态创建闭包，从而减少运行时的性能消耗。

当 `NewRecoveryFunc` 中间件捕获到 `panic` 时，会生成以下响应和日志内容：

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

`NewRefererCheckFunc` 是一个用于校验请求头 `Referer` 是否合法的中间件，常用于防止跨站请求或未授权来源的访问，使用 [Radix Tree](#radix-tree) 实现 `Referer` 匹配。

Radix使用 `*` 作为分隔符，中间 `*` 可匹配到下一个 `.`、`/` 或 `:`，末尾 `*` 表示可匹配任意后续路径；并区分 `scheme` 域名、端口、路径。

> [!TIP]
> 例如，针对静态资源访问场景，可以使用 `NewRefererCheckFunc` 限制 `Referer` 必须为同源地址，以防止外域盗链。

Referer 匹配规则的key为路径规则、value为是否允许，`key` 值按优先级降序说明：

| Key        | 含义                         |
| ---------- | -------------------------- |
| `"origin"` | 匹配与当前请求 `Host` 同源的 Referer |
| `"example.com"` | 常量匹配 |
| `"example.*"` | 带通配符的匹配 |
| `"*"`      | 匹配任意 Referer 值             |
| `""`       | 匹配 Referer 为空（即客户端未发送该头）   |

`value`: `true` 表示允许，`false` 表示拒绝；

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
			// 不指定scheme时
			node.insert(schemeHTTP+k, state)
			node.insert(schemeHTTPS+k, state)
		}
	}

	return func(ctx eudore.Context) {
		referer := ctx.GetHeader(eudore.HeaderReferer)
		if origin && refererCheckOrigin(ctx, referer) { // 同源检查
			if originvalue {
				return
			}
		} else if len(node.lookNode(referer)) == 1 { // Radix 匹配
			return
		}
		writePage(ctx, eudore.StatusForbidden, DefaultPageReferer, referer)
		ctx.End()
	}
}
```

浏览器默认并不总是发送 `Referer`，例如非 `https` 就不会自动发送，可以使用下面两种方法让其发送：
- 页面配置meta `<meta name="referrer" content="always">`
- 页面HTML设置响应Header `Referrer-Policy: no-referrer-when-downgrade`

example:

```go
middleware.NewRefererCheckFunc(map[string]bool{
	"":         true,                          // 允许未携带 Referer 的请求
	"origin":   true,                          // 允许同源请求
	"*":        false,                         // 拒绝所有不明确配置的 Referer
	"example.com": true,                       // 允许 example.com
	"cdn.example.com": true,                   // 允许 CDN 域名
	"malicious.com": false,                    // 明确拒绝某域
}),
```

## NewRequestIDFunc

`NewRequestIDFunc` 用于创建一个中间件，在日志和响应 Header 中设置请求唯一标识 (`X-Request-ID`)。

启用后，每次请求的响应 Header 中都会包含一个唯一的请求 ID (`X-Request-ID`)。
同时，在该 `Context` 中输出的所有日志也会附带相同的请求 ID，便于追踪和关联请求相关的操作。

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
		// 获取请求头中的 X-Request-ID
		requestID := ctx.GetHeader(eudore.HeaderXRequestID)
		if requestID == "" {
			// 如果请求头未设置，生成一个新的 Request ID  
			requestID = fn(ctx)
		}
		ctx.SetHeader(eudore.HeaderXRequestID, requestID)

		// 将 Request ID 添加到日志中
		log := ctx.Value(eudore.ContextKeyLogger).(eudore.Logger)
		log = log.WithField(key, requestID).WithField("logger", true)
		ctx.SetValue(eudore.ContextKeyLogger, log)
	}
}
```

使用自定义uuid生成函数设置 `Request ID`：

```go
import "github.com/google/uuid"

app.AddMiddleware(middleware.NewRequestIDFunc(func(eudore.Context) string {
	return uuid.New().String()
}))
```

> [!TIP]
> 当启用链路追踪（如 `OpenTelemetry` 或 `Jaeger`）后，可以不再使用 `NewRequestIDFunc` 中间件。  
	此时，`HeaderXTraceID` 已经提供了唯一标识请求链路的功能，与 `HeaderXRequestID` 存在重复功能。建议统一使用 `TraceID` 进行追踪。
> 默认实现会从当前请求获得[HeaderXRequestID]，例如 nginx 可以传递`$request_id` 信息，但是当不传递[HeaderXRequestID]时，需要使用 `NewHeaderDeleteFunc` 中间件清理外部header，防止伪造id。

## NewRewriteFunc

`NewRewriteFunc` 创建一个路径重写中间件，用于在请求进入时根据配置的规则修改 URL 路径，实现内部跳转、接口版本兼容或目录映射等功能；使用 [Radix Tree](#radix-tree) 算法实现路径匹配。

匹配与重写规则：
- 匹配模式中的 `*` 为通配符，占位并提取路径片段作为参数；
  - 普通 `*` 匹配当前路径层级；
  - 结尾的 `*` 会匹配剩余全部路径；
- 重写目标路径中使用 `$0` ~ `$9` 引用匹配结果，对应第 0~9 个参数；
- 最多支持 10 个参数匹配与替换；

例如：

```go
"/public/*"     → "/static/$0"
"/api/v1/*"     → "/api/v3/$0"
"/user/*/icon"  → "/users/icon/$0"
```

实现方式是：将所有**匹配模式**（作为 key）构建为一个 Radix Tree，节点数据（value）为对应的**拼接模板**。
当请求路径与某个模式匹配时，取出该节点的模板，并根据匹配参数组装出新的路径。

```go
func NewRewriteFunc(data map[string]string) Middleware {
	// 使用Radix
	node := new(radixNode[string])
	for k, v := range data {
		node.insert(k, splitRewritePattern(v, strings.Count(k, "*")))
	}
	return func(ctx eudore.Context) {
		params := []string{}
		pattern := node.lookNodeParams(ctx.Path(), &params)
		if pattern != nil {
			// 构建新的路径
			buf := bytes.NewBuffer(nil)
			for _, p := range pattern {
				// p[0]是用byte保存的索引，index(0)=byte(0)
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

在调试路径重写逻辑时，可以复制出 `splitRewritePattern` 函数的实现，并运行如下代码：

```go
fmt.Println(splitRewritePattern("/$0-$0-$1-$", 1))
```

该函数会将路径重写模式字符串（如 `/user/$0/info`）解析为一组片段，返回的 `[]string` 包含两种类型的数据：
- 索引：若字符串长度为 1 且字符为 byte 值 `0`–`9`，表示这是一个**参数引用占位符**，对应 `params[index]` 中的值；
- 常量：其他任意长度或不符合索引规则的字符串，直接视为常量拼接内容。

运行结果：

```go
[]string{"/", byte(0), "-", byte(0), "-$1-", "$"}
```

- `"/"`：常量
- `byte(0)`：索引 `$0`（不可见字符）
- `"-"`：常量
- `byte(0)`：再次引用 `$0`
- `"-\$1-"`：无法解析成索引，作为常量处理
- `"$"`：末尾残留 `$` 字符，也作为常量

然后将常量和引用拼接就重写后的字符串路径。

该中间件可通过 `app.AddMiddleware("global", NewRewriteFunc(...))` 添加为全局中间件，**实现在路由器匹配之前修改请求路径**，确保后续的路由、鉴权、日志等处理逻辑均基于重写后的路径进行。

example:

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

`NewRouterFunc` 函数用于将一个实现了 `eudore.RouterCore` 接口的路由器包装为中间件，实现路径匹配后自动执行对应的处理函数。

该中间件在每次请求中执行以下逻辑：

1. 读取当前请求方法和路径，通过路由器 `Match()` 方法查找对应的 `HandlerFuncs`；
2. 根据匹配结果，选择调用方式：
  - **0 个处理器**：忽略；
  - **1 个处理器**：直接调用；
  - **多个处理器**：作为中间件链执行，通过 `ctx.Next()` 顺序调用，**保留 `ctx.End()` 的中断效果**，确保中间件控制权可在任意阶段终止后续处理；
3. 如果此前上下文中设置了 `ParamRoute` 参数，会在处理结束后重置，保持上下文整洁；
4. 当处理器数量大于 1 时，会在调用前记录当前的 handler 状态，并在结束后恢复，避免 handler 链被污染或丢失。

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

该中间件常用于将独立路由逻辑集成到主中间件链中，支持模块化路由设计，例如：

```go
sub := eudore.NewRouter()
sub.AddHandler("GET", "/admin", handler)

// 作为中间件挂载
app.AddMiddleware(NewRouterFunc(sub))
```

这种方式允许将路由作为中间件灵活插入不同路径前缀或上下文环境中，实现更强的路由组合能力。

可以使用 `NewRouterFunc` 配合自定义路由规则实现与 `NewRewriteFunc` 类似的路径映射功能，但 `NewRewriteFunc` 更适合专注于仅修改路径、不绑定处理逻辑的场景。

## NewRoutesFunc

`NewRoutesFunc` 用于通过 `map[string]any` 的路由配置结构，创建并注册中间件路由，然后作为 [NewRouterFunc](#newrouterfunc)使用。

```go
func NewRoutesFunc(routes map[string]any) Middleware {
	router := eudore.NewRouterCoreMux()
	// 禁用404 405处理
	router.HandleFunc("404", "", []eudore.HandlerFunc{})
	router.HandleFunc("405", "", []eudore.HandlerFunc{})
	for k, v := range routes {
		h := eudore.DefaultHandlerExtender.CreateHandlers(k, v)
		// 区分路由方法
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

`NewServerTimingFunc` 是一个调试中间件，用于在响应 Header 中返回 `Server-Timing` 信息，记录服务端从请求开始到第一次写入响应的耗时。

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

当中间件生效时，响应 Header 将包含以下字段： `server-timing: total;dur=1.49`。  
在 Chrome 的开发者工具中，可以在 **Timing** 界面底部看到记录的 `server-timing` 数据 `total 1.49ms`：  

![Chrome Timing](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-971b9e03c372124a6aecb2c5c256d2d2.png)  

> [!TIP]
> 用户可以通过自定义代码，在响应中添加额外的 `HeaderServerTiming` 内容，例如记录特定操作的耗时。

## NewSkipNextFunc

`NewSkipNextFunc` 用于创建中间件，在满足特定条件时跳过下一个处理函数。

它通过 `SetHandlers` 方法动态调整 `HandlerFuncs` 的索引，从而跳过指定数量的 `HandlerFunc`。

```go
func NewSkipNextFunc(key string, values map[string]struct{}) Middleware {
	exclude  := strings.HasPrefix(key, "!")
	key = strings.TrimPrefix(key, "!")
	switch {
	case key == "path":
		return func(ctx eudore.Context) {
			_, ok := values[ctx.Path()]
			if ok != exclude  {
				index, hs := ctx.GetHandlers()
				ctx.SetHandlers(index+1, hs)
			}
		}
	default:
		return nil
	}
}
```

下面展示了两种在特定路径下忽略 `NewBodyLimitFunc` 的实现方式。  
一种是使用闭包包裹原函数添加条件判断；另一种是用 `NewSkipNextFunc` 跳过中间件，从而实现对 `/` 路径不限制 body 大小。

```go
	func NewBodyLimitFuncWithPath(size int, data map[string]struct{}) eudore.Middleware {
		fn := middleware.NewBodyLimitFunc(size)
		return func(ctx eudore.Context) {
			_, ok := data[ctx.Path()]
			if !ok {
				fn(ctx)
			}
		}
	}
	app.AddMiddleware(NewBodyLimitFuncWithPath("path", map[string]struct{}{"/": {}}))

	app.AddMiddleware(
		middleware.NewSkipNextFunc("path", map[string]struct{}{"/": {}}),
		middleware.NewBodyLimitFunc(4<<20),
	)
```

两种方法效果一致，但 `NewSkipNextFunc` 依靠中间件机制跳过处理，状态管理更清晰，并且该方法可以实现条件任意数量的Next。

> [!TIP]
> 你可以自定义匹配条件并通过 [Context.SetHandlers] 动态调整。在某些场景下，可以用该中间件跳过权限检查等操作，例如指定路径时忽略IP白名单检查。

## NewTimeoutFunc

`NewTimeoutFunc` 创建一个中间件，用于为给定的处理程序设置请求处理时间限制。当处理超时时，返回状态码 `503 eudore.StatusServiceUnavailable`。  

尽管超时处理中间件可以有效限制请求处理时间，但在实际实现中存在以下问题：

1. **写入时出现超时状态码异常**  
	当子 goroutine 写入部分数据后，主 goroutine 可能因超时而写入超时响应状态码（如 `503`）。此时，客户端可能已接收到部分数据，导致状态码与实际响应内容不一致。

2. **`http.Header` 并发读写**  
	子 goroutine 和主 goroutine 都可能对 `ResponseWriter` 的 `Header` 进行操作，导致竞态问题，进而引发数据一致性或崩溃风险。

3. **恐慌堆栈无法捕获信息异常**  
	由于子 goroutine 的 `panic` 和调用栈信息无法直接被主 goroutine 的 `recover` 中间件捕获，导致调试和问题追踪变得困难。

4. **`Context` 数据竞争检测**  
	在两个 goroutine 中并发使用同一个 `Context` 对象，可能触发数据竞争问题，无法通过单元测试。

5. **`sync.Pool` 回收 `Context`**  
	当主 goroutine 结束处理并将 `Context` 对象回收到 `sync.Pool` 时，子 goroutine 仍可能使用该 `Context`，导致数据混乱甚至程序崩溃。

在其他框架中通常未实现请求处理超时的中间件功能，而标准库通过 [TimeoutHandler](https://pkg.go.dev/net/http#TimeoutHandler) 提供了该功能的实现。
以下是标准库 `TimeoutHandler` 实现中解决超时问题的方法：
1. 将响应数据缓冲在 `[]byte` 中，等待请求处理结束后一次性写入响应。但是当响应体较大时，会占用较多内存。
2. 在处理超时时使用临时 Header 存储响应头信息，而非直接操作 `ResponseWriter` 的 Header。
3. 使用 `recover` 捕获子 goroutine 中的 `panic`，并通过 `chan` 将错误信息传递到主 goroutine，最后由主 goroutine 再次触发 `panic`。无法传递调用栈信息。可以将 `recover` 中间件置于超时中间件之中，避免显示 `net/http` 的调用栈信息。
4. 标准库 `TimeoutHandler` 不依赖 `Context` 对象，而是对 `ResponseWriter` 和 `Request` 进行了深度复制，避免了数据竞争。
5. 标准库未采用 `sync.Pool` 管理请求相关的资源，因此没有因资源回收导致的数据混乱问题。

`NewTimeoutFunc` 实现借鉴了标准库 `TimeoutHandler`，并具有以下特征：
- 响应数据缓冲在 `[]byte` 中。
- 为超时处理中间件创建了独立的临时 `Header`，避免了与原始 `Header` 的冲突。
- 捕获子 goroutine 的 `panic`，并通过 `panicMessage` 将堆栈和错误信息传递到主 goroutine，无论 `recover` 中间件处于任何位置，都能正常运行并捕获异常。
- `responseWriterTimeout` 支持 `http.Pusher` 接口，确保兼容 HTTP/2 的资源推送。但是不支持 `http.Hijacker` 和 `http.Flusher` 接口，限制了对低级连接操作和流式传输的支持。
- 使用 `sync.Pool` 创建和回收独立的 `Context` 实例，通过数据复制的方式避免并发竞争问题。

通过以上特性，`NewTimeoutFunc` 提供了对请求超时的灵活控制，同时解决了部分并发和资源管理问题。  

以下是 `NewTimeoutFunc` 的实现：

```go
func NewTimeoutFunc(pool *sync.Pool, timeout time.Duration) Middleware {
	release := func(c2 eudore.Context, done chan any) {
		r := recover()
		if r != nil {
			err, ok := r.(error)
			if !ok {
				err = fmt.Errorf("%v", r)
			}
			// 将Call Stack传递给NewRecoveryFunc中间件。
			done <- &panicMessage{eudore.GetCallerStacks(3), err}
			c2.End()
		}
		// 清理新Request使用Form创建的临时文件。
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

		// 创建新的eudore.Context并复制全部数据。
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
			// 复制修改后的参数
			p1 := c1.Params()
			*p1 = append((*p1)[0:0], *c2.Params()...)
			// 处理panic
			if ok {
				panic(msg)
			}

			// 返回响应内容
			to := c1.Response()
			headerCopy(to.Header(), w.h)
			to.WriteHeader(w.c)
			if w.w.Len() != 0 {
				_, _ = to.Write(w.w.Bytes())
			}
		case <-ctx.Done():
			// 处理超时活上下文取消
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

`NewTimeoutSkipFunc` 创建一个可**按条件跳过超时限制**的中间件，是对 [NewTimeoutFunc](#newtimeoutfunc) 的功能增强版本。

默认跳过以下类型请求：

- **WebSocket**（`Connection: upgrade`）
- **Server-Sent Events (SSE)**（`Accept: text/event-stream`）

这些请求属于**长连接**，若强制设置处理超时时间，可能导致连接在预期内被中断，影响通信稳定性。因此默认忽略超时限制。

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

对比 `NewTimeoutFunc`，额外增加一个参数：`fn(ctx)`：用户自定义函数，返回 `true` 表示跳过超时处理；若为 `nil` 则启用默认跳过规则（WebSocket 与 SSE）。

```go
middleware.NewTimeoutSkipFunc(pool, 30*time.Second, nil)
```

也可自定义跳过条件，例如仅跳过某些接口：

```go
middleware.NewTimeoutSkipFunc(pool, 10*time.Second, func(ctx eudore.Context) bool {
	return strings.HasPrefix(ctx.Path(), "/stream/")
})
```

也可用参考 [NewSkipNextFunc](#newskipnextfunc) 在中间件链上跳过 `NewTimeoutFunc`。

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

基数树是一种高效的**前缀匹配数据结构**，通过合并路径的公共前缀来优化存储和查找效率，特别适用于多路径的快速匹配。

本实现为一种变种结构，支持 `*` 通配符，匹配 `//` 之间的一段路径或结尾路径，适用于部分模糊路径匹配场景；代码实现思路与 [路由器Radix][eudore-radix] 一致，一些具体实现方法和思路查看此文。

该基数树结构被用于以下场景：

- [NewCORSFunc](#newcorsfunc)：匹配多个 `HeaderOrigin` 源；
- [NewRefererCheckFunc](#newreferercheckfunc)：匹配请求头中的 `HeaderReferer` 是否合法；
- [NewRewriteFunc](#newrewritefunc)：匹配并重写请求路径。

> [!TIP]
> **Trie Tree**（前缀树）与 **Radix Tree**（基数树）的核心思想相同，都是基于字符前缀构建的树结构。区别在于节点的存储方式：Trie Node 的每个节点只存储一个字符；Radix Node 的每个节点可以存储多个连续字符（子串）。
> 因此，**Radix Tree** 也被称为“压缩前缀树”，相比 Trie 更节省空间，适合处理大量前缀重复的路径结构。


```go
type radixNode[T comparable] struct {
	path     string              // 当前节点的路径片段（为一个或多个字符）
	data     []T                 // 当前节点的数据
	child    []*radixNode[T]     // 子节点（用于精确匹配）
	wildcard *radixNode[T]       // 通配符子节点（用于匹配一段路径）
}
```

> [!IMPORTANT]
> `NewRewriteFunc` 使用的数据类型为 `[]string`，因此 `radixNode` 中的 `data` 字段被定义为通用的 `[]T`，这样既可以用于存储 `[]string` 类型（如路径重写规则），也可以兼容 `[]byte(string)` 等类型，保持结构的通用性与灵活性。

`insert` 方法用于将指定路径插入到 Radix Tree 中，并附加对应的数据。路径中使用 `*` 作为节点分隔符：

- `"/user/*"`：`*` 匹配 `/user/` 之后的**所有内容**，包括多段路径；
- `"/user/*/icon"`：`*` 仅匹配 `/user/` 与下一个 `/` 之间的**单段路径**，不跨层匹配；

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

	// 通配符
	if next.path == "*" {
		if node.wildcard == nil {
			node.wildcard = next
		}
		return node.wildcard
	}

	// 常量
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

`lookNode(path string) []T` 方法用于查找与给定路径匹配的节点数据，支持常量匹配和 `*` 通配符匹配。用于中间件中匹配 `Origin` 和 `Referer` 字段。

```go
func (node *radixNode[T]) lookNode(path string) []T {
	if path == "" && node.data != nil {
		return node.data
	}

	// 常量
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
		// 变量
		if node.wildcard.child != nil {
			// diff split char
			pos := indexBytes(path)
			data := node.wildcard.lookNode(path[pos:])
			if data != nil {
				return data
			}
		}
		// 通配符结尾
		if node.wildcard.data != nil {
			return node.wildcard.data
		}
	}
	return nil
}

```

与路径不同，`Origin` 和 `Referer` 是完整的 URL 格式，路径结构不一定只使用 `'/'` 分隔。为适配这类字段，`indexBytes()` 函数支持以下三种分隔符，方便自定义匹配域名和端口：

```go
[]byte{'.', '/', ':'}
```

数据示例：

```
Origin: <scheme>://<hostname>:<port>
Referer: <url>
Origin: https://developer.mozilla.org
Origin: https://developer.mozilla.org:80
Referer: https://developer.mozilla.org/en-US/docs/Web/JavaScript
Referer: https://example.com/page?q=123
Referer: https://example.com/
```

匹配示例：

```
Origin: *.mozilla.org
Origin: developer.mozilla.org:*
Referer: https://*.mozilla.org/en-US/docs/Web/JavaScript
Referer: https://*.mozilla.org:*/en-US/docs/Web/JavaScript
Referer: https://example.com/*
```

## Binary Tree

二叉树是一种基础且高效的数据结构，其按位展开的结构与 IP 地址的网段划分天然契合，非常适合用于存储和匹配多个 IP 网段。

该二叉树结构被用于以下场景：

- [`NewBlackListFunc`](#newblacklistfunc)：按 IP 匹配黑名单；
- [`NewHeaderDeleteFunc`](#newheaderdeletefunc)：判断 IP 是否为内网；
- [`NewSkipNextFunc`](#newskipnextfunc)：按 IP 条件跳过后续处理逻辑。

相比 `map[string]bool` 只能匹配单个 IP，二叉树结构支持整个网段匹配；
相比标准库中的 [`net.IPNet.Contains`](https://pkg.go.dev/net#IPNet.Contains)，二叉树能在多个网段中快速匹配，性能优势在大规模数据下尤为明显。


以下是一个 IPv4 的简化网段拆分示意，展示二叉树如何通过 bit 位构建结构：

```
00000000(0).0.0.0/0
	├─ 00000000(0).0.0.0/1
	│   ├─ 00000000(0).0.0.0/2
	│   └─ 01000000(64).0.0.0/2
	└─ 10000000(128).0.0.0/1
			├─ 10000000(128).0.0.0/2
			└─ 11000000(192).0.0.0/2
```

等价的抽象位图如下：

```
	0
	├─ 00
	│   ├─ 000
	│   └─ 001
	└─ 01
			├─ 010
			└─ 011
```

每一层表示一个 bit，左子节点代表 `0`，右子节点代表 `1`，多层连接起来即可还原该 IP 网段的二进制前缀，也就是其路径所代表的地址。
节点的深度对应网段掩码（mask），某个节点被标记为 `true` 表示一个合法的 CIDR 网段存在。

树结构定义与插入示例：

示例：插入 `192.0.0.0/8` 后，路径为 `11000000`，节点深度为 8，并借助 [NewLookFunc](#newlookfunc) 工具可视化该树。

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

> [!TIP]
> `Look` 显示的空值数据被我手动删除了，与实际运行显示结果有一点差别；默认显示深度有限，需要修改URI参数 `/eudore/debug/look/?d=30` 增加层级可视化。

然后再多加入几个数值：

```go
	v.Insert(192<<24, 8)
	v.Insert(128<<24, 8) // 随便写的值
	v.Insert(147<<24, 8)
	v.Insert(147<<24, 4)
```

最终结构为多路径分支，支持匹配多个网段。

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
																	Data: bool(true), <---------- 这里 10000000 128/8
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
									Data: bool(true), <---------- 这里 1001 144/4
									Childrens: [2]*main.subnetListV4[
										0: main.subnetListV4{
											Childrens: [2]*main.subnetListV4[
												0: main.subnetListV4{
													Childrens: [2]*main.subnetListV4[
														1: main.subnetListV4{
															Childrens: [2]*main.subnetListV4[
																1: main.subnetListV4{
																	Data: bool(true), <---------- 这里 10010011 147/8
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

实际上，IP 地址本质上是一个 32 位（IPv4）或 128 位（IPv6）的二进制值，字符串形式（如 `"192.168.0.1"`）仅用于人类读写方便。
在程序中，可以使用 `[32]bool` 表示 IPv4 的每一位，但这种方式不如使用 `uint32` 的操作高效，后者更便于通过位运算和移位运算进行判断、提取和路径构建。

```go
func ip2int4mask(ip string) (uint32, int) {
	bit := 32
	// 切割ip mask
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
	// 解析4段值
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

	// 合并4个uint8位uint32
	return fields[0]<<24 | fields[1]<<16 | fields[2]<<8 | fields[3]
}
```

> [!TIP]
> `ip2int4` 函数是这个功能的性能瓶颈。

在 `Insert` 操作中，程序会从 IP 地址的最高位（bit 31）开始，逐位向下处理：
每一位决定在二叉树中向左（`0`）或向右（`1`）移动，若对应子节点不存在则创建新节点，存在则复用。
直到达到掩码长度（mask 对应的深度），将该节点标记为有效网段。

在 `Look` 操作中，沿同样的路径逐位查找32次，如果中途某个子节点不存在，说明当前 IP 不属于任何已记录网段，立即返回不匹配。
若中途遇到已标记的节点，则表示匹配一个网段，可提前返回。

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
> 树使用 `for` 遍历循环替代递归，避免了函数栈调用的性能开销。

IPv6 实现逻辑与 IPv4 完全一致，仅将掩码位数由 `32` 扩展为 `128`，其结构、遍历方式、查找逻辑不变。




内存和CPU消耗：

在当前场景下无论是32或128次位操作查找二叉树，其性能消耗主要在与ip字符串转换为uint32和uint128，二叉树算法优化空间有限，其变种折叠二叉树无法稳定性能提升。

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
> 使用Github Action运行，Compare仅比较匹配结果保证准确性，NetsString使用map匹配IP，使用net库匹配CIDR，NodeString使用IP字符串执行测试，NodeInteger使用uint32或uint128格式IP执行测试。

保存一个 `192.168.1.0` 需要32个 `subnetListV4`，从root向下执行32次查找即可，如果其中一次超出二叉树范围就是表达IP未记录IP，只有查找32次后 `Node.Data=true` 才匹配到保存的IP；
如果保存一个 `192.168.1.0/24`，在查找第24次满足 `Node.Data=true`，就不需要后续操作，是 `192.168.1.0/24` 匹配了 `192.168.1.0` 了。

任意一个ip最多需要内存32\*32=1024Byte，IPv6最多需要内存128\*32=4096Byte=4K，如果复用结构就是最少需要内存32Byte，
当前保存数据越多复用Node可能性越高，每次插入数据创建新Node数量越少。

在一个8阶二叉树(补包含root)中，第m个不同的数据第k层（k二叉树阶数，范围1-8），node创建概率的参考数学表达式为：

![Node Num](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-65fa987f6980722595edeb330d6b6359.png)

下面是8阶二叉树，插入m个创建的Node数量折线图，32阶和128阶数量关系类似，其中X轴为插入第m个不同数据，Y轴分别为创建Node数量和Node总数：

![Node Create](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-d99114a836d2a59b3de4aa4dc318d9e5.png "创建Node数量")

![Node Count](https://raw.githubusercontent.com/wiki/eudore/eudore/img/eudore-middleware-483973bab863918aa77a2b4ac6d87f1d.png "Node总数")

<!-- =IF(ROW()-1 > 256-2^(8-COLUMN()), 0, COMBIN(256-2^(8-COLUMN()), ROW()-1)/COMBIN(255, ROW()-1)) -->

## Token Bucket

`rateBucket` 是一个基于时间戳的**令牌桶（Token Bucket）限流器**，用于控制请求速率，支持突发流量调节。该限流器可灵活用于不同的限流场景：
- [NewRateRequestFunc](#newraterequestfunc)：按请求频率进行限流；
- [NewRateSpeedFunc](#newratespeedfunc)：按数据处理速率（如请求体大小）进行限速。

相比 `golang.org/x/time/rate` 提供的标准实现，本自定义版本去除了部分不必要的复杂逻辑，更轻量，适用于接口保护、中间件限流、写入节流等场景。

类型定义：
```go
type rateBucket struct {
	sync.Mutex
	speed int64 // 每个请求间的最小时间间隔（纳秒）
	max   int64 // 最多允许的请求时间（纳秒），相当于桶容量
	last  int64 // 上一次允许通过的时间戳（纳秒）
}
```

- `sync.Mutex`：保证并发调用时的线程安全。
- `speed`：生成一个令牌所需的时间间隔，例如 `speed = 1000` 表示每 1ms 允许一个请求。
- `max`：最多允许的请求时间，用于控制**突发请求上限**，其值除以 `speed` 可计算出最大突发请求数：`max / speed`。
- `last`：记录上一次成功通过限流校验的时间点，也是令牌桶当前容量；当前可放行的请求数可通过计算：`(now - last) / speed` 得出。

> [!TIP]
> Go时间间隔：Second(s) Millisecond(ms) Microsecond(µs) Nanosecond(ns)，每个单位之间按 **1000 进制换算**，`1s = 1000ms = 1_000_000µs = 1_000_000_000ns`。

相对时间轴

```
speed=200ms max=1000ms
Time ──────────────────────────────────────────────▶

  |        |        |        |        |        |        
  0ms    200ms    400ms    600ms    800ms   1000ms
  ^                                            ^
last (起点)                                   now (当前)
可用令牌数：(1000ms - 0ms) / 200ms = 5 个

           ^                                   ^
         last (第二次)                        now (当前)
可用令牌数：(1000ms - 200ms) / 200ms = 4 个
```

`GetVisitor` 方法获取或创建一个新的 `rateBucket`，创建时last设置为`now - max`，这样就是满令牌桶。
如果获取已存在的`rateBucket`，`last` 可能小于`now-max`，这样令牌数超出了上限，后续使用时需要重置上限。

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

`Allow` 方法用于限流，判断当前状态是否可以获取一个令牌，并返回当前令牌桶的状态。

1. 锁定状态并获取当前时间 `now`（单位：纳秒）。
2. 计算当前状态下一个可允许的时间点 `next = last + speed`。
3. 如果 `now` 已经超过 `next`，表示有令牌可以消费：
	- 更新 `last = next`
	- 检查令牌是否超过上限并重置容量。
	- 返回通过（`ok = true`）
4. 否则，表示创建令牌的时间不足，说明请求太快，拒绝通过（`ok = false`）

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

`WaitN()`  方法用于限速，例如周期写入N byte数据，就尝试“申请”连续的 `n` 个令牌，如果暂时不可用，则阻塞当前调用直到令牌可用或上下文取消。

1. 锁定状态并获取当前时间 `now`（单位：纳秒）。
2. 计算当前状态获取N个令牌的时间点 `next = last + n * speed`。
3. 如果 `now` 已经超过 `next`，表示有令牌可以消费，与Allow一样处理。
4. 如果 `context` 存在 `Deadline`，并且到期时间大于 `next`，那么一定是先 `context` 先到期，`Wait` 会超时。
5. 执行等待时间。
	- 如果等待时间到期，继续执行。
	- 如果context到期，结束处理。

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

适合用于限速逻辑，例如按固定速度读写数据流：

```go
func (r *requqestReaderRate) Read(body []byte) (int, error) {
	length := len(body)
	// 读取消耗N个令牌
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

[http-cors]: zh-http-cors.md
[http-security]: zh-http-security.md#跨站请求伪造-csrf
[eudore-radix]: zh-eudore-radix.md