# Eudore Handler

`HandlerFunc` 定义了接收 `Context` 参数的 HTTP 请求处理函数类型，其主要代码定义在 `handler.go` 中。

标准处理函数定义：

```go
// HandlerFunc 是处理一个 Context 的函数
type HandlerFunc func(Context)

// HandlerFuncs 是 HandlerFunc 的集合，表示多个请求处理函数。
type HandlerFuncs = []HandlerFunc
```

`HandlerFunc` 是 `eudore` 框架的核心概念之一，类似于标准库中的 `http.HandlerFunc`，
但提供了更强大和灵活的上下文功能，通过 `Context` 提供的丰富方法，开发者可以方便地完成参数获取、数据处理、日志记录、响应渲染等操作。
详细功能请参考 [Context][eudore-context]。

以下是一个典型的 `HandlerFunc` 示例：

```go
func MyHandler(ctx Context) {
	// 获取请求参数
	name := ctx.GetParam("name")
	// 设置响应
	ctx.Render(map[string]string{"hello": name})
}
```

## 内置 Handler

以下是框架内置的一组基础 `Handler`，用于处理常见的 HTTP 场景，用户可直接使用或覆盖自定义逻辑：

```go
func HandlerEmpty(Context)
func HandlerEvent(ctx Context)
func HandlerMethodTrace(ctx Context)
func HandlerRouter403(ctx Context)
func HandlerRouter404(ctx Context)
func HandlerRouter405(ctx Context)
```

- `HandlerEmpty` 空实现的处理器函数，不做任何处理，用于占位或默认注册。
- `HandlerEvent` 完成 Server-Sent Events（SSE） 握手，返回握手响应和修改连接超时期限。
- `HandlerMethodTrace` 实现标准 HTTP TRACE 方法的默认响应内容，用于客户端诊断请求路径。
- `HandlerRouter403` 默认的 `403 Forbidden` 响应处理器，用于权限不足或访问受限场景。
- `HandlerRouter404` 默认的 `404 Not Found` 响应处理器，路由匹配失败时调用。
- `HandlerRouter405` 默认的 `405 Method Not Allowed` 响应处理器，路由存在但方法不支持时触发，返回 `HeaderAllow`。

## 静态文件 Handler

框架未直接实现固定的静态文件 API，但提供以下函数来创建灵活、可组合的静态文件处理器 `HandlerFunc`：

```go
type HandlerFunc
	func NewHandlerFileSystems(dirs ...any) HandlerFunc
	func NewHandlerFileEmbed(fs embed.FS) HandlerFunc
	func NewHandlerFileIOFS(fs iofs.FS) HandlerFunc
	func NewHandlerFileSystem(fs http.FileSystem) HandlerFunc
```

