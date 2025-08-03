# Eudore Client

`Client` 实现创建并发送 HTTP 请求，支持 HTTP 客户端和 HTTP 服务端的测试，
提供了一系列功能，简化了 HTTP 请求的处理和管理。

内置实现这些功能：
- 请求超时设置
- 请求失败重试
- 请求重定向处理
- 请求日志记录
- 请求摘要认证
- 客户端使用http.CookieJar管理
- 客户端创建内部请求
- 客户端自定义Hook
- 请求或客户端自定义选项
- 创建File/Form/JSON/XML Body或自定义编码Body
- 响应Body和状态码检查
- 响应Body和SSE解析

使用 `http.RoundTripper` 发送请求，由标准库实现：
- 请求http/socks代理
- 响应压缩Gzip
- HTTP2支持

接口定义：
```go
type Client interface {
	// The NewRequest method creates and sends a request,
	// using options to customize processing.
	NewRequest(method string, path string, options ...any) error
	// The NewClient method uses options to create a new Client,
	// inheriting Options.
	NewClient(options ...any) Client
	GetRequest(path string, options ...any) error
	PostRequest(path string, options ...any) error
	PutRequest(path string, options ...any) error
	DeleteRequest(path string, options ...any) error
	HeadRequest(path string, options ...any) error
	PatchRequest(path string, options ...any) error
}
```

**Client** 接口主要包含两个核心方法，还包含以下组件：
- `NewRequest`：用于创建并发送请求。
- `NewClient`：用于基于当前 `Client` 选项创建一个新的 `Client` 实例。
- **ClientOption**：
- **ClientBody**：
- **ClientHook**：

TODO

此外，接口还包含 6 种常见 HTTP 方法请求，与 `Router` 接口的方法相对应。

## Client.NewClient

`NewClient` 方法用于创建一个默认的 `Client`，默认启用了以下两个 `Hook`：
- **NewClientHookTimeout**：处理请求超时。
- **NewClientHookRedirect**：处理重定向逻辑。

同时，`NewClient` 方法也支持结合其他自定义的 `ClientHook` 和 `ClientOption` 进行扩展。  
若需要创建一个无默认 `Hook` 的 `Client`，可以使用 `NewClientCustom` 方法。

在 `clientStd` 中包含以下属性：
- **Transport**  
  底层未被 Hook 包装的 `http.RoundTripper`。
- **RoundTripper**  
  实际用于发送请求的 `http.RoundTripper`，包含所有 Hook 的包装逻辑。
- **Option**  
  创建请求时使用的 `ClientOption` 配置。
- **Hooks**  
  当前使用的全部 `ClientHook` 集合。
- **Names**  
  当前使用的全部 Hook 名称集合，用于去重，避免重复添加相同的 Hook。

`*http.Client` 同样使用了 `http.RoundTripper`，但由于其内部自带了一些类似 Hook 的功能包装，这种设计与 `eudore.Client` 的设计存在冲突。  
为此，`eudore.Client` 仅复用 `http.RoundTripper`，而避免直接使用 `*http.Client` 提供的其他包装功能，以确保设计的一致性和灵活性。

```go
type clientStd struct {
	Transport    http.RoundTripper
	RoundTripper http.RoundTripper
	Option       *ClientOption
	Hooks        []ClientHook
	Names        []string
}

func NewClient(options ...any) Client {
	client := newClientStd()
	client.Hooks = []ClientHook{
		NewClientHookTimeout(DefaultClientTimeout),
		NewClientHookRedirect(nil),
	}
	client.Names = []string{
		client.Hooks[0].Name(),
		client.Hooks[1].Name(),
	}
	return client.NewClient(options...)
}

func newClientStd() *clientStd {
	return &clientStd{
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           newDialContext(),
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		},
		Option: &ClientOption{
			Context: context.Background(),
		},
	}
}
```

`newDialContext` 函数用于创建 HTTP 客户端的 `DialContext` 函数，以实现内部请求功能。具体逻辑如下：
- 如果目标为内部请求的 `Host`，则从环境上下文中获取到对应的服务端处理连接。
- 通过 `net.Pipe()` 方法建立客户端与服务端之间的双向数据传输连接，直接在内存中传输数据，避免监听 TCP 端口或使用 TCP 协议传输。

此方法主要用于支持内部测试场景。

```go
func newDialContext() func(ctx context.Context, network, addr string) (net.Conn, error) {
	fn := (&net.Dialer{
		Timeout:   DefaultClientDialTimeout,
		KeepAlive: DefaultClientDialKeepAlive,
	}).DialContext
	type ServeConn interface{ ServeConn(conn net.Conn) }
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if network == "tcp" &&
			strings.HasPrefix(addr, DefaultClientInternalHost) {
			port := addr[len(DefaultClientInternalHost):]
			if port == ":80" || port == "" {
				server, ok := ctx.Value(ContextKeyServer).(ServeConn)
				if ok {
					serverConn, clientConn := net.Pipe()
					server.ServeConn(serverConn)
					return clientConn, nil
				}
			}
		}

		return fn(ctx, network, addr)
	}
}
```

