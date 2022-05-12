# index

本文列出App对象、Context对象、所有函数功能分类，所有函数名称来源[godoc](https://godoc.org/github.com/eudore/eudore),总计37个类型208个函数。

# App属性方法树

App对象是eudore主体对象。

| 名称 | 属性类型 | 作用 |
| ------------ | ------------ | ------------ |
| App | App | 定义App对象 |
| App.Context | context.Context | App的生命周期 |
| App.Logger | Logger | 日志器 |
| App.Logger.{Debug\Info\Warning\Error\Fatal<br>\Debugf\Infof\Warningf\Errorf\Fatalf} |  | 五级日志输出 |
| App.Logger.{WithField\WithFields} |  | 设置日志Fields |
| App.Logger.{Sync\SetLevel} |  | 日志其他操作 |
| App.Config | Config | 配置 |
| App.Config.{Parse\ParseOption} |  | 配置解析 |
| App.Config.{Get\Set} |  | 配置读写 |
| App.Database | Database | |
| App.Client | Client | |
| App.Server | Server | http服务 |
| App.Server.{SetHandler\Serve\Shutdown} |  | 启动和关闭http服务 |
| App.Router | Router | 路由器 |
| App.Router.{HandleFunc\Match} RouterCore |  | 路由器核心匹配和注册路由规则 |
| App.Router.{Group\Params} |  | 操作当前路由器的注册参数 |
| App.Router.{AddHandler\AddController<br>\AddMiddleware\AddHandlerExtend} |  | 路由器注册各类对象 |
| App.Router.{Any\Get\Post\Put\Delete\Head\Patch}Func |  | 指定方法注册路由规则 |
| App.GetWarp | GetWarp | 添加Config获取类型类型转换实现 |
| App.GetWarp.Get{Bool\Int\Int64\Uint\Uint64\Float32<br>\Float64\String\Bytes\Interface\Strings} |  | 获取一个Config的值并转换成指定类型 |
| App.HandlerFuncs | HandlerFuncs | App处理每个请求的处理函数 |
| App.ContextPool | *sync.Pool | Context池 |
| App.ContextPool.{Get\Put} |  | 使用sync.Pool复用Context对象 |
| App.CancelError | error | App.Run结束的错误 |
| App.Values | []interface{} | App存储的全部全局对象 |

```
App
App.Context
App.Logger
App.Logger.{Debug\Info\Warning\Error\Fatal}{\f}
App.Logger.{WithField\WithFields}
App.Logger.{Sync\SetLevel}
App.Config
App.Config.{Parse\ParseOption}
App.Config.{Get\Set}
App.Server
App.Server.{SetHandler\Serve\Shutdown}
App.Router
App.Router.{HandleFunc\Match} RouterCore
App.Router.{Group\Params}
App.Router.{AddHandler\AddController\AddMiddleware\AddHandlerExtend}
App.Router.{Any\Get\Post\Put\Delete\Head\Patch}Func
App.Validater
App.Validater.{RegisterValidations\Validate\ValidateVar}
App.GetWarp
App.GetWarp.Get{Bool\Int\Int64\Uint\Uint64\\Float32\Float64\String\Bytes\Interface\Strings}
App.HandlerFuncs
App.ContextPool
App.ContextPool.{Get\Put}
App.CancelError
app.Values
```

# Context方法组

eudore.Context对象是一次请求的上下文，用于处理这次请求的操作，分为请求上下文数据、请求、参数、响应、日志输出五部分。

## 请求上下文数据

```
// context
Reset(http.ResponseWriter, *http.Request)
GetContext() context.Context
Request() *http.Request
Response() ResponseWriter
Value(interface{}) interface{}
SetContext(context.Context)
SetRequest(*http.Request)
SetResponse(ResponseWriter)
SetValue(interface{}, interface{})
// 处理函数
SetHandler(int, HandlerFuncs)
GetHandler() (int, HandlerFuncs)
Next()
End()
Err() error
```

## 请求信息

```
// request info
Read([]byte) (int, error)
Host() string
Method() string
Path() string
RealIP() string
RequestID() string
ContentType() string
Istls() bool
Body() []byte
Bind(interface{}) error
```

## 参数

```
// param query header cookie form
Params() *Params
GetParam(string) string
SetParam(string, string)
Querys() url.Values
GetQuery(string) string
GetHeader(string) string
SetHeader(string, string)
Cookies() []Cookie
GetCookie(string) string
SetCookie(*SetCookie)
SetCookieValue(string, string, int)
FormValue(string) string
FormValues() map[string][]string
FormFile(string) *multipart.FileHeader
FormFiles() map[string][]*multipart.FileHeader
```

## 响应

```
// response
Write([]byte) (int, error)
WriteHeader(int)
Redirect(int, string)
Push(string, *http.PushOptions) error
Render(interface{}) error
WriteString(string) error
WriteJSON(interface{}) error
WriteFile(string) error
WriteError(error)
```

## 日志输出

```
// log Logger interface
Debug(...interface{})
Info(...interface{})
Warning(...interface{})
Error(...interface{})
Fatal(...interface{})
Debugf(string, ...interface{})
Infof(string, ...interface{})
Warningf(string, ...interface{})
Errorf(string, ...interface{})
Fatalf(string, ...interface{})
WithField(string, interface{}) Logger
WithFields([]string, []interface{}) Logger
```
  
# 类型

所有定义public的类型，一共37个。

```
type App
type Client
type ClientWarp
type Config
type ConfigParseFunc
type Context
type Controller
type ControllerAutoRoute
type Cookie
type Database
type DatabaseContext
type FuncCreator
type GetWarp
type HandlerDataFunc
type HandlerExtender
type HandlerFunc
type HandlerFuncs
type Logger
type LoggerLevel
type LoggerStd
type LoggerStdConfig
type LoggerStdData
type LoggerWriter
type Params
type RequestWriterWarp
type ResponseReader
type ResponseReaderCheck
type ResponseWriter
type Router
type RouterCore
type RouterStd
type Server
type ServerListenConfig
type ServerStdConfig
type SetCookie
type Stmt
type TimeDuration
```

## 类型构造函数

下列为所有对象的构造函数，函数名称规则为: `New{类型}{名称}`，例如`NewConfigMap`。

```
func NewApp() *App
func NewClientStd(options ...interface{}) Client
func NewClientWarp(options ...interface{}) *ClientWarp
func NewConfigMap(arg interface{}) Config
func NewConfigStd(i interface{}) Config
func NewConfigParseArgs(shortsmap map[string][]string) ConfigParseFunc
func NewConfigParseEnvs(key string) ConfigParseFunc
func NewConfigParseHelp(key string) ConfigParseFunc
func NewConfigParseJSON(key string) ConfigParseFunc
func NewConfigParseWorkdir(key string) ConfigParseFunc
func NewControllerError(ctl Controller, err error) Controller
func NewDatabaseStd(config interface{}) Database
func NewFuncCreator() FuncCreator
func NewGetWarp(fn func(string) interface{}) GetWarp
func NewGetWarpWithApp(app *App) GetWarp
func NewGetWarpWithConfig(c Config) GetWarp
func NewGetWarpWithMapString(data map[string]interface{}) GetWarp
func NewGetWarpWithObject(obj interface{}) GetWarp
func NewBindWithHeader(fn HandlerDataFunc) HandlerDataFunc
func NewBindWithURL(fn HandlerDataFunc) HandlerDataFunc
func NewBinds(binds map[string]HandlerDataFunc) HandlerDataFunc
func NewRenders(fn HandlerDataFunc, renders map[string]HandlerDataFunc) HandlerDataFunc
func NewValidateField(ctx context.Context) HandlerDataFunc
func NewHandlerExtendBase() HandlerExtender
func NewHandlerExtendTree() HandlerExtender
func NewHandlerExtendWarp(base, last HandlerExtender) HandlerExtender
func NewExtendFunc(fn func()) HandlerFunc
func NewExtendFuncContextError(fn func(Context) error) HandlerFunc
func NewExtendFuncContextInterfaceError(fn interface{}) HandlerFunc
func NewExtendFuncContextRender(fn func(Context) interface{}) HandlerFunc
func NewExtendFuncContextRenderError(fn func(Context) (interface{}, error)) HandlerFunc
func NewExtendFuncEmbed(path string, f embed.FS) HandlerFunc
func NewExtendFuncError(fn func() error) HandlerFunc
func NewExtendFuncNetHTTP1(fn func(http.ResponseWriter, *http.Request)) HandlerFunc
func NewExtendFuncNetHTTP2(fn http.HandlerFunc) HandlerFunc
func NewExtendFuncRPCMap(fn func(Context, map[string]interface{}) (interface{}, error)) HandlerFunc
func NewExtendFuncRender(fn func() interface{}) HandlerFunc
func NewExtendFuncRenderError(fn func() (interface{}, error)) HandlerFunc
func NewExtendFuncString(fn func() string) HandlerFunc
func NewExtendHandlerHTTP(h handlerHTTP) HandlerFunc
func NewExtendHandlerNetHTTP(h http.Handler) HandlerFunc
func NewExtendHandlerRPC(fn interface{}) HandlerFunc
func NewExtendHandlerStringer(fn fmt.Stringer) HandlerFunc
func NewHandlerEmbedFunc(f embed.FS, dirs ...string) HandlerFunc
func NewStaticHandler(name, dir string) HandlerFunc
func NewHandlerFuncsCombine(hs1, hs2 HandlerFuncs) HandlerFuncs
func NewHandlerFuncsFilter(hs HandlerFuncs) HandlerFuncs
func NewLoggerInit() Logger
func NewLoggerNull() Logger
func NewLoggerStd(arg interface{}) Logger
func NewLoggerStdDataJSON(arg interface{}) LoggerStdData
func NewLoggerWriterFile(name string, std bool) (LoggerWriter, error)
func NewLoggerWriterRotate(name string, std bool, maxsize uint64, fn ...func(string)) (LoggerWriter, error)
func NewLoggerWriterStd() LoggerWriter
func NewParamsRoute(path string) Params
func NewResponseReaderCheckBody(str string) ResponseReaderCheck
func NewResponseReaderCheckStatus(status int) ResponseReaderCheck
func NewResponseReaderOutBody() ResponseReaderCheck
func NewResponseReaderOutHead() ResponseReaderCheck
func NewRouterStd(core RouterCore) Router
func NewRouterCoreDebug(core RouterCore) RouterCore
func NewRouterCoreHost(fn func(string) RouterCore) RouterCore
func NewRouterCoreLock(core RouterCore) RouterCore
func NewRouterCoreStd() RouterCore
func NewServerFcgi() Server
func NewServerStd(arg interface{}) Server

func NewContextBaseFunc(ctx context.Context) func() Context
func NewContextBasePool(ctx context.Context) *sync.Pool
func NewContextKey(key string) interface{}
func NewErrorCode(err error, code int) error
func NewErrorStatus(err error, status int) error
func NewPrintFunc(log Logger) func(...interface{})
```

## 处理函数扩展函数

定义处理函数扩展，将指定函数转换成HandlerFunc，函数规则：NewExtend{扩展类型}{函数类型}。

```
func NewExtendFunc(fn func()) HandlerFunc
func NewExtendFuncContextError(fn func(Context) error) HandlerFunc
func NewExtendFuncContextInterfaceError(fn interface{}) HandlerFunc
func NewExtendFuncContextRender(fn func(Context) interface{}) HandlerFunc
func NewExtendFuncContextRenderError(fn func(Context) (interface{}, error)) HandlerFunc
func NewExtendFuncEmbed(path string, f embed.FS) HandlerFunc
func NewExtendFuncError(fn func() error) HandlerFunc
func NewExtendFuncNetHTTP1(fn func(http.ResponseWriter, *http.Request)) HandlerFunc
func NewExtendFuncNetHTTP2(fn http.HandlerFunc) HandlerFunc
func NewExtendFuncRPCMap(fn func(Context, map[string]interface{}) (interface{}, error)) HandlerFunc
func NewExtendFuncRender(fn func() interface{}) HandlerFunc
func NewExtendFuncRenderError(fn func() (interface{}, error)) HandlerFunc
func NewExtendFuncString(fn func() string) HandlerFunc
func NewExtendHandlerHTTP(h handlerHTTP) HandlerFunc
func NewExtendHandlerNetHTTP(h http.Handler) HandlerFunc
func NewExtendHandlerRPC(fn interface{}) HandlerFunc
func NewExtendHandlerStringer(fn fmt.Stringer) HandlerFunc
func NewHandlerEmbedFunc(f embed.FS, dirs ...string) HandlerFunc
func NewStaticHandler(name, dir string) HandlerFunc
```

# 函数组

## Bind函数

```
func BindForm(ctx Context, i interface{}) error
func BindHeader(ctx Context, i interface{}) error
func BindJSON(ctx Context, i interface{}) error
func BindURL(ctx Context, i interface{}) error
func BindXML(ctx Context, i interface{}) error
```


## 数据Get/Set/Convert函数

```
func ConvertMap(i interface{}) map[interface{}]interface{}
func ConvertMapString(i interface{}) map[string]interface{}
func ConvertMapStringWithTags(i interface{}, tags []string) map[string]interface{}
func ConvertMapWithTags(i interface{}, tags []string) map[interface{}]interface{}
func ConvertTo(source interface{}, target interface{}) error
func ConvertToWithTags(source interface{}, target interface{}, tags []string) error
func Get(i interface{}, key string) interface{}
func GetWithTags(i interface{}, key string, tags []string, all bool) (interface{}, error)
func GetWithValue(i interface{}, key string, tags []string, all bool) (reflect.Value, error)
func Set(i interface{}, key string, val interface{}) error
func SetWithTags(i interface{}, key string, val interface{}, tags []string, all bool) error
```

## interface{}类型转换函数

```
func GetBool(i interface{}) bool
func GetBytes(i interface{}) []byte
func GetFloat32(i interface{}, nums ...float32) float32
func GetFloat64(i interface{}, nums ...float64) float64
func GetInt(i interface{}, nums ...int) int
func GetInt64(i interface{}, nums ...int64) int64
func GetString(i interface{}, strs ...string) string
func GetStrings(i interface{}) []string
func GetUint(i interface{}, nums ...uint) uint
func GetUint64(i interface{}, nums ...uint64) uint64
```

## string类型转换函数

```
func GetStringBool(str string) bool
func GetStringFloat32(str string, nums ...float32) float32
func GetStringFloat64(str string, nums ...float64) float64
func GetStringInt(str string, nums ...int) int
func GetStringInt64(str string, nums ...int64) int64
func GetStringUint(str string, nums ...uint) uint
func GetStringUint64(str string, nums ...uint64) uint64
```

## 请求处理函数

```
func HandlerEmpty(Context)
func HandlerRouter404(ctx Context)
func HandlerRouter405(ctx Context)
```

## Render函数

```
func RenderHTML(ctx Context, data interface{}) error
func RenderJSON(ctx Context, data interface{}) error
func RenderText(ctx Context, data interface{}) error
func RenderXML(ctx Context, data interface{}) error
```

## 其他函数

```
func ControllerInjectAutoRoute(controller Controller, router Router) error
func GetPanicStack(depth int) []string
func SetHandlerAliasName(i interface{}, name string)
func SetHandlerFuncName(i HandlerFunc, name string)
```
