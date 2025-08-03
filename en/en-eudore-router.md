# Eudore Router

The `Router` interface implements route registration and matching functionality.
The core definitions are located in [router.go](https://github.com/eudore/eudore/blob/master/router.go#L25-L95).

Built-in features include:

- Route grouping
- Registering [eudore.HandlerFunc] and [eudore.Controller]
- Adding middleware and [HandlerExtender] at both local and global scopes
- Debug display of registered routes and complete routing data
- High-performance Radix tree (70–90% of `httprouter` speed, with lower memory usage)
- Simple code complexity (`NewRouterCoreMux` supports 5 priority levels; a single module’s complexity is 19—too high)
- Support for route path parameters
- Support for wildcard and parameterized path matching
- Support for regex and custom validator functions on parameters and wildcards
- Matching priority: `const > validated parameter > parameter > validated wildcard > wildcard`
- Method priority: specific HTTP methods override `Any`, but not vice versa
- Host-based routing rules with wildcard support (`RouterCoreHost` implementation)

Basic interfaces:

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

**Router** is composed of two parts:

- **RouterCore**: Core logic for route registration and matching, separating the algorithm implementation. 
  For more, refer to the documentation: [eudore Radix][eudore-radix].
  - `HandleFunc`: Registers handlers for a method and path.
  - `Match`: Matches a request method and path, returning the corresponding handler functions.
- **Router**: A higher-level wrapper around `RouterCore`, offering route groups, param management, controllers, middleware, and [HandlerExtender].
  - `Group`: Defines a route group.
  - `Params`: Reads and writes the group's parameter settings.
  - `AddHandler`: Registers a route.
  - `AddController`: Adds controllers.
  - `AddMiddleware`: Adds middleware.
  - `AddHandlerExtend`: Adds functions to [HandlerExtender] transform handler objects.
  - `AnyFunc`, Wrappers for `AddHandler`, simplifying route registration.
- `HandlerExtender`: Converts handler definitions into `HandlerFuncs`.
- `Controller`: Custom controller that implements its own registration logic.

> [!WARNING]
> Do not call `RouterCore` methods directly. Use the `Router`-provided wrappers (such as `AddHandler`).
> You can use `r.HandleFunc(method, path, r.Match(method, path, new(eudore.Params)))` to copy a route's handler function.

## NewRouter

The `NewRouter` function creates a default built-in `Router` instance:

- If no `RouterCore` is provided, `NewRouterCoreMux` is used by default.
- `DefaultRouterAllMethod` is copied to define all allowed HTTP methods and validate registrations.
- `DefaultHandlerExtender` is used to extend handler functions.
- `DefaultLoggerNull` is used as the default logger, which can later be replaced via `Mount`.
- Default log output type is set via `DefaultRouterLoggerKind`, and can be overridden in `Group`.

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

// NewRouter creates a Router using a [RouterCore].
// If `core` is nil, it defaults to NewRouterCoreMux().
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

The `Group` method creates an independent sub-router:

Similar to `NewRouter`, it inherits or clones configuration from its parent Router,
allowing modification within the subgroup without affecting the parent. Specifically:

- **GroupParams**: Deep copy of parent params.
- **Middlewares**: Deep copy of parent middleware tree.
- **HandlerExtender**: Inherits handler extension logic.
- **LoggerKind**: Inherits log type, overrideable in `Group`.

```go
func (r *routerStd) Group(path string) Router {
    params := NewParamsRoute(path)
    kind := params.Get(ParamLoggerKind)
    if kind != "" {
        params.Del(ParamLoggerKind)
    }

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

`Router` allows filtering log output by setting `LoggerKind`:

- `all` outputs all logs.
- `handler` route registration log in `AddHandler`.
- `controller` controller registration log in `AddController`.
- `middleware` middleware registration log in `AddMiddleware`.
- `extend` extension function registration log in `AddHandlerExtend`.
- `metadata` saves routing rule data.
- `~kind` to remove specific logs.
- `kind|kind` to enable multiple types.

```go
var routerLoggerKinds = [...]string{
    "handler", "controller", "middleware", "extend", "error", "metadata",
}
```

## AddHandler

The `AddHandler` method is used to register new routes, including support for
`DefaultRouterAllMethod`,`ANY`, `404 NOTFOUND`, and `405 METHODNOTALLOWED`.

- For common HTTP methods like `GET`, `POST`, `PUT`, `DELETE`, `HEAD`, and `PATCH`, convenient wrapper methods are provided.
- For other standard or non-standard HTTP methods, you can call `AddHandler` directly to register them flexibly.

Implementation details:

1. **Method Wrapper**
   `AddHandler` and its variants (`GetFunc`, `PostFunc`, etc.) ultimately call a private method `addHandler`.
   The public `AddHandler` adds an extra layer to ensure consistent log `depth`.

2. **Error Recovery**
   A `defer recover` mechanism is used to catch potential panics from `RouterCore`.
   For example, if `NewRouterCoreMux` fails to create a validator, it may panic—this is caught and logged.

3. **Handler Function Conversion**
   `newHandlerFuncs` is used to convert `any`-type parameters into `HandlerFuncs`, complete automatic conversion of any processing type.

4. **Debug Support**
   If the method is `TEST`, Use [Logger] to output debugging information is printed, 
   including path segments, current route parameters, handlers, and matched middleware.

5. **Middleware Binding**
   Middleware that matches the path is automatically appended to the handler list, ensuring correct execution order.

6. **Multiple Methods Support**
   When multiple HTTP methods are specified (example: `"GET,POST"`), `RouterCore.HandleFunc` is called for each.
   Invalid methods generate error logs to aid debugging.

Method implementation:

```go
func (r *routerStd) AddHandler(method, path string, hs ...any) error {
    return r.addHandler(strings.ToUpper(method), path, hs...)
}
```

```go
var formatRouterTestInfo = "test handlers params is %s, " +
    "split path to: ['%s'], " +
    "match middlewares is: %v, " +
    "register handlers is: %v."

func (r *routerStd) addHandler(method, path string, hs ...any) (err error) {
    defer func() {
        if rerr := recover(); rerr != nil {
            err = fmt.Errorf(ErrRouterAddHandlerRecover, method, path, rerr)
            r.getLoggerError(err, 0).WithField(ParamDepth, DefaultLoggerDepthKindStack).Error(err)
        }
    }()

    params := combineParams(r.GroupParams.Clone(), NewParamsRoute(path))
    path = params.Get(ParamRoute)
    fullpath := params.String()

    handlers, err := r.newHandlerFuncs(path, hs, depth+1)
    if err != nil {
        return err
    }

    if method == "TEST" {
        r.getLogger(routerLoggerHandler, depth).Debugf(
            formatRouterTestInfo,
            params.String(), strings.Join(getSplitPath(path), "', '"),
            r.Middlewares.Lookup(path), handlers,
        )
        return nil
    }

    r.getLogger(routerLoggerHandler, depth).Info("register handler:", method, strings.TrimPrefix(params.String(), "route="), handlers)

    if handlers != nil {
        handlers = NewHandlerFuncsCombine(r.Middlewares.Lookup(path), handlers)
    }

    var errs mulitError
    for _, m := range strings.Split(method, ",") {
        m = strings.TrimSpace(m)
        if checkMethod(r.MethodAll, m) {
            r.RouterCore.HandleFunc(m, fullpath, handlers)

            if r.getLogger(routerLoggerMetadata, 0) != DefaultLoggerNull {
                addMetadataRouter(r.Meta, m, fullpath, handlers)
            }
        } else {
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

The `AddController` method is primarily used to inject controllers while providing logging and error output,
which helps with monitoring and debugging.

When calling the `Controller.Inject` method, the controller instance and current router are passed as parameters.
With in the `Inject` method, the controller performs its own route registration and customization logic.

```go
func (r *routerStd) AddController(controllers ...Controller) error {
    var errs mulitError
    for _, controller := range controllers {
        // Get controller name
        name := getControllerPathName(controller)
        route := strings.TrimPrefix(r.GroupParams.String(), "route=")
        log := r.getLogger(routerLoggerController, 1)

        // Log route registration
        if route != "" {
            log.Info("register controller:", route, name)
        } else {
            log.Info("register controller:", name)
        }

        // Call Inject for controller registration
        err := controller.Inject(controller, r)
        if err != nil {
            err = fmt.Errorf(ErrRouterAddController, name, err)
            errs.Handle(err)
            r.getLoggerError(err, 1).Error(err)
        }
    }

    if errs.errs != nil {
        return &errs
    }
    return nil
}
```

For example, the `ControllerAutoType.Inject` method adds additional handler extensions.
Using the `Inject` mechanism allows flexible customization of the router.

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

The `AddMiddleware` method adds one or more middleware functions to the router.

Key behaviors and features:

1. **Path Parameter Support**
   If the first argument is a `string`, it is treated as the middleware’s registration path.
   This path is combined with the current route group’s path (`GroupParams`'s `route` value) to form the full middleware path.

2. **Handler Conversion**
   Uses `HandlerExtender` to convert middleware objects into `HandlerFunc`, supporting automatic type conversion.

3. **Middleware Registration**
   The matched middleware is inserted into the middleware tree (`Middlewares`) and registered via `RouterCore.HandleFunc` 
   (for traceability only; it has no functional effect).

4. **Logging Output**
   Logs are printed during registration, indicating the path and the middleware list. 
   If the path is empty, only the middleware info is logged.

Implementation:

```go
func (r *routerStd) AddMiddleware(hs ...any) error {
    // Handle path prefix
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

    // Register middleware
    r.Middlewares.Insert(path, handlers)
    r.RouterCore.HandleFunc("Middlewares", path, handlers)

    // Log output
    log := r.getLogger(routerLoggerMiddleware, depth)
    if path != "" {
        log.Info("register middleware:", path, handlers)
    } else {
        log.Info("register middleware:", handlers)
    }
    return nil
}
```

Middleware is added to the tree and bound to the specified path.
Only when the registered path prefix matches the incoming request path will the middleware be returned.

You can inspect the final handlers and middleware order using several tools:

- **`AddHandler("TEST", , )`**
  Use the `TEST` method to output debug info and view matched middleware.

- **`Router.Metadata()`**
  If `Metadata` is implemented, you can retrieve route metadata (example with `middleware.NewMetadataFunc`).

- **`Context.GetHandlers`**
  With in a request context, `GetHandlers` returns all matched handlers.  
  *Note:* Avoid calling this in global middleware as it may not yield accurate results.

Example: Registering Middleware and Debug Output

```go
app := eudore.NewApp()
app.AddMiddleware("global", eudore.HandlerEmpty)
app.AddMiddleware("/api/", eudore.HandlerRouter403)
app.AddMiddleware(eudore.HandlerRouter404)
app.Group("/api").AddHandler("TEST", "", eudore.HandlerEmpty)
app.Group("/api").AddHandler("TEST", "/", eudore.HandlerEmpty)
```

Log output:

```log
{"time":"none","level":"INFO","message":"register app global middleware: [github.com/eudore/eudore.HandlerEmpty]"}
{"time":"none","level":"INFO","message":"register middleware: /api/ [github.com/eudore/eudore.HandlerRouter403]"}
{"time":"none","level":"INFO","message":"register middleware: [github.com/eudore/eudore.HandlerRouter404]"}
{"time":"none","level":"DEBUG","message":"test handlers params is route=/api, split path to: ['/api'], match middlewares is: [...HandlerRouter404], register handlers is: [...HandlerEmpty]."}
{"time":"none","level":"DEBUG","message":"test handlers params is route=/api/, split path to: ['/api/'], match middlewares is: [...HandlerRouter403 ...HandlerRouter404], register handlers is: [...HandlerEmpty]."}
```

Log Explanation


1. **Global Middleware** (1st log line)  
   The registration path is "global", which only outputs global middleware information without entering `Router`.  
   For global middleware, see: [eudore App][eudore-app].
2. **Path-Based Middleware** (2nd line)  
   Middleware registered for `/api/`, path and handlers are logged.
3. **Pathless Middleware** (3rd line)  
   Registered without a specific path, only the handler is shown.
4. **Match Test `/api`** (4th line)  
   Handler registered at `/api` matched only pathless `HandlerRouter404`.
5. **Match Test `/api/`** (5th line)  
   Handler at `/api/` matched both `HandlerRouter403` and `HandlerRouter404`.  
   Middleware order follows the call sequence of `AddMiddleware`, not path depth.

Notes

- Middleware is matched by path prefix.
- Middleware is ordered by registration sequence, not by path.
- Middleware registration path, under the current `Router.Group` path.

> [!NOTE]
> The middleware names shown are just for example, and the log output is simplified.

## AddHandlerExtend

The `AddHandlerExtend` method registers handler extension functions for the current `Router.Group`.

Similar to `AddMiddleware`, the first `string`-type argument is treated as the registration path for the extension.

Internally, `AddHandlerExtend` calls `HandlerExtender.RegisterExtender` to process the handlers and logs errors if any.
All registered extension functions are added to the `NewHandlerExtenderTree` within the current route group and are used convert to [HandlerFuncs].

```go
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

**`NewRouterCoreHost`** is a `RouterCore` implementation specifically designed for **Host-based** router.
It allows matching on the `Host` first (via `route-host`) before matching the path.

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

`routerHostNode` is a simplified Radix tree that supports wildcard `*` matching.
It is used to register and match `HostPattern` values.

Its implementation approach is to prepend the `HostPattern` to the registered path.
During request matching, it first identifies the corresponding `HostPattern` using the **Host** value,
and then performs route matching based on the combined `HostPattern+Path`.

By registering regular routes directly as `Path` and host-based routes as `HostPattern+Path`,
all routing rules are unified within a single `RouterCore`.
This design not only simplifies the initialization process of `RouterCore`,
but also allows for consistent handling of 404 and 405 cases.


### HandleFunc Method

This method registers routes with the `route-host` prefix.
If the path contains `route-host`, the host pattern is extracted,
stored in `patterns`, and used to prefix the route before registration.

```go
func (r *routerCoreHost) HandleFunc(m string, path string, hs []HandlerFunc) {
	host := NewParamsRoute(path).Get(ParamRouteHost)
	if host == "" {
		r.RouterCore.HandleFunc(m, path, hs)
		return
	}

	// Support multiple host patterns
	for _, h := range strings.Split(host, ",") {
		pattern := strings.TrimPrefix(h, "*")
		r.patterns.insert(h, pattern)
		r.RouterCore.HandleFunc(m, fmt.Sprintf("{%s}%s", pattern, path), hs)
	}
}
```

> [!WARNING]
> **Note:** When using `{}` around the host pattern, path segmentation avoids incorrect splitting caused by `*`.

### Match Method

The `Match` method doesn't directly support extracting the Host value, so it returns a handler `r.HandleHTTP` that does.

In `HandleHTTP`, the host is matched to its pattern, which is then prepended to the request path to maintain consistency with registration.
If no host pattern is matched, the path is used as-is.

After matching, the `route` parameter includes the host prefix and must be corrected.

```go
func (r *routerCoreHost) Match(string, string, *Params) []HandlerFunc {
	return []HandlerFunc{r.HandleHTTP}
}

func (r *routerCoreHost) HandleHTTP(ctx Context) {
	path := ctx.Path()
	pattern := r.patterns.lookNode(ctx.Host())
	if pattern != "" {
		path = pattern + path
	}

	params := ctx.Params()
	ctx.SetHandlers(-1, r.RouterCore.Match(ctx.Method(), path, params))
	// Remove host prefix from route
	params.Set(ParamRoute, (*params)[1][len(pattern):])
	ctx.Next()
}
```

### Debugging with routerCoreDebug

The following demonstrates an implementation of `routerCoreDebug`,
which wraps the `HandleFunc` and `Match` methods.
When `routerCoreHost` prepends a `route-host` prefix to the path and then delegates to this `RouterCore`,
it allows capturing the actual modified path.

Since the `TEST` method route and `Metadata()` in the `Router` only record the original request path,
they cannot reflect the modified path from `routerCoreHost`.
Therefore, to accurately debug and inspect the real routing path,
it's necessary to implement the `RouterCore` interface methods directly.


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

Usage example:

```go
app := eudore.NewApp()
app.SetValue(eudore.ContextKeyRouter, eudore.NewRouter(
	eudore.NewRouterCoreHost(NewRouterCoreDebug())))

echoHandleHost := func(ctx eudore.Context) {
	ctx.WriteString(ctx.GetParam("route-host"))
}
app.AnyFunc("/* route-host=eudore.cn", echoHandleHost)
app.AnyFunc("/* route-host=eudore.*:8080", echoHandleHost)
app.AnyFunc("/* route-host=www.example.*", echoHandleHost)
app.AnyFunc("/* route-host=*.example.*", echoHandleHost)
app.AnyFunc("/*", echoHandleHost)
```

The runtime output from `fmt.Println` is as follows,
showing that `routerCoreHost` has prepended the `route-host` to the path:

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

If the request does not match a host pattern (example `GET /favicon.ico`), then no host prefix is added.

Both `route-host` path parameters and route groups can be used to register host-based routes.

> [!NOTE]
> If the host pattern starts with `*`, the `*` is stripped—this may influence matching behavior.

### Match Optimization

The current implementation returns the `r.HandleHTTP` method to perform route matching twice,
effectively bypassing the limitation that `Router.Match` does not support `Host` matching.
If you need to pre-populate the `Host` into `Params`, an additional global middleware is required.

Although this approach results in an extra route match and handler assignment,
the impact can be mitigated by manually setting `app.serveContext` to `r.HandleHTTP`:

```go
app := eudore.NewApp()
core := eudore.NewRouterCoreHost(nil)
app.SetValue(eudore.ContextKeyRouter, eudore.NewRouter(core))
app.HandlerFuncs[0] = core.(interface{ HandleHTTP(eudore.Context) }).HandleHTTP
```

Since host-based routing is uncommon, the performance cost of this second match is negligible and acceptable.

TODO

[eudore-app]: en-eudore-app.md#addmiddleware
[eudore-radix]: en-eudore-radix.md
[eudore-controller]: en-controller.md
[eudore-handler]: en-handler.md
[eudore-middleware]: en-eudore-middleware.md