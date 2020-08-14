package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// App 框架主体
type App struct {
	context.Context
	context.CancelFunc
	Config
	Logger
	Router
	Server
	Middlewares []MiddlewareFunc
}

// HandlerFunc 请求处理函数
type HandlerFunc func(*Context)

// MiddlewareFunc 中间件函数
type MiddlewareFunc func(HandlerFunc) HandlerFunc

// Config 保存App配置信息
type Config interface {
	Get(string) interface{}
	Set(string, interface{})
}

// Logger 日志输出接口
type Logger interface {
	Print(...interface{})
	Printf(string, ...interface{})
}

// Router 路由器接口
type Router interface {
	Match(string, string) HandlerFunc
	HandleFunc(string, string, HandlerFunc)
}

// Server 服务启动接口
type Server interface {
	SetHandler(http.Handler)
	ListenAndServe(string) error
}

// Context 请求上下文，封装请求操作，未详细实现。
type Context struct {
	*http.Request
	http.ResponseWriter
	Logger
}

// MyConfig 使用map保存配置
type MyConfig struct {
	Data map[string]interface{}
}

// MyLogger 输出到标准输出的日志接口实现
type MyLogger struct {
	out io.Writer
}

// MyRouter 基于map和遍历实现的简化路由器
type MyRouter struct {
	RoutesConst map[string]HandlerFunc
	RoutesPath  []string
	RoutesFunc  []HandlerFunc
}

// MyServer 封装http.Server
type MyServer struct {
	*http.Server
}

// NewApp 函数创建一个app。
func NewApp() *App {
	app := &App{
		Config: &MyConfig{make(map[string]interface{})},
		Logger: &MyLogger{},
		Router: &MyRouter{},
		Server: &MyServer{&http.Server{}},
	}
	app.Context, app.CancelFunc = context.WithCancel(context.Background())
	app.SetHandler(app)
	return app
}

// Run 方法启动App。
func (app *App) Run(addr string) error {
	defer app.CancelFunc()
	app.Printf("start server: %s", addr)
	return app.Server.ListenAndServe(addr)
}

// ServeHTTP 方式实现http.Hander接口，处理Http请求。
func (app *App) ServeHTTP(resp http.ResponseWriter, req *http.Request) {
	ctx := &Context{
		Request:        req,
		ResponseWriter: resp,
		Logger:         app,
	}
	// 路由匹配
	h := app.Router.Match(ctx.Method(), ctx.Path())
	// 处理中间件
	for _, i := range app.Middlewares {
		h = i(h)
	}
	// 处理请求
	h(ctx)
}

// AddMiddleware App增加一个处理中间件。
func (app *App) AddMiddleware(m ...MiddlewareFunc) {
	app.Middlewares = append(app.Middlewares, m...)
}

// Get 方法获得一项配置
func (c *MyConfig) Get(key string) interface{} {
	return c.Data[key]
}

// Set 方法设置一项配置
func (c *MyConfig) Set(key string, val interface{}) {
	c.Data[key] = val
}

// Print 方法日志输出，实现Logger接口。
func (l *MyLogger) Print(args ...interface{}) {
	if l.out == nil {
		l.out = os.Stdout
	}
	fmt.Print(time.Now().Format("2006-01-02 15:04:05 - "))
	fmt.Fprintln(l.out, args...)
}

// Printf 方法日志输出，实现Logger接口。
func (l *MyLogger) Printf(format string, args ...interface{}) {
	l.Print(fmt.Sprintf(format, args...))
}

// Match 方法匹配一个Context的请求，实现Router接口。
func (r *MyRouter) Match(method, path string) HandlerFunc {
	// 查找路由
	path = method + path
	h, ok := r.RoutesConst[path]
	if ok {
		return h
	}
	for i, p := range r.RoutesPath {
		if strings.HasPrefix(path, p) {
			return r.RoutesFunc[i]
		}
	}
	return Handle404
}

// HandleFunc 方法注册路由处理函数，实现Router接口。
func (r *MyRouter) HandleFunc(method string, path string, handle HandlerFunc) {
	if r.RoutesConst == nil {
		r.RoutesConst = make(map[string]HandlerFunc)
	}
	path = method + path
	if path[len(path)-1] == '*' {
		r.RoutesPath = append(r.RoutesPath, path[:len(path)-1])
		r.RoutesFunc = append(r.RoutesFunc, handle)
	} else {
		r.RoutesConst[path] = handle
	}
}

// Handle404 函数定义处理404响应，没有找到对应的资源。
func Handle404(ctx *Context) {
	ctx.ResponseWriter.WriteHeader(404)
	ctx.ResponseWriter.Write([]byte("404 Not Found"))
}

// SetHandler 方法设置请求处理对象。
func (srv *MyServer) SetHandler(h http.Handler) {
	srv.Handler = h
}

// ListenAndServe 方法使Server启动一个地址的监听。
func (srv *MyServer) ListenAndServe(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return srv.Server.Serve(ln)
}

// Method 方法获取请求方法。
func (ctx *Context) Method() string {
	return ctx.Request.Method
}

// Path 方法获取请求路径。
func (ctx *Context) Path() string {
	return ctx.Request.URL.Path
}

// RemoteAddr 方法获取客户端真实地址。
func (ctx *Context) RemoteAddr() string {
	xforward := ctx.Request.Header.Get("X-Forwarded-For")
	if "" == xforward {
		return strings.SplitN(ctx.Request.RemoteAddr, ":", 2)[0]
	}
	return strings.SplitN(string(xforward), ",", 2)[0]
}

// WriteString 方法实现请求上下文返回字符串。
func (ctx *Context) WriteString(s string) {
	ctx.ResponseWriter.Write([]byte(s))
}

// MiddlewareLoggerFunc 函数实现日志中间件函数。
func MiddlewareLoggerFunc(h HandlerFunc) HandlerFunc {
	return func(ctx *Context) {
		ctx.Printf("%s %s %s", ctx.RemoteAddr(), ctx.Method(), ctx.Path())
		h(ctx)
	}
}

func main() {
	app := NewApp()
	app.AddMiddleware(MiddlewareLoggerFunc)
	app.HandleFunc("GET", "/hello", func(ctx *Context) {
		ctx.WriteString("hello micro web")
	})
	app.HandleFunc("GET", "/*", func(ctx *Context) {
		ctx.WriteString("hello mi222222cro web")
	})
	app.Run(":8080")
}