## Client.NewClient

`NewClient` 方法用于基于当前客户端配置创建一个新的客户端实例，并可通过 `options` 参数追加新配置。

该方法的执行逻辑如下：
1. **深复制当前客户端配置**：对 `clientStd` 进行深复制，确保原配置不受影响。
2. **处理传入的 `options`**：根据类型分类处理。
3. **生成新的 RoundTripper**：通过 `Hook` 包装生成发送请求时使用的 `RoundTripper`。

### Options 参数支持的类型
`options` 参数支持以下 4 类类型，用于灵活调整新客户端的配置：
- **ClientHook**  
  添加或替换 Hook：
  - 如果 `ClientHook` 的名称与现有 Hook 重复，则替换旧的 Hook。
  - 否则，将新的 `ClientHook` 添加到 Hook 列表中。
- **http.RoundTripper**  
  修改发送请求时使用的基础 `RoundTripper`。  
  默认使用 `*http.Transport`，也可以替换为其他类型的 `Transport`。
- **func(http.RoundTripper)**  
  基于当前 `Transport` 的回调函数。  
  可以通过断言修改 `Transport` 的字段，便于自定义行为，例如修改当前 `*http.Transport` 部分属性。
- **ClientOption**  
  应用新的客户端选项，允许在新客户端中继承或追加自定义配置。

```go
func (client *clientStd) NewClient(options ...any) Client {
	client = &clientStd{
		Transport:    client.Transport,
		RoundTripper: client.RoundTripper,
		Option:       client.Option,
		Hooks:        append([]ClientHook{}, client.Hooks...),
		Names:        append([]string{}, client.Names...),
	}
	var opts []any
	for i := range options {
		switch o := options[i].(type) {
		case ClientHook:
			client.RoundTripper = nil
			name := o.Name()
			pos := sliceIndex(client.Names, name)
			if pos == -1 || name == "" {
				client.Hooks = append(client.Hooks, o)
				client.Names = append(client.Names, name)
			} else {
				client.Hooks[pos] = o
			}
		case http.RoundTripper:
			client.RoundTripper = nil
			client.Transport = o
		case func(http.RoundTripper):
			o(client.Transport)
			options[i] = nil
		default:
			opts = append(opts, o)
		}
	}

	if client.RoundTripper == nil {
		client.RoundTripper = client.Transport
		for _, hook := range client.Hooks {
			client.RoundTripper = hook.Wrap(client.RoundTripper)
		}
	}
	client.Option = client.Option.clone().appendOptions(opts)
	return client
}
```

## NewRequest

NewRequest方法实现创建和发送http.Request。

使用Client.ClientOption和当前请求options自定义配置请求

TODO:

```go
func (client *clientStd) NewRequest(method string, path string, options ...any) error {
	option := client.Option.clone().appendOptions(options)
	path = option.parsePath(path)
	ctx := option.Context
	if option.Trace != nil {
		ctx = NewClientTraceWithContext(ctx, option.Trace)
	}

	req, err := http.NewRequestWithContext(ctx, method, path, option.Body)
	if err != nil {
		return err
	}
	option.apply(req)

	resp, err := client.getRoundTripper(option.Hooks).RoundTrip(req)
	if resp != nil {
		defer resp.Body.Close()
	}
	if err != nil {
		return err
	}
	return option.release(resp)
}
```

## ClientOption

`ClientOption` 定义了 `Client` 或 `http.Request` 的请求选项，可用于 `NewRequest` 方法和 `NewClient` 方法，以支持自定义请求设置。

- 在 `NewClient` 方法中使用时，`ClientOption` 会被追加到 `Client` 内。
- 在 `NewRequest` 方法中使用时，会先复制 `Client` 的 `ClientOption`，然后追加新的请求选项，用作当前请求的配置。

```go
type ClientOption struct {
	Context       context.Context
	Body          io.Reader
	Host          string
	URL           *url.URL
	Values        url.Values
	Headers       []string
	Hooks         []ClientHook
	RequestHooks  []func(*http.Request)
	ResponseHooks []func(*http.Response) error
	// Trace 保存 ClientTrace 数据，启用 httptrace。
	Trace *ClientTrace
}
```

### 字段说明
- **Context**  
  请求的默认上下文。如果请求未提供 `context.Context`，则使用此值。
  
- **Body**  
  请求的主体内容。
  
- **Host**  
  请求的主机名。

- **URL**  
  请求的基础 URL 地址。
  - 当请求路径为相对路径时，会基于此 URL 补全完整路径。
  - 如果请求未包含 schema 和 host，则使用此 URL 的 schema 和 host。

- **Values**  
  额外的查询参数，这些参数会追加到路径中的查询参数之后。

- **Headers**  
  请求附加的 HTTP Header 键值对。

