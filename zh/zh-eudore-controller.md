# Eudore Controller

`Controller` 接口用于实现自定义注册路由功能，
本部内容主要定义在 [controller.go](https://github.com/eudore/eudore/blob/master/controller.go#L12-L14)。

它旨在简化控制器路由注册过程，并支持嵌套控制器结构，提供了自动路由、路由分组、自定义路由和参数等灵活的配置方式。


内置实现这些功能：
- 控制器方法自动映射路由规则
- 控制器扩展泛型处理方法
- 控制器方法组合
- 自定义路由组、路径参数、映射路由

该包定义了几个接口，用于描述控制器及其相关行为：

```go
type Controller interface {
	Inject(ctl Controller, router Router) error
}

type controllerGroup interface {
	ControllerGroup(pkg string, name string) string
}

// controllerRoute defines the interface for get route and method mapping.
type controllerRoute interface {
	ControllerRoute() map[string]string
}

// controllerParam defines the interface for get route [Params],
// using the route [Params] returned by pkg, controllername, and methodname.
type controllerParam interface {
	ControllerParam(pkg string, name string, method string) string
}
```

- **Controller**: 该接口定义了控制器的基本行为，包含 `Inject(ctl Controller, router Router) error` 方法，用于将控制器注入到路由器中。  
  `ctl` 参数是组合控制器实现后的当前控制器实例，`router` 参数是目标路由器。
- **controllerGroup**: (可选) 该接口定义了 `ControllerGroup(pkg string, name string) string` 方法，允许控制器指定其所属的路由分组。  
  `pkg` 和 `name` 分别是控制器的包名和类型名。返回的字符串表示路由分组的路径。  
  默认行为是移除 `Controller` 后缀，并将多个单词用 `/` 连接。例如，`UsersController` 默认分组为 `/users`。
- **controllerParam**: (可选) 该接口定义了 `ControllerParam(pkg string, name string, method string) string` 方法，允许控制器自定义其方法对应的路由参数。  
  `method` 是控制器方法名。返回的字符串将被附加到路由路径后面，用于定义通用路径参数。  
  默认参数格式定义为：`DefaultControllerParam = "controller={{Package}}.{{Name}} controllermethod={{Method}}"`。
- **controllerRoute**: (可选) 该接口定义了 `ControllerRoute() map[string]string` 方法，允许控制器自定义其方法对应的路由。  
  map 的键是控制器方法名，值是路由路径字符串，支持指定 HTTP 方法和附加参数。  
  通过此方法，可以覆盖默认规则生成的路由数据，从而实现更加灵活的路由配置。

在路由器上提供了 `AddController` 方法，用于将控制器添加到路由中。  
通过控制器接口，开发者可以获取当前控制器实例和目标路由器对象，从而完全自定义整个控制器的注册过程。

这种设计允许用户灵活的调整控制器路由规则。

## ControllerAutoRoute 

`ControllerAutoRoute` 实现了 `Controller` 接口，提供默认的自动路由功能，简化控制器的路由配置。

- Inject 调用 `ControllerInjectAutoRoute` 函数，根据自动路由规则将控制器与路由器绑定。
- ControllerGroup 调用默认的 `ControllerGroup` 方法，自动生成控制器的路由分组路径。
- ControllerParam 调用默认的 `ControllerParam` 方法，生成控制器方法的路由参数模板。
- ControllerRoute 方法默认返回 `nil`，不覆盖自动生成的路由规则。

具体方法规则请参考 `ControllerAutoRoute` 中各个方法的注释。

`ControllerAutoRoute` 的唯一作用是将 `ControllerInjectAutoRoute` 函数适配为 `Controller` 接口。
对于自定义控制器，可以直接实现 `Inject` 方法，而不必组合 `ControllerAutoRoute`。  

```go
type ControllerAutoRoute struct{}
func (ctl ControllerAutoRoute) Inject(controller Controller, router Router) error {
	return ControllerInjectAutoRoute(controller, router)
}

func (ctl ControllerAutoRoute) ControllerGroup(pkg, name string) string {
	return controllerDefaultGroup(pkg, name)
}

func (ctl ControllerAutoRoute) ControllerRoute() map[string]string {
	return nil
}

func (ctl ControllerAutoRoute) ControllerParam(pkg, name, method string) string {
	return controllerDefaultGroupParam(pkg, name, method)
}
```

通过在自定义控制器中组合 `ControllerAutoRoute`，即可自动获得路由器接口方法，无需手动配置路由。

```go
type UsersController struct {
	ControllerAutoRoute
}

func (*UsersController) Get(ctx eudore.Context) {}
```

这个代码的最终结果是注册以下路由：
`app.Group("/user").AddHandler(eudore.MethodGet, "/*", ctl.Get)`

运行时注册的路由日志如下所示：

```log
{"time":"none","level":"INFO","message":"register controller: main.UsersController"}
{"time":"none","level":"INFO","message":"register handler: GET /users/* controller=main.UsersController controllermethod=Get [main.UsersController.Get]"}
```

## ControllerAutoType

`ControllerAutoType` 的功能与 `ControllerAutoRoute` 相同，均使用 `ControllerInjectAutoRoute` 函数注册控制器路由规则。
但 `ControllerAutoType` 额外具备以下特性：
1. 注册了 8 个泛型类型的扩展器函数，支持处理具体类型的请求参数。
2. 关闭了扩展函数的日志输出，减少不必要的运行时日志干扰。
3. 在控制器内，可以直接使用带有具体类型的处理函数。

```go
type ControllerAutoType[T any] struct{}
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

在下面的示例中，`UsersController` 使用了 `ControllerAutoType`，可以处理具体类型的请求参数：

```go
type UsersController struct {
	ControllerAutoType[User]
}

func (*UsersController) Get(ctx eudore.Context, user *User) error {
	// 处理 User 类型的请求数据
	return nil
}
func (*UsersController) PutByID(ctx eudore.Context, user *User) (any, error) {
	// 处理 User 类型并返回结果
	return user, nil
}
```

运行时注册的路由日志如下所示：

```log
{"time":"none","level":"INFO","message":"register controller: main.UsersController"}
{"time":"none","level":"INFO","message":"register handler: GET /users/* controller=main.UsersController controllermethod=Get [main.UsersController.Get(ControllerAutoType[...].Inject.func3)]"}
{"time":"none","level":"INFO","message":"register handler: PUT /users/:id controller=main.UsersController controllermethod=PutByID [main.UsersController.PutByID(ControllerAutoType[...].Inject.func4)]"}
```

在注册日志中，各部分的含义如下：

- `GET`：路由的 HTTP 方法。
- `/users/*`：路由路径。
- `controller=main.UsersController controllermethod=Get`：生成的默认路由参数，包含控制器名称和方法名称的元信息，通过 `controllerParam` 接口可修改。
- `[main.UsersController.Get]`：处理该路由的具体控制器方法。
- `(ControllerAutoType[...].Inject.func3)`：处理函数所使用的扩展函数名称，表示该处理函数是通过扩展机制注册的。

## `ControllerInjectAutoRoute`  

`ControllerInjectAutoRoute` 是 `eudore` 框架中默认的控制器方法到路由规则的转换实现，主要过程如下：
1. **添加控制器组**
  - 默认情况下，控制器的路由组名称为控制器类型名称去除 `Controller` 后缀后生成。
  - 如果控制器实现了 `controllerGroup` 接口，则优先使用该接口返回的控制器组路径，而不是默认的组名生成规则。
  - 如果名称包含多个单词，用 `'/'` 连接，并转换为小写。例如：`UsersProfileController` 的默认组为 `/users/profile`。

2. **方法名称到路由规则转换**
  - 使用反射获取控制器中的所有方法名称。
  - 将每个方法名称解析为对应的 HTTP 方法（如 `Get`、`Post` 等）和路由路径。

3. **支持覆盖路由信息**
  - 如果控制器实现了 `ControllerRoute` 接口，则可以通过该接口覆盖默认生成的路由路径。
  - 控制器返回的键必须是有效的控制器方法名称，值应为 `路由路径 + 空格 + 路由参数` 的格式；若返回 `-`，则表示禁用该方法的路由注册，如果第一个字符为`空格`表示为路径追加参数。
  - 该接口提供灵活性，可以根据需求自定义具体的路由规则的路径或参数。

4. **路由规则排序**
  - 按照方法名称的字母顺序对生成的路由规则进行排序，确保注册顺序一致性，便于调试和维护。

5. **注册路由**
  - 遍历所有生成的路由规则，并将其注册到路由器中。
  - 如果路由包含动态路径，则会自动追加由 `controllerParam` 生成的默认路径参数。

```go
func ControllerInjectAutoRoute(controller Controller, router Router) error {
	iType := reflect.TypeOf(controller)
	v := reflect.ValueOf(controller)

	// 获取名称
	cname := getControllerName(v)
	cpkg := reflect.Indirect(v).Type().PkgPath()
	// 处理路由组
	router = getContrllerGroup(router, controller, cpkg, cname)

	// 获取路径参数函数
	pfn := controllerDefaultGroupParam
	p, ok := controller.(controllerParam)
	if ok {
		pfn = p.ControllerParam
	}

	// 获取全部有效控制器方法和路由路径
	names, paths := getSortRoutes(getControllerRoutes(controller))
	for i, name := range names {
		m, ok := iType.MethodByName(name)
		if !ok || paths[i] == "-" {
			continue
		}

		h := v.Method(m.Index).Interface()
		SetHandlerAliasName(h, fmt.Sprintf("%s.%s.%s", cpkg, cname, name))
		// 获得路由方法
		method := getMethodByName(name)
		if method == "" {
			method = MethodAny
		}
		// 注册路由路径+路由参数
		err := router.AddHandler(method, paths[i]+" "+pfn(cpkg, cname, name), h)
		if err != nil {
			return err
		}
	}
	return nil
}
```

文档中包含许多内部函数，这些函数负责自动路由的具体实现，包括：

* `getControllerName`: 获取控制器名称。
* `getContrllerGroup`: 获取控制器组。
* `getControllerRoutes`: 获取控制器的所有路由信息。
* `getSortRoutes`: 对路由进行排序，确保路由注册的顺序。
* `getMethodByName`: 从方法名中提取 HTTP 方法。

路由方法解析:
- 控制器方法名的第一个单词被解析为 HTTP 方法（如 `Any`、`Get`、`Post`）。
- 只有第一个单词是有效 HTTP 方法的名称，才会被识别为可注册的控制器方法。

路由路径解析：
- 方法名的后续首字母大写单词将依次转换为路径中的静态部分或动态参数：
- 如果控制器方法未定义后续路径部分，则默认路由路径为 `/*`，表示匹配该组下的所有路径。
- 普通单词直接作为常量路径部分，例如 `Name` 转换为 `/name`。
- `By+单词` 转换为动态参数，例如 `ByID` 转换为 `/:id`。
- 最后的 `By` 转换为通配符，例如 `By` 转换为 `/*`。

控制器定义：
```go
type UsersController struct{}

func (c *UsersController) Get() {}
func (c *UsersController) GetByID() {}
func (c *UsersController) PostByName() {}
func (c *UsersController) DeleteBy() {}
```

生成的路由规则：
| 控制器组	| 方法名称		| HTTP 方法	| 路径				|
|-----------|---------------|-----------|-------------------|
| `/users`	| `Get`			| `GET`		| `/users/*`		|
| `/users`	| `GetByID`		| `GET`		| `/users/:id`		|
| `/users`	| `PostByName`	| `POST`	| `/users/:name`	|
| `/users`	| `DeleteBy`	| `DELETE`	| `/users/*`		|

### 组合控制器

控制器支持组合其他结构体，处理规则如下：

- **字段名称以 `Controller` 为前缀**：  
  该字段的所有方法将被剔除，不会加入到当前控制器的匹配方法中。
- **字段名称以 `Controller` 为后缀**：  
  该字段的所有方法会被加入到当前控制器的匹配方法中，允许通过组合实现方法继承。

如果一个控制器希望被组合重写方法，必须命名为以 `Controller` 为后缀的字段名称。例如：
```go
type UserController struct {
    BaseController
}
```

如果控制器组合了其他对象，仅保留名称后缀为Controller的对象的方法，其他嵌入属性的方法将被忽略。

TODO 简化组合判断规则

## ControllerError

`controllerError` 类型用于包装控制器注入过程中发生的错误，在 `Inject` 方法中直接返回错误，供路由器处理。同时，它实现了 `Unwrap()` 方法，用于获取原始的控制器实例。

```go
func NewControllerError(ctl Controller, err error) Controller {
	return &controllerError{
		Controller: ctl,
		Error:      err,
	}
}

// The Inject method returns a controller error when injecting routing rules.
func (ctl controllerError) Inject(Controller, Router) error {
	return ctl.Error
}
```

通过 `NewControllerError` 包装控制器初始化中的错误

```go
func NewUsersController(i int) eudore.Controller {
	ctl := &UsersController{}
	if i < 0 {
		return eudore.NewControllerError(ctl, errors.New("test error"))
	}
	return ctl
}

app.AddController(NewUsersController(-1))
```

当注入控制器失败时，日志会记录错误信息：

```log
{"time":"none","level":"ERROR","message":"Router: AddController inject main.UsersController error: test error"}
```

通过这种方法，可以将 `NewController` 函数中的错误直接传递给路由器 (`Router`)，实现控制器注入过程中的错误捕获与处理。