这三个函数最终都将 `目录`、`io/fs.FS` 或 `http.FileSystem` 转换为统一的 [http.FileSystem](https://pkg.go.dev/net/http#FileSystem) 接口，
并返回一个支持静态资源访问的处理函数，行为类似 [http.FileServer](https://pkg.go.dev/net/http#FileServer)，但进行了以下增强与调整：
- 使用 `http.ServeContent` 返回内容，支持 `304 Not Modified` 缓存与 `Range` 断点续传；
- **不处理** `index.html` 自动重定向（即访问目录不会默认返回 index）；
- 如果存在参数 `autoindex=true`（通过 `ctx.GetParam("autoindex")` 判断），支持目录浏览；
- 针对嵌入资源（如 `embed.FS`）处理默认空 `ModTime()`，以启用浏览器缓存；

其中 `NewHandlerFileEmbed` 和 `NewHandlerFileSystem` 不需要显式调用，这两个函数已由默认的 `HandlerExtender` 提供自动调用转换：
将 `iofs.FS` 和 `http.FileSystem` 转换为 `HandlerFunc`。
可以统一使用 `NewHandlerFileSystems` 来处理所有静态资源响应。

```go
func NewHandlerFileSystems(dirs ...any) HandlerFunc {
	return NewHandlerFileSystem(NewFileSystems(dirs...))
}
func NewHandlerFileEmbed(fs embed.FS) HandlerFunc {
	return NewHandlerFileSystem(NewFileSystems(fs))
}
func NewHandlerFileIOFS(fs iofs.FS) HandlerFunc {
	return NewHandlerFileSystem(NewFileSystems(fs))
}

func NewHandlerFileSystem(fs http.FileSystem) HandlerFunc {
	embedTime := DefaultHandlerEmbedTime
	cacheControl := DefaultHandlerEmbedCacheControl
	return func(ctx Context) {
		path := filepath.Join(ctx.GetParam("*"))
		if path == "" {
			path = "."
		}
		file, err := fs.Open(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				HandlerRouter404(ctx)
			} else if errors.Is(err, os.ErrPermission) {
				HandlerRouter403(ctx)
			}
			ctx.Error(err)
			return
		}
		defer file.Close()

		stat, _ := file.Stat()
		// // The ModTime() of embed.FS is empty and cannot use cache.
		// Set it to the default time and use the 304 cache mechanism.
		modtime := stat.ModTime()
		if modtime.IsZero() {
			modtime = embedTime
		}

		switch {
		case !stat.IsDir():
			w := ctx.Response()
			if w.Header().Get(HeaderCacheControl) == "" {
				w.Header().Add(HeaderCacheControl, cacheControl)
			}
			http.ServeContent(w, ctx.Request(), stat.Name(), modtime, file)
		case GetAnyByString[bool](ctx.GetParam(ParamAutoIndex)):
			h := ctx.Response().Header()
			h.Set(HeaderCacheControl, "no-cache")
			h.Set(HeaderLastModified, modtime.UTC().Format(http.TimeFormat))
			handlerStaticDirs(ctx, "/"+ctx.GetParam("*"), file)
		default:
			ctx.WriteHeader(StatusNotFound)
		}
	}
}
```

> [!TIP]
> `NewHandlerFileEmbed` 和 `NewHandlerFileIOFS` 功能完全相同，仅显示函数名称不同。
> 当你使用集群部署时，使用 `embed`，需要使用环境变量配置一样的 `DefaultHandlerEmbedTime` 值。

`NewFileSystems` 实现多文件系统合并，接受任意数量的参数，并将它们组合成一个优先顺序的 `http.FileSystem`：
- `string`：若对应目录存在，则转为 `http.Dir`；
- `io/fs.FS` 或 `embed.FS`：包装为 `http.FS`；
- `http.FileSystem`：直接使用；
- `fileSystems`：合并已有的多个系统。

同时也支持自定义实现 `http.FileSystem` 接口，以替换或扩展默认的文件系统逻辑。通过注入自定义的文件系统，可以实现如虚拟目录、嵌入资源、访问控制等功能。

```go
type fileSystems []http.FileSystem

func NewFileSystems(dirs ...any) http.FileSystem {
	var fs fileSystems
	for i := range dirs {
		switch dir := dirs[i].(type) {
		case string:
			_, err := os.Stat(dir)
			if err == nil {
				fs = append(fs, http.Dir(dir))
			}
		case iofs.FS:
			fs = append(fs, http.FS(dir))
		case fileSystems:
			fs = append(fs, dir...)
		case http.FileSystem:
			fs = append(fs, dir)
		}
	}
	if len(fs) == 1 {
		return fs[0]
	}
	return fs
}

// The Open method returns the first [http.File] from multiple
// [http.FileSystems].
func (fs fileSystems) Open(name string) (file http.File, err error) {
	err = os.ErrNotExist
	for _, f := range fs {
		file, err = f.Open(name)
		if err == nil {
			return file, nil
		}
	}
	return
}
```

example:

```go
//go:embed static/*
var staticFS embed.FS

// 路由注册
app.GetFunc("/static/* autoindex=true", NewHandlerFileSystems(staticFS, "static/dir1", "static/dir2"))
```

例如，同时支持使用本地目录与 `iofs.FS`：开发阶段优先使用本地目录中的静态资源，部署阶段若目录不存在，则自动回退使用 `iofs.FS` 中内嵌的静态资源。

> [!WARNING]
> 当启用 `autoindex=true` 且使用多个文件系统（`NewHandlerFileSystems`）时，若多个 `http.FileSystem` 中都存在目标目录，仅显示第一个成功打开的目录列表。

# HandlerDataFunc

```go
type HandlerDataFunc = func(Context, any) error
```

`HandlerDataFunc` 定义了一个用于请求上下文的数据处理函数，包含以下核心处理步骤：
- **组合**：将下列处理步骤进行组合，以构建完整的处理流程。
- **绑定**：将 HTTP 请求的参数和 Body 绑定到指定的结构体对象或 Map 上。
- **校验**：对绑定后的对象数据进行验证，确保符合预期规则。
- **过滤**：在数据渲染之前执行过滤函数，清理不必要或无权限访问的数据字段。
- **渲染**：将处理后的数据渲染为指定的格式（如 JSON、HTML 等）。

此外，还支持使用或新增自定义的处理函数，以满足特定需求。  

## ContextPool 重新设置

当你修改了 `HandlerDataFunc` 的实现后，需要重新设置 `ContextPool`，以确保其使用新的 `HandlerDataFunc`。
请参考 [`NewContextBasePool` 方法][eudore-context-pool] 来正确配置 `ContextPool`。


通过以下步骤可以实现自定义数据处理函数：
1. 使用 `app.SetValue` 方法保存与 `ContextKeyBind` 和 `ContextKeyRender` 等关联的数据处理函数。
2. 最后，重新设置 `ContextPool` 请求上下文池。
3. 在 `NewContextBasePool` 函数中，会从环境上下文中获取这些对应的数据处理函数，用于初始化上下文池。

示例代码：

```go
app := eudore.NewApp()
app.SetValue(eudore.ContextKeyBind, eudore.BindJSON)
app.SetValue(eudore.ContextKeyRender, eudore.RenderJSON)
app.SetValue(eudore.ContextKeyContextPool, eudore.NewContextBasePool(app))
```

然后在处理请求就时会使用新的 `HandlerDataFunc`。

## 组合

`NewHandlerDataFuncs` 函数可用于组合多个数据处理函数，函数会按顺序执行这些处理函数，直到某个函数返回错误为止。

```go
func NewHandlerDataFuncs(handlers ...HandlerDataFunc) HandlerDataFunc {
	switch len(handlers) {
	case 0:
		return nil
	case 1:
		return handlers[0]
	default:
		return func(ctx Context, data any) error {
			for i := range handlers {
				err := handlers[i](ctx, data)
				if err != nil {
					return err
				}
			}
			return nil
		}
	}
}
```

## 绑定

`Bind` 实现将请求数据绑定到指定的数据结构上，默认实现以下数据格式的绑定：
```go
func NewHandlerDataBinds(binds map[string]HandlerDataFunc) HandlerDataFunc
func HandlerDataBindForm(ctx Context, data any) error // Form
func HandlerDataBindJSON(ctx Context, data any) error // JSON
func HandlerDataBindURL(ctx Context, data any) error // URL
func HandlerDataBindXML(ctx Context, data any) error // XML
```

`NewHandlerDataBinds` 函数通过闭包实现动态绑定逻辑，根据请求的 `HeaderContentType` 自动选择对应的绑定函数：
- 支持自定义一个 `map`，为不同的 `Content-Type` 指定对应的绑定函数。
- 根据请求的 `HeaderContentType`，从 `binds` 中选择匹配的数据类型绑定函数。例如，`MimeApplicationJSON` 默认使用 `HandlerDataBindJSON`。
- 对于无 Body 的请求（如 `GET` 或 `HEAD`），`HeaderContentType` 返回空字符串，此时使用 `binds[""]` 对应的函数进行处理，默认绑定函数为 `HandlerDataBindURL`。
- 对于有 Body 的请求，可以使用 `NewHandlerDataFuncs` 组合 `BindURL` 函数，强制所有请求解析路径中的 URI 参数。
- 如果未找到匹配的绑定函数，会返回 `415 StatusUnsupportedMediaType` 错误，并记录允许使用的 MIME 类型。
- 还可以重新实现 `Bind` 处理函数，并将其保存到 App 上下文，通过 `SetValue` 和 `NewContextBasePool` 设置新的绑定逻辑。

```go
func NewHandlerDataBinds(binds map[string]HandlerDataFunc) HandlerDataFunc {
	if binds == nil {
		binds = mapClone(DefaultHandlerDataBinds)
	}
	var mimes string
	for k := range binds {
		if k != "" && k != MimeApplicationOctetStream {
			mimes += ", " + k
		}
	}
	mimes = strings.TrimPrefix(mimes, ", ")
	return func(ctx Context, data any) error {
		contentType := ctx.GetHeader(HeaderContentType)
		fn, ok := binds[strings.SplitN(contentType, ";", 2)[0]]
		if ok {
			return fn(ctx, data)
		}

		switch ctx.Method() {
		case MethodPost:
			ctx.SetHeader(HeaderAcceptPost, mimes)
		case MethodPatch:
			ctx.SetHeader(HeaderAcceptPatch, mimes)
		}

		err := fmt.Errorf(ErrHandlerDataBindNotSupportContentType, contentType)
		return NewErrorWithStatus(err, StatusUnsupportedMediaType)
	}
}
```

> [!IMPORTANT]
> `NewHandlerDataBinds` 函数会根据 `HeaderContentType` 自动选择对应的数据绑定方式。需要与保客户端协商数据传输格式，
  且必须设置 `HeaderContentType` 请求头表明数据格式。

`HandlerDataBindURL` 实现了对 URL 查询参数的解析，并将解析结果填充到 `data` 对象中。

```go
func HandlerDataBindURL(ctx Context, data any) error {
	vals, err := ctx.Querys()
	if err != nil {
		return err
	}
	if len(vals) > 0 {
		return bindMaps(vals, data, DefaultHandlerDataBindURLTags)
	}
	return nil
}
```

`HandlerDataBindJSON` 函数则直接调用标准库 [encoding/json](https://pkg.go.dev/encoding/json#NewDecoder) 对请求体进行解码，将 JSON 数据绑定到 `data` 上。

```go
func HandlerDataBindJSON(ctx Context, data any) error {
	return json.NewDecoder(ctx).Decode(data)
}
```

使用时无需关注 `Bind` 的具体实现细节，直接调用即可完成绑定操作，客户端也传递多种格式数据，通过 `HeaderContentType` 描述格式即可。以下是一个示例：

```go
func(ctx eudore.Context) error {
	var data Data
	err := ctx.Bind(&data)
	if err != nil {
		return err
	}
	// 处理绑定后的数据
	// handle data
	return nil
}
```

通过调用 `ctx.Bind` 方法，开发者可以轻松将请求数据绑定到目标数据结构上。

## 校验

`Validate` 用于校验请求绑定的数据，通常在 `Bind` 成功后执行。默认情况下，`eudore.Context` 不提供直接调用的 API，而是通过组合数据处理函数的方式实现校验逻辑。

以下是通过组合绑定和校验函数实现的示例代码：

```go
	app := eudore.NewApp()
	app.SetValue(eudore.ContextKeyBind, eudore.NewHandlerDataFuncs(
		eudore.NewHandlerDataBinds(nil),
		eudore.NewHandlerDataValidate(),
		eudore.NewHandlerDataValidateStruct(app),
	))
	app.SetValue(eudore.ContextKeyContextPool, eudore.NewContextBasePool(app))
```

- `eudore.NewHandlerDataBinds`：处理请求数据的绑定逻辑。
- `eudore.NewHandlerDataValidate`：第一个数据校验方法。
- `eudore.NewHandlerDataValidateStruct`：第二个数据校验方法。
- 通过 `NewHandlerDataFuncs` 将绑定和校验函数组合在一起，`ContextKeyBind` 可以在一个调用链中完成数据绑定和校验的完整流程。

这种校验设计通过 `NewHandlerDataFuncs` 实现，可以通过组合函数中添加自定义的数据处理逻辑，从而满足不同的场景需要。

> [!WARNING]
> 本部分校验内容使用较少，设计不稳定，但是可以通过该方法接入自定义校验器。

`NewHandlerDataValidate` 函数用于实现数据的通用校验逻辑。它会判断传入的对象或对象集合是否实现了 `Validate(ctx context.Context) error` 接口：

- 如果对象本身实现了该接口，则直接调用其 `Validate` 方法进行校验；
- 如果是数组或切片，则依次检查其中的每个元素是否实现了 `Validate` 接口，并逐个执行校验；
- 一旦某个元素校验失败，即返回该错误；
- 若无任何实现 `Validate` 的项，则返回 `nil` 表示无需校验或校验通过。

```go
func NewHandlerDataValidate() HandlerDataFunc {
	type Validater interface {
		Validate(ctx context.Context) error
	}
	return func(ctx Context, data any) error {
		ver, ok := data.(Validater)
		if ok {
			return ver.Validate(ctx.Context())
		}

		v := reflect.Indirect(reflect.ValueOf(data))
		switch v.Kind() {
		case reflect.Slice, reflect.Array:
			c := ctx.Context()
			for i := 0; i < v.Len(); i++ {
				ver, ok := v.Index(i).Interface().(Validater)
				if ok {
					err := ver.Validate(c)
					if err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
}
```

`NewHandlerDataValidateStruct` 函数的实现**不可靠**，仅支持校验结构体或结构体指针类型。其设计思路如下：
- 通过解析结构体字段的 `tag` 获取校验规则；
- 使用 `FuncCreator` 生成对应规则的校验函数；
- 对每个字段依次应用所有匹配规则进行验证。

## 过滤

过滤功能的实现方式与绑定类似，通过组合 `Render` 函数实现。但由于其可能增加代码复杂性，因此不推荐使用过滤功能。

设计用于对响应数据修改，可以删除敏感数据。

## 渲染

`Render` 用于将数据按照请求指定的格式返回给客户端。会根据请求 Header 中的 `Accept` 字段选择渲染格式，支持的渲染格式可通过自定义扩展实现。  
默认实现以下数据格式的渲染：

```go
func NewHandlerDataRenders(renders map[string]HandlerDataFunc) HandlerDataFunc
func NewHandlerDataRenderTemplates(temp *template.Template, fs fs.FS, patterns ...string) HandlerDataFunc // Template
func HandlerDataRenderJSON(ctx Context, data any) error // JSON
func HandlerDataRenderText(ctx Context, data any) error // Text
func HandlerDataRenderNotAcceptable(ctx Context, _ any) error // 406
```

`NewHandlerDataRenders` 函数通过闭包实现动态渲染逻辑，根据 `HeaderAccept` 自动选择合适的渲染函数。
- `renders map[string]HandlerDataFunc`：定义了不同 MIME 类型对应的渲染函数，如果为 `nil`，将使用默认的渲染函数集合。
- 默认使用 `MimeAll` 对应的渲染函数或 `HandlerDataRenderNotAcceptable`，处理无法匹配的情况。
- 根据请求 `HeaderAccept` 字段，从 `renders` 中找到匹配的渲染函数并执行。
- 如果渲染成功或响应体已写入，则返回。否则，尝试下一个可用的渲染函数。

```go
func NewHandlerDataRenders(renders map[string]HandlerDataFunc) HandlerDataFunc {
	if renders == nil {
		renders = mapClone(DefaultHandlerDataRenders)
	}
	render, ok := renders[MimeAll]
	if !ok {
		render = HandlerDataRenderNotAcceptable
	}
	return func(ctx Context, data any) error {
		w := ctx.Response()
		h := w.Header()
		contentType, vary := h[HeaderContentType], h[HeaderVary]

		for _, accept := range strings.Split(ctx.GetHeader(HeaderAccept), ",") {
			name, quality, ok := strings.Cut(strings.TrimSpace(accept), ";")
			if ok && quality == "q=0" {
				continue
			}

			fn, ok := renders[name]
			if ok && fn != nil {
				h.Set(HeaderVary,
					strings.Join(append(vary, HeaderAccept), ", "),
				)
				err := fn(ctx, data)
				// Render is successful if return nil
				// Render is irrevocable if size > 0
				if err == nil || w.Size() > 0 {
					return err
				}
				h[HeaderContentType], h[HeaderVary] = contentType, vary
			}
		}
		return render(ctx, data)
	}
}
```

> [!WARNING]
> 与 `NewHandlerDataBinds` 类似，`NewHandlerDataRenders` 函数也依赖客户端正确设置 `HeaderAccept`，以确定响应数据的返回格式。

`HandlerDataRenderJSON` 函数用于将数据以 JSON 格式响应输出，内部直接调用标准库 `encoding/json` 进行编码。
- 如果请求头未明确声明 `MimeApplicationJSON`，则会对输出内容进行格式化（缩进）渲染；
- 对于非结构化数据（如基础类型或字符串），函数会自动封装附加的请求基础信息，以便调试和查看上下文环境。

```go
func HandlerDataRenderJSON(ctx Context, data any) error {
	renderSetContentType(ctx, MimeApplicationJSONCharsetUtf8)
	switch reflect.Indirect(reflect.ValueOf(data)).Kind() {
	case reflect.Struct, reflect.Map, reflect.Slice, reflect.Array:
	default:
		data = NewContextMessgae(ctx, nil, data)
	}
	encoder := json.NewEncoder(ctx)
	if !strings.Contains(ctx.GetHeader(HeaderAccept), MimeApplicationJSON) {
		encoder.SetIndent("", "\t")
	}
	return encoder.Encode(data)
}
```

例如 `eudore.HandlerDataRenderJSON(ctx, "json message")` 直接渲染字符串：
```json
{
	"time": "2025-07-23 11:31:35.811",
	"host": "124.222.228.11:8083",
	"method": "GET",
	"path": "/search",
	"route": "/search",
	"status": 200,
	"message": "json message"
}
```

使用时无需关注 `Render` 的具体实现细节，通过客户端 `HeaderAccept` 自动选择数据格式。以下是一个示例：

```go
func(ctx eudore.Context) any {
	return &ResponseData{
		...
	}
}
```

## 模板

`html/template` 库是在 `text/template` 库的基础上增加了 HTML 相关的功能，两个库`*Template`对象方法完全一致，
`html/template` 库对内容使用了 HTML 编码和防止XSS攻击。

在 Godoc 中，`html/template` 库并没有说明模板语法。要了解模板语法，需要查看 [text/template 库](https://pkg.go.dev/text/template) 的文档。
在 [html/template 库](https://pkg.go.dev/html/template) 的文档中，仅介绍了与 HTML 相关的内容。

在 `text/template` 对 `Template` 的定义中存在5个属性。
- name 定义了模板名称，使用`New`函数、模板 `define` 指定定义、文件名称这三种方法设置名称。
- parse.Tree 为模板定义的内容解析后的AST树，也就是模板内容。
- common 可以叫做模板组，里面保存了模板组内所有可用的模板和函数。
- leftDelim rightDelim 定义模板的左右分隔符，默认为 `{{ }}`，也可以使用`Delims`方法修改为 `<< >>`

```golang
// src/text/template/template.go
type Template struct {
	name string
	*parse.Tree
	*common
	leftDelim  string
	rightDelim string
}
```

在 `common` 中主要定义了 `tmpl` 和 `execFuncs` 两个map分别用于保存模板和函数。为了保证并发安全，还使用了两个读写锁。

这样当前模板就可以使用 `template` 指令引用其他模板(实现模板嵌套)，或者使用`Lookup`函数查找指定模板。

```golang
type common struct {
	tmpl   map[string]*Template // Map from name to defined templates.
	muTmpl sync.RWMutex         // protects tmpl
	option option
	// We use two maps, one for parsing and one for execution.
	// This separation makes the API cleaner since it doesn't
	// expose reflection to the client.
	muFuncs    sync.RWMutex // protects parseFuncs and execFuncs
	parseFuncs FuncMap
	execFuncs  map[string]reflect.Value
}
```

template库的Parse函数会创建模板和模板组，而Template对象的Parse方法则会创建模板并加入模板组，运行下面代码后输出模板和模组的地址是一样的。

```golang
package main

import (
	"fmt"
	"text/template"
)

func main() {
	text := `Names`
	t1 := template.New("text")
	t2, err1 := t1.Parse(text)
	t3, err2 := t2.Parse(text)
	fmt.Printf("%p %p %p\r\n", t1, t2, t3)
	fmt.Printf("%#v\r\n%#v\r\n%#v\r\n", t1, t2, t3)
	fmt.Println(err1, err2)
}

// Output:
// 0xc000024100 0xc000024100 0xc000024100
// &template.Template{name:"text", Tree:(*parse.Tree)(0xc00008a120), common:(*template.common)(0xc000086000), leftDelim:"", rightDelim:""}
// &template.Template{name:"text", Tree:(*parse.Tree)(0xc00008a120), common:(*template.common)(0xc000086000), leftDelim:"", rightDelim:""}
// &template.Template{name:"text", Tree:(*parse.Tree)(0xc00008a120), common:(*template.common)(0xc000086000), leftDelim:"", rightDelim:""}
// <nil> <nil>
```

在 `net/http` 库使用 `html/template` 渲染模板是可以这样使用：

```golang
func handleView(w http.ResponseWriter, r *http.Request) {
    tmp, err := template.ParseFiles("index.tmpl")
    if err != nil {
        panic(err)
    }
    tmp.Execute(w, "hello world")
}
```

这种方法简单直接，但在每次请求时都需要重新解析模板文件，效率较低。
为了提高效率，可以在程序启动时预先解析模板，并将其缓存起来，以避免每次请求都重新解析模板。

下面是优化后的代码：

```golang
var temps *html.Template
func handleView(w http.ResponseWriter, r *http.Request) {
	tmp := temps.Lookup("view")
	tmp.Execute(w, "hello world")

	// 也可以使用ExecuteTemplate方法直接渲染指定名称模板，模板不存在时panic。
	temps.ExecuteTemplate(w, "view", "hello world")
}

func main() {
	var err error
	temps, err = template.ParseGlob("template/**/*.tmpl")
	if err != nil {
		panic(err)
	}
	http.HandleFunc("/", handleView)
	http.ListenAndServe(":8080", nil)
}
```

`ParseGlob` 加载文件规则参考 `filepath.Glob` 函数，如果使用`go run`启动时 `ParseGlob`找不到文件时，
可以使用`log.Println(os.Getwd())`函数查看是否运行在临时目录，然后使用`os.Chdir`切换回去。

> [!TIP]
> 渲染方法1忽略了 `Lookup` 模板不存在问题和 `Execute` 渲染可能返回错误。
> 由于缓存了模板解析，在开发阶段需要一定的方法来进行重新加载模板。

## 渲染模板

在 `eudore` 框架中，模板渲染是一种 `Render` 实现方式。通过读取请求头中的 `HeaderAccept` 字段，可动态决定返回结构化数据或渲染页面。
该机制还支持特定场景（例如爬虫访问）中将数据接口转化为简易页面形式返回。

`NewHandlerDataRenderTemplates` 提供动态加载模板的功能，并在内部通过 `renderTemplatesData` 函数完成渲染过程。

- `temp *template.Template`：基础模板对象。默认为 `template.New("")`，可手动加载自定义的 [`template.FuncMap`](https://pkg.go.dev/html/template#FuncMap) 
  和 [`template.Template`](https://pkg.go.dev/html/template#Template)，然后传递给函数。
- `fs fs.FS`：若不为空，框架将尝试从该文件系统中加载模板文件，会从 `fs.FS`和系统文件加载两次。
- `patterns ...string`：指定模板文件的匹配模式；可以不设置，使用传入的模板。

模板加载结果：

- **模板解析失败**：任意模板解析错误将直接返回 `error`；
- **从系统文件加载**：每次渲染请求时重新加载模板；若解析失败则返回 `error`，否则继续渲染；
- **仅从 `fs.FS` 加载**：模板在启动时一次性加载，不支持热更新，适合部署环境。

以下是 `NewHandlerDataRenderTemplates` 的实现： 
```go
func NewHandlerDataRenderTemplates(temp *template.Template, fs fs.FS, patterns ...string) HandlerDataFunc {
	if temp == nil {
		temp = template.New("")
	}
	t, reload, err := parseTemplates(temp, fs, patterns)
	if err != nil {
		return func(ctx Context, _ any) error {
			return renderTemplatesError(ctx, err)
		}
	}
	h := templateHeaders()
	if reload && DefaultHandlerDataTemplateReload {
		return func(ctx Context, data any) error {
			t, _, err := parseTemplates(temp, nil, patterns)
			if err != nil {
				return renderTemplatesError(ctx, err)
			}

			return renderTemplatesData(ctx, data, t, h)
		}
	}
	return func(ctx Context, data any) error {
		return renderTemplatesData(ctx, data, t, h)
	}
}
```

`renderTemplatesData` 与其他 `HandlerDataFunc` 渲染方式不同，模板渲染依赖一个 `*template.Template` 对象。
因此在 `renderTemplatesData` 函数中，需要使用 `template.Template` + `模板名称` 的方式加载模板，然后使用该模板渲染数据。

渲染模板时：

1. 获取模板名称参数（`ParamTemplate`）；
2. 若未提供模板名称：
   - 对于 `[]byte`、`string`、或实现 `Stringer` 接口的数据，直接原样返回为纯文本；
   - 其他类型则返回缺少模板名称的错误。
3. 若找不到模板，则返回错误；
4. 从模板集合中查找对应模板并执行渲染；

```go
func renderTemplatesData(ctx Context, data any, temp *template.Template, hr http.Header) error {
	name := ctx.GetParam(ParamTemplate)
	if name == "" {
		var err error
		switch v := data.(type) {
		case []byte:
			renderSetContentType(ctx, MimeTextPlainCharsetUtf8)
			_, err = ctx.Write(v)
		case string:
			renderSetContentType(ctx, MimeTextPlainCharsetUtf8)
			_, err = ctx.WriteString(v)
		case fmt.Stringer:
			renderSetContentType(ctx, MimeTextPlainCharsetUtf8)
			_, err = ctx.WriteString(v.String())
		default:
			return ErrHandlerDataRenderTemplateNeedName
		}
		return err
	}

	t := temp.Lookup(name)
	if t == nil {
		return fmt.Errorf(ErrHandlerDataRenderTemplateNotFound, name)
	}

	// 设置响应头中默认的 Content-Type
	hw := ctx.Response().Header()
	for k, v := range hr {
		if hw.Values(k) == nil {
			hw[k] = v
		}
	}
	return t.Execute(ctx, data)
}
```

如果 `Context` 中未包含 `ParamTemplate` 参数，表示该请求**不支持默认模板渲染**。

`ParamTemplate` 的值可以通过以下方式设置：

- 在注册路由时显式指定；
- 在请求处理流程中动态赋值；
- 也可以将 `ParamTemplate` 映射为其他具备唯一性的参数（如 `route`、`action` 等），以复用这些标识作为模板名称。

以下是将模板渲染功能添加到应用的示例：

```go
app := eudore.NewApp()
app.SetValue(eudore.ContextKeyRender, eudore.NewHandlerDataRenders(
	eudore.MimeAll:                 eudore.HandlerDataRenderJSON,
	eudore.MimeApplicationJSON:     eudore.HandlerDataRenderJSON,
	eudore.MimeTextHTML:            eudore.NewHandlerDataRenderTemplates(nil, nil),
))
app.SetValue(eudore.ContextKeyContextPool, eudore.NewContextBasePool(app))
```

> [!TIP]
> `NewHandlerDataRenderTemplates` 参数为空，仅加载了框架内置模板内容。

在 `NewHandlerDataRenders` 函数中，`MimeTextHTML` 的处理使用了模板渲染函数 `NewHandlerDataRenderTemplates`，其他格式渲染数据都选择了 `HandlerDataRenderJSON`。

通过上述方式将模板作为 `Render` 使用。为了支持**动态加载模板**，引入了额外的处理逻辑。

如需简化实现，可以自定义一个更轻量的 `renderTemplatesData` 函数，专注于固定模板渲染逻辑。
也可以根据实际需求修改现有逻辑，或组合使用其他模板引擎，实现更灵活的渲染方式。

# HandlerExtender

`HandlerExtender` 定义了一个函数扩展机制，用于将任意类型的对象转换为 `HandlerFuncs`，
实现思路为根据对象类型自动选择闭包函数，转换为`HandlerFuncs`，其闭包逻辑封装通用行为。
**虽然功能强大，但需要慎用，以免导致管理混乱**。框架默认提供了三种实现：`Base`、`Warp` 和 `Tree`。  

- `NewHandlerExtenderBase`：提供函数扩展的基本实现，负责注册扩展函数并创建对应的 `HandlerFuncs`。
- `NewHandlerExtenderWarp`：支持函数扩展的链式封装，当无法创建 `HandlerFuncs` 时，自动调用上一级 `HandlerExtender` 进行处理。
- `NewHandlerExtenderTree`：基于路径树的函数扩展封装，通过路径匹配选择适用的 `HandlerExtender` 以实现针对性扩展。
- `NewHandlerExtender`：该函数返回 `NewHandlerExtenderBase`，但是加载了框架内置的默认转换函数。

```go
type HandlerExtender interface {
	// The RegisterExtender method registers the converts func of HanderFunc.
	//
	// The converts function type must be func(Type) [HandlerFunc] or
	// func(string, Type) HandlerFunc,
	// Type is a func or interface.
	//
	// If you register an interface type,
	// [CreateHandlers] will determine the implementation interface.
	RegisterExtender(path string, fn any) error

	// The CreateHandlers method converts any func to [HandlerFuncs]
	CreateHandlers(path string, data any) []HandlerFunc

	// List method displays all registered extensions
	List() []string
}
```

- **RegisterExtender**： 注册一个请求上下文处理转换函数：
  - 参数必须是一个函数。
  - 该函数的参数类型必须是函数、接口或指针类型之一，返回值必须为 `HandlerFunc`。
  - 支持为多个接口类型注册转换函数。如果类型实现了多个接口，会按注册顺序依次检测是否实现某个接口。
  - 示例：  
    `func(func(...)) HandlerFunc`  
    `func(http.Handler) HandlerFunc`
- **CreateHandlers**： 根据注册的扩展函数，将 `any` 类型的对象转换为 `HandlerFuncs` 类型。
- **List**： 返回所有注册的扩展函数的路径和类型，便于查看和管理。

相比其他框架中固定的处理函数类型，`eudore` 支持任意处理函数，只需额外注册转换函数即可将任意对象转换为 `eudore.HandlerFunc`，从而大大提高了灵活性和可扩展性。  
在路由器空处理的 `benchmark` 测试中，因处理闭包函数转换导致的性能损耗低于 1%。  

example：

```go
func main() {
	app := eudore.NewCore()
	// 注册带有错误处理的函数
	app.GetFunc("/check", func(ctx eudore.Context) error {
		if len(ctx.GetQuery("value")) > 3 {
			return fmt.Errorf("value is %s len great 3", ctx.GetQuery("value"))
		}
		return nil
	})
	// 注册返回数据的函数
	app.GetFunc("/data", func(ctx eudore.Context) interface{} {
		return map[string]string{
			"a": "1",
			"b": "2",
		}
	})
	// 启动服务器
	app.Listen(":8080")
	app.Run()
}
```

> [!IMPORTANT]
> `HandlerExtender` 部分文档仅介绍最基本内容，详细请阅读代码获得使用方式。

## 实现自定义扩展函数

如果使用请求上下文扩展机制，可以自己创建一个自定义的请求上下文类型。

以下示例中，`MyContext` 额外实现了一个 `Hello` 方法，并使用 `eudore.RegisterHandlerExtend` 注册了一个转换函数。  

1. 定义一个闭包函数 `func(fn func(MyContext)) eudore.HandlerFunc`，将 `MyContext` 类型的处理函数转换为 `eudore.HandlerFunc`。
2. 使用 `eudore.RegisterHandlerExtend` 注册转换函数，使框架能够识别自定义的 `MyContext`。
3. 在路由中直接使用自定义的 `MyContext` 处理函数。

```go
type MyContext struct {
	baseContext
}
type baseContext eudore.Context

func (ctx MyContext) Hello() {
	ctx.WriteString("hellp")
}

func main() {
	app := eudore.NewCore()
	app.AddHandlerExtend(func(fn func(MyContext)) eudore.HandlerFunc {
		return func(ctx eudore.Context) {
			fn(MyContext{ctx})
		}
	})
	app.AddHandlerExtend(func(fn func(MyContext) error) eudore.HandlerFunc {
		return func(ctx eudore.Context) {
			err := fn(MyContext{ctx})
			if err != nil {
				ctx.Fatal(err)
			}
		}
	})
	app.GetFunc("/*", func(ctx MyContext) {
		ctx.Hello()
	})
}
```

> [!TIP]
> 默认情况下，仅允许扩展函数和接口类型，其他类型的扩展被禁用，但可以通过配置解除限制。
> 自定义的 MyContext 可以通过修改 App.ContextPool 来实现复用，在类型转换时仅通过断言进行处理，从而提高性能和代码简洁性。

## Name

由于 `HandlerExtender` 的设计机制，可以将任意类型（`any`）对象扩展为 `HandlerFunc`。
扩展后的闭包函数，其名称通过 `runtime.FuncForPC().Name()` 获取，通常会显示为闭包函数本身的名称。

例如：

```go
	fn := http.Dir(".")
	fmt.Println(runtime.FuncForPC(reflect.ValueOf(eudore.NewHandlerFileSystem(fn)).Pointer()).Name())
	fmt.Println(eudore.DefaultHandlerExtender.CreateHandlers("", fn)[0])
	fmt.Println(eudore.DefaultHandlerExtender.CreateHandlers("", http.NotFound)[0])
```

输出结果：

```text
main.main.NewHandlerFileSystem.func8
net/http.FileSystem(NewHandlerFileSystem)
net/http.NotFound(NewHandlerHTTPFunc2)
```

- 直接打印闭包函数时，显示为其真实的闭包名，无法进行函数区分。
- 使用 `HandlerExtender` 包装后，名称格式为：`类型名称(闭包函数名)` `原始函数名(闭包函数名)`，更具可读性。

这种命名优化是通过 [unsafe](https://pkg.go.dev/unsafe) 包访问函数内部结构和内存布局实现的，尽可能还原函数的来源与封装结构。但仍有部分函数未正确解析或还原其名称。

> [!TIP]
> 函数类型的闭包在显示时会保留其原始函数名称；非函数类型的闭包则显示其类型名称，例如：`embed.FS(NewHandlerFileEmbed.NewHandlerFileSystem)`。

以下为函数和反射方法的底层内存布局定义(存在个人修改)：

```go
// runtime/runtime2.go
type funcval struct {
	// type params, here is 16bit
	fn uintptr
	// variable-size, fn-specific data here
}

// reflect/makefunc.go
type methodValue struct {
	_      [4]uintptr
	method int
	rcvr   Value
}
```

[eudore-context]: zh-eudore-context.md
[eudore-context-pool]: zh-eudore-context.md#newcontextbasepool.md