- **Hooks**  
  自定义 `ClientHook`，可用于修改 `http.RoundTripper`。

- **RequestHooks**  
  自定义请求 Hook，允许在发送前修改请求对象。

- **ResponseHooks**  
  自定义响应 Hook，支持在读取响应后进行处理。返回 `error` 后会终止后续处理。

- **Trace**  
  启用 `httptrace` 或保存当前请求的 Trace 信息。

以下是实现 `ClientOption` 解析自定义选项的代码逻辑，并在遇到未支持的类型时触发 `panic` 的实现示例：  

```go
func (o *ClientOption) appendOptions(options []any) *ClientOption {
	for i := range options {
		switch v := options[i].(type) {
		case context.Context:
			o.Context = v
		case io.Reader:
			o.Body = v
		case url.Values:
			o.Values = appendValues(o.Values, v)
		case http.Header:
			for k, vals := range v {
				for _, v := range vals {
					o.Headers = append(o.Headers, k, v)
				}
			}
		case *Cookie:
			o.appendCookie(v.String())
		case *CookieSet:
			o.appendCookie(Cookie{Name: v.Name, Value: v.Value}.String())
		case ClientHook:
			o.Hooks = append(o.Hooks, v)
		case func(*http.Request):
			o.RequestHooks = sliceClearAppend(o.RequestHooks, v)
		case func(*http.Response) error:
			o.ResponseHooks = sliceClearAppend(o.ResponseHooks, v) //nolint:bodyclose
		case *ClientTrace:
			o.Trace = v
		case *ClientOption:
			o.append(v)
		case []any:
			o.appendOptions(v)
		default:
			panic(fmt.Errorf(ErrClientOptionInvalidType, v))
		}
	}

	return o
}
```

## ClientBody  

`ClientBody` 是对 `http.Request` 的 `Body` 进行了扩展，基于标准库的 `io.ReadCloser` 类型进行增强。  
新增以下功能：
- `GetContentType`：获取 `Body` 的内容类型，便于服务端协商解析。
- `GetBody`：支持在请求重定向和重试时恢复 `Body` 状态，返回 `Body` 的浅拷贝。
- `AddValue`：动态设置 `Body` 中存储的数据。
- `AddFile`：在使用 `MultipartForm` 时添加文件上传功能。根据文件类型处理：
  - 若文件类型为 `[]byte`，则直接作为文件内容。
  - 若文件类型为 `string`，则尝试打开对应路径的文件。
  - 若文件类型为 `io.Reader`，则作为读取文件。

```go
// ClientBody 定义客户端请求的 Body 接口。
type ClientBody interface {
	io.ReadCloser
	// 获取 Body 的内容类型。
	GetContentType() string
	// 获取 Body 数据的浅拷贝，用于请求重定向和重试。
	GetBody() (io.ReadCloser, error)
	// 设置 Body 存储的数据。
	AddValue(key string, val any)
	// 在使用 MultipartForm 时添加文件上传。
	//
	// 若文件类型为 []byte，直接作为内容；
	// 若文件类型为 string，则打开对应文件路径。
	AddFile(key string, name string, data any)
}
```

以下是内置的 `ClientBody` 类型及其功能：  
- `NewClientBodyDecoder`：通用 `Body` 类型，通过 `func(io.Writer, any)` 指定编码方式。  
- `NewClientBodyFile`：使用一个 `os.File` 文件作为 `Body`。  
- `NewClientBodyForm`：将 `Body` 编码为 `multipart` 格式。  
- `NewClientBodyJSON`：将 `Body` 编码为 `JSON` 格式。  
- `NewClientBodyXML`：将 `Body` 编码为 `XML` 格式。  
- `NewClientBodyProtobuf`：将 `Body` 编码为 Protobuf 格式，使用 `NewProtobufEncoder` 作为编码方法。  

## ClientHook

ClientHook 通过对http.RoundTripper包装，在RoundTrip方法发送请求中实现自定义行为。
在一个Client中可以添加有多个ClientHook



```go
type ClientHook interface {
	// When Name is not empty, it affects the Client to remove duplicate Hooks.
	Name() string
	// The Wrap method wraps the [http.RoundTripper] and returns a copy.
	Wrap(rt http.RoundTripper) http.RoundTripper
	// The RoundTrip method implements [http.RoundTripper] to send a request.
	//
	// Wrap RoundTrip to implement a custom Hook function.
	RoundTrip(req *http.Request) (*http.Response, error)
}
```

TODO


func NewClientHookCookie(jar http.CookieJar) ClientHook
func NewClientHookTimeout(timeout time.Duration) ClientHook
func NewClientHookRedirect(fn func(req *http.Request, via []*http.Request) error) ClientHook
func NewClientHookDigest(username, password string) ClientHook
func NewClientHookRetry(num int, intervals []time.Duration, status map[int]struct{}) ClientHook
func NewClientHookLogger(level LoggerLevel, slow time.Duration, params ...string) ClientHook