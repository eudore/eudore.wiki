package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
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
	Match(*Context, string, string) HandlerFunc
	HandleFunc(string, string, HandlerFunc)
}

// Server 服务启动接口
type Server interface {
	SetHandler(http.Handler)
	ListenAndServe(string) error
}

// MyConfig 使用map保存配置
type MyConfig struct {
	Data map[string]interface{}
}

// MyLogger 输出到标准输出的日志接口实现
type MyLogger struct {
	out io.Writer
}

// NewApp 函数创建一个app。
func NewApp() *App {
	app := &App{
		Config: &MyConfig{make(map[string]interface{})},
		Logger: &MyLogger{},
		Router: NewRouterRadix(),
		Server: NewServerEudore(),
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
	h := app.Router.Match(ctx,ctx.Method(), ctx.Path())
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
		ctx.WriteString("hello micro web2")
	})
	app.Run(":8080")
}
