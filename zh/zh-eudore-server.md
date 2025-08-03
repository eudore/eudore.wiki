# Eudore Server

`Server` 接口实现了启动和监听 HTTP 服务的功能，其核心定义在 [server.go](https://github.com/eudore/eudore/blob/master/server.go#L24-L28)。  

内置功能包括：
- 封装 `http.Server` 和 `fcgi.Serve`
- `http.Server` 日志处理
- 内部连接监听
- 监听方法 Hook
- 基于配置支持 HTTPS 和 HTTP/2，提供无证书和双向证书模式

```go
// Server 定义用于启动 HTTP 服务的接口。
type Server interface {
	SetHandler(http.Handler)
	Serve(net.Listener) error
	Shutdown(ctx context.Context) error
}
```

**Server** 接口包含以下方法：
- `SetHandler`  
  设置 `Server` 使用的 `http.Handler` 实例。
- `Serve`  
  阻塞运行并监听指定的 `net.Listener`，处理所有新建连接。
- `Shutdown`  
  优雅关闭当前 `Server`，释放所有关联的 `net.Listener` 和连接资源。

## NewServer

```go
func NewServer(config *ServerConfig) Server {
	if config == nil {
		config = &ServerConfig{}
	}
	srv := &serverStd{
		Server: &http.Server{
			Handler:           config.Handler,
			ReadTimeout:       GetAnyDefault(time.Duration(config.ReadTimeout), DefaultServerReadTimeout),
			ReadHeaderTimeout: GetAnyDefault(time.Duration(config.ReadHeaderTimeout), DefaultServerReadHeaderTimeout),
			WriteTimeout:      GetAnyDefault(time.Duration(config.WriteTimeout), DefaultServerWriteTimeout),
			IdleTimeout:       GetAnyDefault(time.Duration(config.IdleTimeout), DefaultServerIdleTimeout),
			MaxHeaderBytes:    config.MaxHeaderBytes,
			ErrorLog:          config.ErrorLog,
			BaseContext:       config.BaseContext,
			ConnContext:       config.ConnContext,
		},
	}
	return srv
}
```

`NewServer` 对 [net/http.Server] 进行了封装，使其实现 **Server** 接口。

### Mount

```go
func (srv *serverStd) Mount(ctx context.Context) {
	if srv.Handler == nil {
		for _, key := range [...]any{ContextKeyHTTPHandler, ContextKeyApp} {
			h, ok := ctx.Value(key).(http.Handler)
			if ok {
				srv.SetHandler(h)
				break
			}
		}
	}

	if srv.ErrorLog == nil {
		// 捕获 net/http.Server 的错误日志输出。
		for _, key := range [...]any{ContextKeyApp, ContextKeyLogger} {
			logger, ok := ctx.Value(key).(Logger)
			if ok {
				out := &serverLogger{
					Logger:  logger,
					Counter: &srv.Counter,
				}
				srv.ErrorLog = log.New(out, "", 0)
				break
			}
		}
	}
}
// Unmount method waits for [DefaulerServerShutdownWait] to use
// [http.Server.Shutdown] to shut down [Server] listening.
func (srv *serverStd) Unmount(context.Context) {
	ctx, cancel := context.WithTimeout(context.Background(),
		DefaultServerShutdownWait,
	)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
```

`Mount/Unmount` 方法是 `*eudore.App` 实现的生命周期管理功能。  

在 `serverStd.Mount` 方法中，如果未设置 `Handler`，则环境上下文会自动获取 [http.Handler]，从而实现自动化的 [http.Handler] 获取机制，同时避免与 `*eudore.App` 的耦合。  
若未设置 `http.Server.ErrorLog`，则使用自定义的 `log.Logger` 接收 `http.Server` 的日志输出，通过 `serverLogger` 适配将日志转换为 `eudore.Logger` 处理，从而实现统一的日志输出格式。  
在 `serverStd.Unmount` 方法中，调用 `http.Server.Shutdown` 方法关闭当前端口的监听和连接。  

> [!TIP]
> 全局变量 `DefaultServerShutdownWait` 表示关闭连接时的超时时间。在调用 `Unmount` 方法时，会阻塞当前操作，  
  等待所有请求处理完成后再关闭连接，可能会影响服务的关闭时间。
> 正常的请求和编码逻辑不会触发 `http.Server` 的日志输出，但通过 `serverLogger` 输出的日志级别为 `LoggerError`。  
  如果这些日志影响了日志统计，可以复制并修改 `serverLogger`，或者设置自定义的 `http.Server.ErrorLog`，以调整 `http.Server` 的日志输出方式。

### ServeConn

```go
func (srv *serverStd) ServeConn(conn net.Conn) {
	srv.Mutex.Lock()
	if srv.listener.Ch == nil {
		srv.listener.Ch = make(chan net.Conn)
		srv.Ports = append(srv.Ports, srv.listener.Addr().String())
		go func() {
			_ = srv.Server.Serve(&srv.listener)
		}()
	}
	srv.Mutex.Unlock()
	srv.listener.Ch <- conn
}

type internalListener struct {
	Ch    chan net.Conn
	close bool
}

func (ln *internalListener) Accept() (net.Conn, error) {
	for conn := range ln.Ch {
		if conn != nil {
			return conn, nil
		}
	}
	return nil, http.ErrServerClosed
}
```

`ServeConn` 方法处理单个 `net.Conn` 连接。  
通过 `internalListener` 实现 `net.Listener` 接口，依次调用 `serverStd.ServeConn` -> `internalListener.Accept` -> `http.Server.Serve`，将 `net.Conn` 传递给 `http.Server` 进行处理。

> [!NOTE]
> `ServeConn` 方法主要用于单元测试中处理内部连接，避免依赖监听端口，可参考 [Client]。

## Fcgi Server

```go
func NewServerFcgi() Server {
	return &serverFcgi{}
}

func (srv *serverFcgi) Serve(ln net.Listener) error {
	srv.Lock()
	srv.listeners = append(srv.listeners, ln)
	srv.Unlock()
	return fcgi.Serve(ln, srv.Handler)
}
```

`NewServerFcgi` 封装了 [net/http/fcgi]，用于创建支持 FastCGI 协议的 **Server**。  

我们可以通过以下方式创建一个 CGI 服务并监听端口，同时实现 HTTP 和 CGI 协议的并行运行。  
示例：
```go
srv := NewServerFcgi()
go srv.Serve(ln)
app.SetValue(eudore.NewContextKey("fastcgi"), srv)
```

## H2C Server

标准库默认不支持 h2c 模式（HTTP/2 Cleartext），对于非 HTTPS 的 HTTP/2，我们可以通过使用扩展库 h2c 来启用。  

h2c 通过包装 `http.Handler` 实现 h2c 模式。我们只需通过 `server` 和 `SetHandler` 修改默认的 `Handler` 为 `h2c.NewHandler(app, &http2.Server{})`，即可启用 h2c 模式。  

另一方面，h2c 客户端默认也不支持，需要修改默认的 `http.RoundTripper`实现，使用禁用 TLS 的 `http2.Transport`。  

当 `http2.Transport` 启用 TLS 时为 HTTP/2 模式，而在禁用 TLS 时为 h2c 模式。然而，由于 h2c 模式无法区分普通 HTTP 和 h2c 请求（它们同为 HTTP 协议，但传输编码不同），以下封装独立处理 h2c 模式以便更好地支持。  

```go
import (
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)
func main() {
	app := eudore.NewApp()
	app.SetHandler(h2c.NewHandler(app, &http2.Server{}))
	app.SetValue(app.NewClient(NewClientTransportH2C()))

	app.Listen(":8088")
	app.Get("h2c://127.0.0.1:8088/page?size=1&size=2")
	app.Run()
}


type clientHookH2C struct {
	H2  http.RoundTripper
	H2C http.RoundTripper
}

func NewClientTransportH2C() http.RoundTripper {
	return &clientHookH2C{
		H2: http.DefaultTransport,
		H2C: &http2.Transport{
			AllowHTTP: true, // 明确允许 h2c
			DialTLS: func(network, addr string, cfg *tls.Config) (net.Conn, error) {
				// 禁用 TLS，直接使用明文连接
				return net.Dial(network, addr)
			},
		},
	}
}

func (t *clientHookH2C) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme == "h2c" {
		req.URL.Scheme = "http"
		return t.H2C.RoundTrip(req)
	}
	return t.H2.RoundTrip(req)
}
```

## H3 Server

目前，Go 标准库尚不支持 HTTP/3 协议，可通过第三方库 [`github.com/quic-go/quic-go/http3`](https://github.com/quic-go/quic-go) 启用 HTTP/3 Server。  

由于 HTTP/3 使用 UDP 协议进行监听，并依赖 TLS 证书，**Server** 接口无法直接适配 HTTP/3，因此需独立处理 HTTP/3 Server 的 `http.Handler`。  

### 示例与参考  
完整示例代码请参考：[serverHttp3](https://github.com/eudore/eudore/tree/e8c1fd0a0563cdc0e5e40ca732e5f268eed33bc2/_example/serverHttp3.go)。  

### HTTP/3 握手流程  
1. 客户端通过 HTTP/1 或 HTTP/2 建立初始连接并发送请求。
2. 服务端通过 `HeaderAltSvc` 响应，告知客户端支持 HTTP/3 的端口和版本信息。
3. 客户端根据 `HeaderAltSvc` 的记录，在下次请求时尝试直接通过 HTTP/3 建立连接并完成协议切换。

> [!WARNING]
> HTTP/3 协议内置 TLS 支持，因此需要提供有效的 TLS 证书。如果未配置有效证书，浏览器可能拒绝连接。  

## Custom Server

可以自行实现一个简单的 HTTP 服务处理器，兼容 `net/http`，并以 `http.Handler` 作为请求处理接口。

> [!WARNING]
> 自定义实现仅供学习使用，可能存在兼容性问题，不建议用于生产环境。

完整示例参考：[otherHttpServer2](https://github.com/eudore/eudore/tree/e8c1fd0a0563cdc0e5e40ca732e5f268eed33bc2/_example/otherHttpServer2.go)

## ServerListenConfig

`ServerListenConfig` 定义了监听端口时的相关配置，用于将 `net.Listener` 和 `[Server]` 的功能分离。  

- **Addr**：定义监听地址，默认值为 `:80` 或 `:443`。
- **HTTPS**：定义是否启用 HTTPS。如果未提供 TLS 证书，将自动生成私有自签名证书。
- **HTTP2**：定义是否启用 HTTP/2，通过设置 TLS 扩展来决定是否启用 HTTP/2。
- **Mutual**：定义是否启用双向 TLS。
- **Certfile / Keyfile / Trustfile**：指定证书、私钥和信任证书的文件路径。
- **Certificate**：保存监听后生成的证书对象。

监听 TCP 端口时使用全局变量 `DefaultServerListen`，而不直接调用 `net.Listen`，以便支持通过 Hook 自定义监听方法，实现热重启功能。

```go
// ServerListenConfig defines a common port listening configuration.
type ServerListenConfig struct {
	Addr        string            `alias:"addr" json:"addr" yaml:"addr"`
	HTTPS       bool              `alias:"https" json:"https" yaml:"https"`
	HTTP2       bool              `alias:"http2" json:"http2" yaml:"http2"`
	Mutual      bool              `alias:"mutual" json:"mutual" yaml:"mutual"`
	Certfile    string            `alias:"certfile" json:"certfile" yaml:"certfile"`
	Keyfile     string            `alias:"keyfile" json:"keyfile" yaml:"keyfile"`
	Trustfile   string            `alias:"trustfile" json:"trustfile" yaml:"trustfile"`
	Certificate *x509.Certificate `alias:"certificate" json:"certificate" yaml:"certificate"`
}

func (slc *ServerListenConfig) Listen() (net.Listener, error) {
	// set default port
	if slc.Addr == "" {
		if slc.HTTPS {
			slc.Addr = ":443"
		} else {
			slc.Addr = ":80"
		}
	}
	if !slc.HTTPS {
		return DefaultServerListen("tcp", slc.Addr)
	}

	// set tls
	config := &tls.Config{
		NextProtos:   []string{"http/1.1"},
		Certificates: make([]tls.Certificate, 1),
	}
	if slc.HTTP2 {
		config.NextProtos = []string{"h2"}
	}

	cert, ca, err := loadCertificate(slc.Certfile, slc.Keyfile)
	if err != nil {
		return nil, err
	}
	config.Certificates[0], slc.Certificate = cert, ca

	// set mutual tls
	if slc.Mutual {
		data, err := os.ReadFile(slc.Trustfile)
		if err != nil {
			return nil, err
		}
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(data)
		config.ClientCAs = pool
		config.ClientAuth = tls.RequireAndVerifyClientCert
	}

	ln, err := DefaultServerListen("tcp", slc.Addr)
	if err != nil {
		return nil, err
	}
	return tls.NewListener(ln, config), nil
}
```