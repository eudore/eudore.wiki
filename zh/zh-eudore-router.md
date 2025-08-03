# Eudore Router

Router接口实现路由注册和匹配功能，本部内容主要定义在 [router.go](https://github.com/eudore/eudore/blob/master/router.go#L25-L95)。

内置实现这些功能：
- 组路由
- 注册处理函数和控制器
- 局部作用域/全局作用域添加中间件和函数扩展
- 显示注册路由Debug信息和全部路由规则信息
- 高性能Radix(`httprouter`性能的70%-90%，使用更少的内存)
- 低代码复杂度(`NewRouterCoreMux`支持5级优先级 一处代码复杂度19不满足)
- 支持路由路径参数（如当前匹配规则）。
- 支持变量和通配符匹配。
- 支持变量和通配符使用正则和自定义函数校验。
- 匹配优先级：`常量 > 变量校验 > 变量 > 通配符校验 > 通配符`。
- 方法优先级：`指定方法 > Any 方法`（指定方法覆盖 `Any` 方法，反之不成立）。
- 基于 `Host` 的路由规则匹配，支持使用通配符（`RouterCoreHost` 实现）。

接口定义：
```go
type Router interface {
	RouterCore
	Group(path string) Router
	Params() *Params
	AddHandler(method string, path string, fn ...any) error
	AddController(ctls ...Controller) error
	AddMiddleware(fn ...any) error
	AddHandlerExtend(fn ...any) error
	AnyFunc(path string, fn ...any)
	GetFunc(path string, fn ...any)
	PostFunc(path string, fn ...any)
	PutFunc(path string, fn ...any)
	DeleteFunc(path string, fn ...any)
	HeadFunc(path string, fn ...any)
	PatchFunc(path string, fn ...any)
}

type RouterCore interface {
	HandleFunc(method string, path string, fn []HandlerFunc)
	Match(method string, path string, params *Params) []HandlerFunc
}
```

**Router** 接口由两部分组成：
- **RouterCore**：负责路由注册与匹配的核心逻辑，分离实现算法，具体参考文档：[eudore Radix][eudore-radix]。
  - `HandleFunc`：用于注册某方法路径的请求处理函数。
  - `Match`：根据方法和路径匹配请求，并返回相应处理函数。
- **Router**：在 `RouterCore` 的基础上封装，对外提供更高层的使用方法，包括路由组、参数设置、控制器、中间件和处理函数扩展的管理。
  - `Group`：提供组路由。
  - `Params`：允许直接读写当前路由组的参数配置。
  - `AddHandler`：注册路由规则。
  - `AddController`：添加控制器。
  - `AddMiddleware`：添加中间件。
  - `AddHandlerExtend`：添加转换处理对象的扩展函数。
  - `AnyFunc`：等方法封装调用 `AddHandler`，简化路由注册的操作。
- **HandlerExtender** 转换处理函数成 `HandlerFuncs`。
- **Controller** 自定义控制器注册行为。

> [!WARNING]
> 不要直接调用 `RouterCore` 的方法注册路由，建议使用 `Router` 提供的封装方法（如 `AddHandler` 等）。
> 可以使用 `r.HandleFunc(method, path, r.Match(method, path, new(eudore.Params)))` 复制一个路由的处理函数。


## NewRouter

`NewRouter` 方法用于创建一个默认内置实现的 `Router` 实例。
- 如果未指定 `RouterCore`，将默认使用 `NewRouterCoreMux` 作为核心路由实现。
- 复制 `DefaultRouterAllMethod`，用于定义允许的所有 HTTP 方法，并在注册路由时进行校验。
- 使用 `DefaultHandlerExtender` 作为函数扩展的默认创建器，处理路由绑定的函数。
- 默认使用 `DefaultLoggerNull` 作为日志输出接口，后续在 `Mount` 时可替换为实际的日志实现。
- 默认采用 `DefaultRouterLoggerKind` 日志输出类型，在 `Group` 方法中可以为新组路由修改该类型。

```go
type routerStd struct {
	RouterCore      `alias:"routercore"`
	HandlerExtender `alias:"handlerextender"`
	Middlewares     *middlewareTree `alias:"middlewares"`
	GroupParams     Params          `alias:"params"`
	Logger          Logger          `alias:"logger"`
	LoggerKind      int             `alias:"loggerkind"`
	MethodAll       []string        `alias:"methodall"`
	Meta            *MetadataRouter `alias:"meta"`
}

// NewRouter method uses a [RouterCore] to create a [Router] object,
// [NewRouterCoreMux] is used by default.
func NewRouter(core RouterCore) Router {
	if core == nil {
		core = NewRouterCoreMux()
	}

	all := append([]string{}, DefaultRouterAllMethod...)
	return &routerStd{
		RouterCore: core,
		HandlerExtender: NewHandlerExtenderWrap(
			NewHandlerExtenderTree(), DefaultHandlerExtender,
		),
		Middlewares: &middlewareTree{},
		GroupParams: Params{ParamRoute, ""},
		Logger:      DefaultLoggerNull,
		LoggerKind:  getRouterLoggerKind(0, DefaultRouterLoggerKind),
		MethodAll:   all,
		Meta: &MetadataRouter{
			Name:      "eudore.routerStd",
			AllMethod: all,
		},
	}
}
```

## Group

`Group` 方法用于创建一个独立的子路由器实例。

与 `NewRouter` 类似，`Group` 会从父级路由器中复制或继承相关配置，并允许在子路由中进行修改。
这种设计确保了子路由的独立性，避免修改子路由时对父级路由产生影响。具体行为如下：
- **GroupParams**：深复制父级参数。
- **Middlewares**：深复制父级中间件树。
- **HandlerExtender**：继承父级的扩展处理逻辑。
- **LoggerKind**：继承父级日志类型，并允许在 `Group` 方法时进行修改。

```go
func (r *routerStd) Group(path string) Router {
	params := NewParamsRoute(path)
	kind := params.Get(ParamLoggerKind)
	if kind != "" {
		params.Del(ParamLoggerKind)
	}

	// Copy the data and build a new router
	return &routerStd{
		RouterCore: r.RouterCore,
		HandlerExtender: NewHandlerExtenderWrap(
			NewHandlerExtenderTree(), r.HandlerExtender,
		),
		Middlewares: r.Middlewares.clone(),
		Logger:      r.Logger,
		LoggerKind:  getRouterLoggerKind(r.LoggerKind, kind),
		MethodAll:   r.MethodAll,
		GroupParams: combineParams(r.GroupParams.Clone(), params),
		Meta:        r.Meta,
	}
}
```

`Router` 使用了独立的日志过滤配置，通过修改 `LoggerKind` 属性设置路由器的日志输出类型：
- `all` 输出全部日志。
- `handler` 路由注册日志。
- `controller` 控制器注册日志。
- `middleware` 中间件注册日志。
- `extend` 扩展函数注册日志。
- `metadata` 保存路由规则数据。
- `error` 输出错误信息。
- `~kind` 移除以上某类日志。
- `kind|kind` 同时启用以上多种日志类型（使用 `|` 分隔）。

```go
var routerLoggerKinds = [...]string{
	"handler", "controller", "middleware", "extend", "error", "metadata",
}
```

## AddHandler

`AddHandler` 方法用于添加新路由，支持注册 `DefaultRouterAllMethod`、`ANY`、`404 NOTFOUND`、`405 METHODNOTALLOWED`。
- 对于常用的 `GET`、`POST`、`PUT`、`DELETE`、`HEAD`、`PATCH` 六种 HTTP 方法，提供了便捷的封装方法。
- 对于其他标准或非标准的 HTTP 方法，可以直接使用 `AddHandler` 方法进行添加，满足灵活性需求。

实现逻辑：
1. **方法封装**  
  `AddHandler` 和其他如 `GetFunc`、`PostFunc` 等方法都最终调用了私有方法 `addHandler`。  
  大写的 `AddHandler` 额外封装了一层调用，用于确保输出日志的深度（`depth`）一致性。

2. **错误恢复**  
  使用 `defer recover` 捕获 `RouterCore` 中的潜在错误。  
  例如，当 `NewRouterCoreMux` 无法创建校验函数时，会产生 `panic`，此处进行捕获和日志记录。

3. **处理函数转换**  
  调用 `newHandlerFuncs` 方法，将 `any` 类型的参数转换为 `HandlerFuncs`，完成任意处理类型的自动转换。

4. **调试支持**  
  当方法为 `TEST` 时，使用[Logger]输出调试信息，包括路径切割、当前路由参数、处理函数和中间件函数，便于分析路由注册行为。

5. **中间件绑定**  
  根据当前路径匹配到的中间件会自动追加到处理函数列表中，确保请求处理时能够按配置顺序执行中间件和业务逻辑。

6. **多方法支持**  
  对于传入的多个 HTTP 方法（以 `,` 分隔）。例如 `"GET,POST"`，并分别调用 `RouterCore.HandleFunc` 注册路由。  
  如果某个方法无效，生成对应错误日志，便于开发者调试。

方法实现：
```go
func (r *routerStd) AddHandler(method, path string, hs ...any) error {
	return r.addHandler(strings.ToUpper(method), path, hs...)
}

var formatRouterTestInfo = "test handlers params is %s, " +
	"split path to: ['%s'], " +
	"match middlewares is: %v, " +
	"register handlers is: %v."

func (r *routerStd) addHandler(method, path string, hs ...any) (err error) {
	defer func() {
		// 捕获路由注册中的 panic 错误
		if rerr := recover(); rerr != nil {
			err = fmt.Errorf(ErrRouterAddHandlerRecover, method, path, rerr)
			r.getLoggerError(err, 0).WithField(ParamDepth, DefaultLoggerDepthKindStack).Error(err)
		}
	}()

	// 合并路由组参数并解析路径
	params := combineParams(r.GroupParams.Clone(), NewParamsRoute(path))
	path = params.Get(ParamRoute)
	fullpath := params.String()

	// 转换处理函数
	handlers, err := r.newHandlerFuncs(path, hs, depth+1)
	if err != nil {
		return err
	}

	// 如果是 TEST 方法，输出调试信息
	if method == "TEST" {
		r.getLogger(routerLoggerHandler, depth).Debugf(
			formatRouterTestInfo,
			params.String(), strings.Join(getSplitPath(path), "', '"),
			r.Middlewares.Lookup(path), handlers,
		)
		return nil
	}

	// 日志记录
	r.getLogger(routerLoggerHandler, depth).Info("register handler:", method, strings.TrimPrefix(params.String(), "route="), handlers)

	// 附加中间件到处理函数列表
	if handlers != nil {
		handlers = NewHandlerFuncsCombine(r.Middlewares.Lookup(path), handlers)
	}

	// 处理多个方法
	var errs mulitError
	for _, m := range strings.Split(method, ",") {
		m = strings.TrimSpace(m)
		if checkMethod(r.MethodAll, m) {
			// 注册路由到核心路由器
			r.RouterCore.HandleFunc(m, fullpath, handlers)

			// 更新路由元数据
			if r.getLogger(routerLoggerMetadata, 0) != DefaultLoggerNull {
				addMetadataRouter(r.Meta, m, fullpath, handlers)
			}
		} else {
			// 无效方法处理
			err := fmt.Errorf(ErrRouterAddHandlerMethodInvalid, m, fullpath)
			errs.Handle(err)
			r.getLoggerError(err, depth).Error(err)
		}
	}

	if errs.errs != nil {
		return &errs
	}
	return nil
}
```

## AddController

`AddController` 方法的主要功能是在控制器注入过程中，提供日志记录和错误输出，便于监控和调试。

调用 `Controller.Inject` 方法时，将控制器实例和当前路由器作为参数传入。在 `Inject` 方法内部，完成控制器自定义的路由修改和注册操作。

```go
func (r *routerStd) AddController(controllers ...Controller) error {
	var errs mulitError
	for _, controller := range controllers {
		// 获取控制器名称
		name := getControllerPathName(controller)
		route := strings.TrimPrefix(r.GroupParams.String(), "route=")
		log := r.getLogger(routerLoggerController, 1)

		// 输出日志信息
		if route != "" {
			log.Info("register controller:", route, name)
		} else {
			log.Info("register controller:", name)
		}

		// 调用 Inject 方法进行控制器注入
		err := controller.Inject(controller, r)
		if err != nil {
			err = fmt.Errorf(ErrRouterAddController, name, err)
			errs.Handle(err)
			r.getLoggerError(err, 1).Error(err)
		}
	}

	// 如果有错误，返回错误集合
	if errs.errs != nil {
		return &errs
	}
	return nil
}
```

例如，在 `ControllerAutoType.Inject` 方法中，额外添加了一些扩展函数。通过 `Inject` 方法，可以灵活地执行任意路由器操作。

```go
func (ctl ControllerAutoType[T]) Inject(controller Controller, router Router) error {
	router = router.Group(fmt.Sprintf(" %s=~extend", ParamLoggerKind))
	_ = router.AddHandlerExtend(
		NewHandlerFuncContextType[*T],
		NewHandlerFuncContextTypeAny[*T],
		NewHandlerFuncContextTypeError[*T],
		NewHandlerFuncContextTypeAnyError[*T],
		NewHandlerFuncContextType[[]T],
		NewHandlerFuncContextTypeAny[[]T],
		NewHandlerFuncContextTypeError[[]T],
		NewHandlerFuncContextTypeAnyError[[]T],
	)
	return ControllerInjectAutoRoute(controller, router)
}
```
 
## AddMiddleware

`AddMiddleware` 用于给路由器添加多个中间件函数。

以下是其主要功能和行为描述：
1. **路径参数支持**  
  如果传入的参数列表中，第一个参数是字符串类型，则该字符串会被视为中间件的注册路径。  
  该路径会与当前路由组的路径（`GroupParams` 的 `route` 值）组合，作为中间件的完整路径。

2. **处理函数转换**  
  使用 `HandlerExtender` 将中间件对象转换为 `HandlerFunc`，完整任意处理类型类型的自动转换。

3. **中间件注册**  
  将处理后的中间件注册到中间件树（`Middlewares`）中，同时调用 `RouterCore.HandleFunc` 传递中间件信息(无实际作用)。

4. **日志输出**  
  在注册过程中，会打印日志以提示注册的路径和中间件列表。如果路径为空，仅输出中间件信息。

代码实现：

```go
func (r *routerStd) AddMiddleware(hs ...any) error {
	// 处理注册路径
	path := r.GroupParams.Get("route")
	if len(hs) > 1 {
		route, ok := hs[0].(string)
		if ok {
			path += route
			hs = hs[1:]
		}
	}
	if len(hs) == 0 {
		return nil
	}

	depth := getRouterDepthWithFunc(1, 4, "(*App).AddMiddleware")
	handlers, err := r.newHandlerFuncs(path, hs, depth+1)
	if err != nil {
		return err
	}

	// 注册中间件
	r.Middlewares.Insert(path, handlers)
	r.RouterCore.HandleFunc("Middlewares", path, handlers)

	// 日志输出
	log := r.getLogger(routerLoggerMiddleware, depth)
	if path != "" {
		log.Info("register middleware:", path, handlers)
	} else {
		log.Info("register middleware:", handlers)
	}
	return nil
}
```

中间件会添加到中间件树中，并与指定路径绑定。  
只有当注册路径前缀与当前请求的路由路径匹配时，该中间件才会生效并被使用。


可以通过以下多种方式查看路由注册后的处理函数，检查中间件的使用和执行顺序：

- **`AddHandler("TEST", , )`**  
  直接使用 `TEST` 方法输出调试信息，查看中间件的匹配情况。

- **`Router.Metadata()`**  
  路由器实现了 `Metadata` 方法，可以从元数据中获取全部路由注册信息。结合 `middleware.NewMetadataFunc` 使用，可以方便地返回路由元数据。

- **`Context.GetHandlers`**  
  在请求上下文中调用 `GetHandlers` 方法，可以获取当前请求对应的所有处理函数。  
  *注意*：不要在全局中间件中直接读取处理函数，否则可能导致不准确的结果。

以下是一个中间件注册和使用的示例，以及对应的日志输出：

```go
app := eudore.NewApp()
app.AddMiddleware("global", eudore.HandlerEmpty)
app.AddMiddleware("/api/", eudore.HandlerRouter403)
app.AddMiddleware(eudore.HandlerRouter404)
app.Group("/api").AddHandler("TEST", "", eudore.HandlerEmpty)
app.Group("/api").AddHandler("TEST", "/", eudore.HandlerEmpty)
```

日志输出：
```log
{"time":"none","level":"INFO","message":"register app global middleware: [github.com/eudore/eudore.HandlerEmpty]"}
{"time":"none","level":"INFO","message":"register middleware: /api/ [github.com/eudore/eudore.HandlerRouter403]"}
{"time":"none","level":"INFO","message":"register middleware: [github.com/eudore/eudore.HandlerRouter404]"}
{"time":"none","level":"DEBUG","message":"test handlers params is route=/api, split path to: ['/api'], match middlewares is: [...HandlerRouter404], register handlers is: [...HandlerEmpty]."}
{"time":"none","level":"DEBUG","message":"test handlers params is route=/api/, split path to: ['/api/'], match middlewares is: [...HandlerRouter403 ...HandlerRouter404], register handlers is: [...HandlerEmpty]."}
```

日志说明：

1. **全局中间件**（第一行日志）  
  注册路径为"global"，仅输出全局中间件信息，没有进入 `Router`。  
  全局中间件参考: [eudore App][eudore-app]。

2. **路径中间件**（第二行日志）  
  注册了 `/api/` 的中间件，日志中包含了路径和中间件的详细信息。

3. **无路径中间件**（第三行日志）  
  注册了无路径要求的中间件，仅输出中间件的函数信息。

4. **匹配测试 `/api`**（第四行日志）  
  注册路径 `/api` 的 `HandlerEmpty`，通过调试信息可以看到，仅匹配了无路径要求的 `HandlerRouter404`。

5. **匹配测试 `/api/`**（第五行日志）  
  注册路径 `/api/` 的 `HandlerEmpty`，通过调试信息可以看到，匹配了 `HandlerRouter403` 和 `HandlerRouter404` 两个中间件。  
  多个中间件是按照调用 `AddMiddleware` 方法的先后顺序排列，不按照路径排列。

注意事项：

- 中间件的基于路径匹配决定了它在实际路由处理时是否生效。
- 中间件按照注册顺序排序，不按照路径顺序。
- 中间件的注册路径，在当前 `Router.Group` 路径之下。

> [!NOTE]
> 注册中间件名称只是随意选择的几个函数，输出的日志进行了精简。

## AddHandlerExtend

AddHandlerExtend 方法给当前Router添加扩展函数。

与AddMiddleware相同，第一个字符串类型参数作为添加扩展函数的路径。

`AddHandlerExtend` 方法只是调用 `HandlerExtender.RegisterExtender` 方法处理添加的处理函数，然后输出错误消息；
所有扩展函数添加到了当前 `Group` 的 `NewHandlerExtenderTree` 内，转换请求处理函数。

```golang
func (r *routerStd) AddHandlerExtend(handlers ...any) error {
	if len(handlers) == 0 {
		return nil
	}

	path := r.GroupParams.Get("route")
	if len(handlers) > 1 {
		route, ok := handlers[0].(string)
		if ok {
			path += route
			handlers = handlers[1:]
		}
	}

	var errs mulitError
	for _, handler := range handlers {
		err := r.HandlerExtender.RegisterExtender(path, handler)
		if err != nil {
			err = fmt.Errorf(ErrRouterAddHandlerExtender, path, err)
			errs.Handle(err)
			r.getLoggerError(err, 1).Error(err)
		} else {
			v := reflect.ValueOf(handler)
			if v.Kind() == reflect.Func {
				name := runtime.FuncForPC(v.Pointer()).Name()
				r.getLogger(routerLoggerExtend, 1).Info("register extend:",
					name, v.Type().In(0).String(),
				)
			}
		}
	}
	if errs.errs != nil {
		return &errs
	}
	return nil
}
```

## NewRouterCoreHost

**NewRouterCoreHost** 是一个专为 **Host** 匹配场景设计的 `RouterCore`，支持通过路径参数 `route-host` 匹配请求的 **Host** 后再匹配路径 (**Path**)。

```go
type routerCoreHost struct {
	RouterCore
	patterns routerHostNode
}
func NewRouterCoreHost(core RouterCore) RouterCore {
	if core == nil {
		core = NewRouterCoreMux()
	}
	return &routerCoreHost{RouterCore: core}
}
```

`routerHostNode` 类型是一个支持通配符 `*` 匹配的简化 Radix 树，用于实现 **HostPattern** 的注册和请求 **Host** 的匹配。

其实现方法是将 `HostPattern` 添加到注册路径中。匹配时，先通过 **Host** 找到对应的 `HostPattern`，然后使用 `HostPattern+Path` 进行路由规则匹配。

通过将普通路径直接注册为 `Path`，而 **Host** 路由注册为 `HostPattern+Path`，所有路径都集中在同一个 `RouterCore` 内部。
这样不仅便于统一处理 404 405 情况，还能简化 `RouterCore` 的初始化过程。

### HandleFunc 方法

`HandleFunc` 方法实现了注册带有 `route-host` 的路由规则。
如果路径参数包含 `route-host`，则在 `patterns` 中记录该模式，同时将注册路径改为 `route-host` + `Path`。

```go
func (r *routerCoreHost) HandleFunc(m string, path string, hs []HandlerFunc) {
	host := NewParamsRoute(path).Get(ParamRouteHost)
	if host == "" {
		r.RouterCore.HandleFunc(m, path, hs)
		return
	}

	// 多Host支持
	for _, h := range strings.Split(host, ",") {
		pattern := strings.TrimPrefix(h, "*")
		r.patterns.insert(h, pattern)
		r.RouterCore.HandleFunc(m, fmt.Sprintf("{%s}%s", pattern, path), hs)
	}
}
```

> [!WARNING]
> **注意**：路径在添加花括号后，使用路径块切割方式处理，避免域名中的 `*` 等字符对 `Path` 进行误切割。

### Match 方法

`Match` 方法实现了 **Host** 的路由匹配。由于 `Match` 方法无法直接获取 **Host** 值，因此统一返回 `r.HandleHTTP` 方法，
并在 `HandlerFunc` 中获取 **Host** 值，进行路由匹配并设置处理函数。

在 `HandleHTTP` 方法中，通过 **Host** 匹配对应的 `HostPattern`，若存在 `pattern` 则将其加入到路径 (**Path**) 前，确保与 `HandleFunc` 注册时一致。
若没有匹配到模式，则直接匹配路径，因为注册路由时未添加 `route-host`。

匹配成功后，由于返回的路由参数 `route` 包含 `route-host` 前缀，因此需修正 `route` 值，去除 `route-host` 前缀。

```go
func (r *routerCoreHost) Match(string, string, *Params) []HandlerFunc {
	return []HandlerFunc{r.HandleHTTP}
}

func (r *routerCoreHost) HandleHTTP(ctx Context) {
	path := ctx.Path()
	// 根据 Host 查找对应的 pattern
	pattern := r.patterns.lookNode(ctx.Host())
	if pattern != "" {
		path = pattern + path
	}

	params := ctx.Params()
	ctx.SetHandlers(-1, r.RouterCore.Match(ctx.Method(), path, params))
	// 移除前缀
	params.Set(ParamRoute, (*params)[1][len(pattern):])
	ctx.Next()
}
```

### Debug 调试

以下实现了一个 `routerCoreDebug`，通过封装 `HandleFunc` 和 `Match` 方法，
当 `routerCoreHost` 为路径添加 `route-host` 前缀后再次调用此 `RouterCore`，可以捕获实际的路径。

由于 `TEST` 方法路由和 `Metadata()` 在 `Router` 中记录的是原始请求路径，无法捕获 `routerCoreHost` 修改后的路径，
因此需要通过实现 `RouterCore` 接口的方法，读取实际路径来调试。

```go
type routerCoreDebug struct {
	eudore.RouterCore
}

func NewRouterCoreDebug() eudore.RouterCore {
	return &routerCoreDebug{eudore.NewRouterCoreMux()}
}

func (r *routerCoreDebug) HandleFunc(m string, path string, hs []eudore.HandlerFunc) {
	fmt.Println(m, path)
	r.RouterCore.HandleFunc(m, path, hs)
}

func (r *routerCoreDebug) Match(m string, path string, params *eudore.Params) []eudore.HandlerFunc {
	fmt.Println(m, path)
	return r.RouterCore.Match(m, path, params)
}
```

example:

```go
app := eudore.NewApp()
app.SetValue(eudore.ContextKeyRouter, eudore.NewRouter(eudore.NewRouterCoreHost(NewRouterCoreDebug())))

echoHandleHost := func(ctx eudore.Context) {
	ctx.WriteString(ctx.GetParam("route-host"))
}
app.AnyFunc("/* route-host=eudore.cn", echoHandleHost)
app.AnyFunc("/* route-host=eudore.*:8080", echoHandleHost)
app.AnyFunc("/* route-host=www.example.*", echoHandleHost)
app.AnyFunc("/* route-host=*.example.*", echoHandleHost)
app.AnyFunc("/*", echoHandleHost)
```

运行时 `fmt.Println` 输出如下，可以看到 `routerCoreHost` 将 `route-host` 添加到了路径之前：

```
ANY {eudore.cn}/* route-host=eudore.cn
ANY {eudore.*:8080}/* route-host=eudore.*:8080
ANY {www.example.*}/* route-host=www.example.*
ANY {.example.*}/* route-host=*.example.*
ANY /*

GET www.example.*/
GET .example.*/
GET eudore.cn/
GET /favicon.ico
```

若请求时未匹配到 `pattern`，例如 `GET /favicon.ico`，则路径未添加 **Host**。

通过路径参数 `route-host` 来注册Host路由规则，既可以通过路径参数使注册Host路由，也可以通过组路由注册Host路由。

> [!NOTE]
> 如果是`*`为前缀的通配符Host会移除前缀，这个`*`前缀会影响路由注册规则。

### 匹配优化

当前采用返回 `r.HandleHTTP` 方法进行两次路由匹配的方式，绕过了 `Router.Match` 不支持 **Host** 的限制。
如果需要提前将 **Host** 复制到 `Params`，则需要额外添加全局中间件。

虽然这样会多一次路由匹配和处理函数设置，但通过手动将 `app.serveContext` 设置为 `r.HandleHTTP` 可解除影响：

```go
app := eudore.NewApp()
core := eudore.NewRouterCoreHost(nil)
app.SetValue(eudore.ContextKeyRouter, eudore.NewRouter(core))
app.HandlerFuncs[0] = core.(interface{ HandleHTTP(eudore.Context) }).HandleHTTP
```

由于 **Host** 匹配场景较少，两次匹配的性能影响微乎其微，并且无法自动修正，因此手动调整方法是可接受的或不修正。 


## 建议阅读

TODO
- [App 全局中间件][eudore-app]
- [Router 匹配算法][eudore-radix]
- [中间件机制][eudore-middleware]
- [函数扩展机制]()

[eudore-app]: en-eudore-app.md#AddMiddleware
[eudore-radix]: en-eudore-radix.md
[eudore-middleware]: en-eudore-middleware.md