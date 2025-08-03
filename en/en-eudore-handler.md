# Eudore Handler

`HandlerFunc` defines the type of an HTTP request handler that receives a `Context` parameter.
Its main implementation is located in `handler.go`.

Standard handler definition:

```go
// HandlerFunc is a function that processes a Context.
type HandlerFunc func(Context)

// HandlerFuncs is a collection of HandlerFunc, representing multiple request handlers.
type HandlerFuncs = []HandlerFunc
```

`HandlerFunc` is one of the core concepts in the `eudore` framework,
similar to `http.HandlerFunc` in the standard library,
but it provides a more powerful and flexible context system.
With the rich set of methods offered by `Context`, developers can easily read parameter,
data processing, logger, response render, and more.
For detailed functionality, see [Context][eudore-context].

Below is a typical example of a `HandlerFunc`:

```go
func MyHandler(ctx Context) {
	// Get a request parameter
	name := ctx.GetParam("name")
	// Set the response
	ctx.Render(map[string]string{"hello": name})
}
```

## Built-in Handlers

The framework includes a set of built-in `Handler` functions for handling common HTTP scenarios.
These can be used directly or overridden with custom logic:

```go
func HandlerEmpty(Context)
func HandlerEvent(ctx Context)
func HandlerMethodTrace(ctx Context)
func HandlerRouter403(ctx Context)
func HandlerRouter404(ctx Context)
func HandlerRouter405(ctx Context)
```

- `HandlerEmpty`: An empty handler that performs no action. Useful as a placeholder or for default registration.
- `HandlerEvent`: Handles Server-Sent Events (SSE) handshakes, returns the handshake response, and adjusts connection timeout.
- `HandlerMethodTrace`: Provides a default response for the standard HTTP TRACE method, useful for client-side request diagnostics.
- `HandlerRouter403`: The default `403 Forbidden` handler, used when access is denied or permissions are insufficient.
- `HandlerRouter404`: The default `404 Not Found` handler, called when no route is matched.
- `HandlerRouter405`: The default `405 Method Not Allowed` handler, 
  triggered when a route exists but the HTTP method is not supported, returned `HeaderAllow`.

## Static File Handler

The framework does not provide a fixed API for static files,
but it offers the following functions to create flexible and composable static file `HandlerFunc` handlers:

```go
type HandlerFunc
	func NewHandlerFileSystems(dirs ...any) HandlerFunc
	func NewHandlerFileEmbed(fs embed.FS) HandlerFunc
	func NewHandlerFileIOFS(fs iofs.FS) HandlerFunc
	func NewHandlerFileSystem(fs http.FileSystem) HandlerFunc
```

These functions ultimately convert a `directory`, `io/fs.FS`,
or `http.FileSystem` into a unified [http.FileSystem](https://pkg.go.dev/net/http#FileSystem) interface,
and return a handler function that supports static file access.
Its behavior is similar to [http.FileServer](https://pkg.go.dev/net/http#FileServer),
but with the following enhancements and adjustments:

- Uses `http.ServeContent` to serve content, supporting `304 Not Modified` caching and `Range` for resumable downloads;
- **Does not** perform automatic redirection to `index.html` (accessing a directory won’t automatically serve index);
- If the parameter `autoindex=true` is present (checked via `ctx.GetParam("autoindex")`), directory browsing is enabled;
- For embedded resources (example `embed.FS`), handles default empty `ModTime()` values to enable browser caching;

Note that `NewHandlerFileEmbed` and `NewHandlerFileSystem` do not need to be called directly,
these are automatically invoked by the default `HandlerExtender`,
which converts `iofs.FS` and `http.FileSystem` into `HandlerFunc` automatically.
You can use `NewHandlerFileSystems` as a unified to handle all static file responses.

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
> `NewHandlerFileEmbed` and `NewHandlerFileIOFS` provide identical functionality; 
  only the function names differ for clarity.
> When you use cluster deployment, use `embed`, 
  you need to configure the same `DefaultHandlerEmbedTime` value using environment variables.

The `NewFileSystems` function merges multiple file systems.
It accepts any number of arguments and combines them into a prioritized `http.FileSystem`:

- `string`: If the corresponding directory exists, it is converted to `http.Dir`;
- `io/fs.FS` or `embed.FS`: Wrapped using `http.FS`;
- `http.FileSystem`: Used directly as-is;
- `fileSystems`: Merges multiple existing file systems.

It also supports custom implementations of the `http.FileSystem` interface,
allowing users to replace or extend the default file system logic.
By injecting a custom file system, you can implement features like **virtual directories**,
**embedded resources**, or **access control**.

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

// Route registration
app.GetFunc("/static/* autoindex=true", NewHandlerFileSystems(staticFS, "static/dir1", "static/dir2"))
```

For example, you can support both a local directory and an `iofs.FS`:
During development, static resources are loaded from the local directory.
In deployment, if the directory does not exist, it automatically falls back to use embedded resources from `iofs.FS`.

> [!WARNING]
> When `autoindex=true` is enabled and multiple file systems are used via `NewHandlerFileSystems`,
> if the target directory exists in more than one `http.FileSystem`, 
  **only the first successfully opened directory** will be displayed in the listing.

# HandlerDataFunc

```go
type HandlerDataFunc = func(Context, any) error
```

The `HandlerDataFunc` defines a data processing function for request contexts, with the following core processing steps:

- **Composition**: Combines the following steps to build a complete handler pipeline.
- **Bind**: Binds HTTP request parameters and body content to a specified struct or map.
- **Validate**: Validates the bound object to ensure it meets expected rules or constraints.
- **Filter**: Executes filter functions before render to remove fields that are unnecessary or unauthorized.
- **Render**: Renders the processed data in a specified format (JSON, HTML, etc.).

Additionally, you can use or implement custom processing functions to meet specific requirements.

## Reset the ContextPool

When you modify the `HandlerDataFunc` implementation,
you must reset the `ContextPool` to ensure that the new `HandlerDataFunc` is used.
Refer to the [NewContextBasePool][eudore-context-pool] for proper configuration of the `ContextPool`.

You can customize data processing functions using the following steps:

1. Use `app.SetValue` to assign the data processing functions to keys such as `ContextKeyBind` and `ContextKeyRender`.
2. Then, reset the request context pool using `ContextPool`.
3. Inside `NewContextBasePool`, these values will be retrieved from the context environment to initialize the context pool.

Example code:

```go
app := eudore.NewApp()
app.SetValue(eudore.ContextKeyBind, eudore.BindJSON)
app.SetValue(eudore.ContextKeyRender, eudore.RenderJSON)
app.SetValue(eudore.ContextKeyContextPool, eudore.NewContextBasePool(app))
```

From then on, the new `HandlerDataFunc` will be used during request handling.

## Composition

The `NewHandlerDataFuncs` function can be used to compose multiple data processing functions.
These functions are executed sequentially until one of them returns an error.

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

## Bind

`Bind` binds the request data to a specified data structure.
By default, it supports bind for the following data formats:
```go
func NewHandlerDataBinds(binds map[string]HandlerDataFunc) HandlerDataFunc
func HandlerDataBindForm(ctx Context, data any) error // Form
func HandlerDataBindJSON(ctx Context, data any) error // JSON
func HandlerDataBindURL(ctx Context, data any) error // URL
func HandlerDataBindXML(ctx Context, data any) error // XML
```

The `NewHandlerDataBinds` function implements dynamic bind logic using a closure.
It automatically selects the corresponding bind function based on the request’s `HeaderContentType`:

- You can provide a custom `map` that maps different `Content-Type` values to their respective bind functions.
- Based on the `HeaderContentType` of the request, it selects the matching bind function from `binds`. 
  For example, `MimeApplicationJSON` uses `HandlerDataBindJSON` by default.
- For requests without a body (such as `GET` or `HEAD`), `HeaderContentType` returns an empty string. 
  In this case, the function mapped to `binds[""]` is used, which defaults to `HandlerDataBindURL`.
- For requests with a body, you can use `NewHandlerDataFuncs` to compose the `BindURL` function, 
  enforcing URI parameter parsing even when the request body exists.
- If no matching bind function is found, a `415 StatusUnsupportedMediaType` error is returned, 
  and the supported MIME types are logged.
- You can also implement a custom `Bind` handler and assign it to the App’s context using `SetValue`, 
  then configure it through `NewContextBasePool` to override the default bind logic.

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
> The `NewHandlerDataBinds` function automatically selects the appropriate data bind method based on `HeaderContentType`.
> It requires proper negotiation with the client regarding the data transmission format,
> and the `HeaderContentType` header must be set in the request to indicate the format.

`HandlerDataBindURL` parses URL query parameters and populates the results into the `data` object.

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

The `HandlerDataBindJSON` function directly uses the standard library’s [encoding/json](https://pkg.go.dev/encoding/json#NewDecoder)
to decode the request body and bind the JSON data to the `data` object.

```go
func HandlerDataBindJSON(ctx Context, data any) error {
	return json.NewDecoder(ctx).Decode(data)
}
```

There’s no need to worry about the internal implementation of `Bind`; simply call it to perform the bind.
Clients can submit data in various formats, and the format is described via the `HeaderContentType` header.
Here’s an example:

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

By calling the `ctx.Bind` method, developers can easily bind request data to the target data.

## Validate

`Validate` is used to verify the data bound from a request, and it is typically executed after a successful `Bind`.
By default, `eudore.Context` does not provide a direct API for validation.
Instead, validation logic is implemented by composing data processing functions.

Here is an example that combines [Bind] and [Validate] functions:

```go
app := eudore.NewApp()
app.SetValue(eudore.ContextKeyBind, eudore.NewHandlerDataFuncs(
	eudore.NewHandlerDataBinds(nil),
	eudore.NewHandlerDataValidate(),
	eudore.NewHandlerDataValidateStruct(app),
))
app.SetValue(eudore.ContextKeyContextPool, eudore.NewContextBasePool(app))
```

- `eudore.NewHandlerDataBinds`: Handles the bind logic for request data.
- `eudore.NewHandlerDataValidate`: The first validation function.
- `eudore.NewHandlerDataValidateStruct`: A second validation function.
- These are composed together using `NewHandlerDataFuncs`, 
  allowing `ContextKeyBind` to complete both data bind and validation in a single call chain.

This validation design, enabled by `NewHandlerDataFuncs`,
allows custom data processing logic to be inserted into the chain to meet various requirements.

> [!WARNING]
> This validation mechanism is used less frequently and may not be stable, 
  but it does support integration with custom validators.

The `NewHandlerDataValidate` function provides general-purpose validation logic.
It checks whether the given object or collection of objects implements the `Validate(ctx context.Context) error` interface:

- If the object implements this interface, it directly calls its `Validate` method;
- If the object is a slice or array, it checks whether each element implements `Validate`, and validates them one by one;
- If any element fails validation, that error is returned immediately;
- If no elements implement `Validate`, it returns `nil`, indicating no validation is required or validation is successful.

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

The `NewHandlerDataValidateStruct` function is **unreliable** and only supports validation of struct types or pointers to structs.
Its design is based on the following approach:

- Parse struct field `tags` to extract validation rules;
- Use `FuncCreator` to generate validation functions corresponding to those rules;
- Apply all matching rules to each field sequentially for validation.

## Filter

The filter mechanism works similarly to bind and is implemented by composing `Render` functions.
However, due to the potential complexity it introduces, the use of filter is **not recommended**.

It is intended to modify response data, such as by removing sensitive fields.

## Render

`Render` is used to return data to the client in the format specified by the request.
It selects the render format based on the `Accept` header in the request.
The supported formats can be extended via custom implementations.

```go
func NewHandlerDataRenders(renders map[string]HandlerDataFunc) HandlerDataFunc
func NewHandlerDataRenderTemplates(temp *template.Template, fs fs.FS, patterns ...string) HandlerDataFunc // Template
func HandlerDataRenderJSON(ctx Context, data any) error // JSON
func HandlerDataRenderText(ctx Context, data any) error // Text
func HandlerDataRenderNotAcceptable(ctx Context, _ any) error // 406
```

The `NewHandlerDataRenders` function implements dynamic render logic using a closure,
automatically selecting the appropriate render function based on the `HeaderAccept`.

- `renders map[string]HandlerDataFunc`: Defines render functions for different MIME types. 
  If `nil`, the default render function set will be used.
- By default, the function mapped to `MimeAll` or `HandlerDataRenderNotAcceptable` is used to handle unmatched formats.
- Based on the `HeaderAccept` value from the request, a matching render function is looked up in `renders` and executed.
- If render succeeds or the response body has already been written, it returns. Otherwise, it tries the next available render function.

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
> Similar to `NewHandlerDataBinds`, the `NewHandlerDataRenders` function also depends 
on the client correctly setting the `HeaderAccept` header to determine the response format.

The `HandlerDataRenderJSON` function is used to output data in JSON format.
Internally, it directly calls the standard library’s `encoding/json` for encoding.

- If the request header does not explicitly declare `MimeApplicationJSON`, the output will be rendered in a formatted (indented) style;
- For non-structured data (such as basic types or string), 
  the function automatically wraps it with basic request information to aid in debugging and context inspection.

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

For example, `eudore.HandlerDataRenderJSON(ctx, "json message")` directly renders a string as JSON:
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

When using it, there's no need to worry about the implementation details of `Render`.
The appropriate data format is automatically selected based on the client's `HeaderAccept` header.
Here’s an example:

```go
func(ctx eudore.Context) any {
	return &ResponseData{
		...
	}
}
```

## 模板

The `html/template` package is built on top of the `text/template` package, adding HTML-specific functionality.
Both packages have identical `*Template` object methods, but `html/template` automatically applies HTML encoding to prevent XSS attacks.

In the GoDoc, the `html/template` package does not document the full template syntax.
To learn about the syntax, refer to the [text/template](https://pkg.go.dev/text/template).
The [html/template](https://pkg.go.dev/html/template) only covers HTML-specific features.

In `text/template`, the `Template` type defines five key fields:

- `name`: The name of the template, set via the `New` function, the `define` directive, or the file name.
- `parse.Tree`: The AST of the parsed template content.
- `common`: Represents the template group, storing all available templates and functions.
- `leftDelim` and `rightDelim`: The delimiters used in the template syntax, defaulting to `{{ }}`. 
  These can be changed using the `Delims` method (to `<< >>`).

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

Inside the `common` struct, the `tmpl` and `execFuncs` maps are used to store templates and functions, respectively.
To ensure concurrency safety, two read-write locks are used.

This setup allows the current template to reference others using the `template` directive (template nesting),
or to look them up with the `Lookup` function.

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

The `Parse` function in the `template` package creates a template and its associated template group,
while the `Parse` method on a `Template` object creates a template and adds it to the existing group.
After running the code below, you’ll find that the addr of the template and the group are the same.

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

In the `net/http` package, you can use `html/template` to render templates like this:

```golang
func handleView(w http.ResponseWriter, r *http.Request) {
    tmp, err := template.ParseFiles("index.tmpl")
    if err != nil {
        panic(err)
    }
    tmp.Execute(w, "hello world")
}
```

This approach is simple and straightforward,
but it re-parses the template file on every request, which is inefficient.

To improve performance, you can pre-parse templates at program startup and cache them for reuse.
Here is the optimized version:

```golang
var temps *html.Template
func handleView(w http.ResponseWriter, r *http.Request) {
	tmp := temps.Lookup("view")
	tmp.Execute(w, "hello world")

	// you can also use the ExecuteTemplate method to directly render a template by its name.
	// if the template does not exist, it will trigger a panic.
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

`ParseGlob` uses file matching rules similar to the `filepath.Glob` function.
If `ParseGlob` fails to find files when using `go run`, you can check your working directory with `log.Println(os.Getwd())`,
and use `os.Chdir` to change back to the correct project directory if needed.

> [!TIP]
> The basic render method ignores issues like missing templates in `Lookup` and possible errors from `Execute`.
> Since templates are cached after parsing, you’ll need a way to reload them during development.

## Template Render

In the `eudore` framework, template render is a form of `Render` implementation.
By reading the `HeaderAccept` value from the request header, 
the framework can dynamically decide whether to return structured data or render an HTML page.
This mechanism also supports scenarios such as crawler access, where API data can be returned as a simplified web page.

`NewHandlerDataRenderTemplates` enables dynamic template loading and uses the internal `renderTemplatesData` function to perform the render.

- `temp *template.Template`: The base template object. It defaults to `template.New("")`, but you can manually load a custom 
  [`template.FuncMap`](https://pkg.go.dev/html/template#FuncMap) and [`template.Template`](https://pkg.go.dev/html/template#Template), 
  then pass it to the function.
- `fs fs.FS`: If provided, the framework will attempt to load template files from this file system. 
  It attempts loading from both `fs.FS` and the local file system.
- `patterns ...string`: Specifies template file matching patterns; if omitted, the passed template object is used.

Template Loading Behavior:
- **Template Parsing Failure**: If any template fails to parse, an `error` is returned immediately.
- **System File Loading**: Templates are reloaded on each render request; if parsing fails, an `error` is returned; otherwise, render proceeds.
- **Loading Only from `fs.FS`**: Templates are loaded once at startup. Hot reloading is not supported ideal for deployment environments.

Here is the implementation of `NewHandlerDataRenderTemplates`:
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

`renderTemplatesData` differs from other `HandlerDataFunc` renderers in that it depends on a `*template.Template` object.
In `renderTemplatesData`, you need to use `template.Template` + `template name` to load the template,
and then use that template to render the data.

render Flow:
1. Retrieve the template name from the `ParamTemplate` parameter.
2. If no template name is provided:
   - For types like `[]byte`, `string`, or values implementing the `Stringer` interface, the raw value is returned as plain text;
   - Other types return an error indicating a missing template name.
3. If the template is not found, return an error.
4. If found, locate it in the template collection and render it with the provided data.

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

	// set the default Content-Type in the response header
	hw := ctx.Response().Header()
	for k, v := range hr {
		if hw.Values(k) == nil {
			hw[k] = v
		}
	}
	return t.Execute(ctx, data)
}
```

If `ParamTemplate` is not present in the `Context`, the request is **not eligible for default template render**.

You can assign `ParamTemplate` in the following ways:

- Explicitly during route registration;
- Dynamically within the request handling flow;
- Map `ParamTemplate` to other unique parameters (like `route`, `action`, etc.) for reuse as template names.

Example: Adding Template render to Your App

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
> If no arguments are provided to `NewHandlerDataRenderTemplates`, it only loads the built-in templates from the framework.

In the `NewHandlerDataRenders` function, the `MimeTextHTML` type is handled using the `NewHandlerDataRenderTemplates` renderer.
Other formats default to `HandlerDataRenderJSON`.

This approach integrates template render as part of the `Render` system.
To support **dynamic template loading**, additional logic is introduced.

For a simpler implementation, you can create a lightweight version of `renderTemplatesData` focused on render with fixed templates.
You can also customize the logic or combine other template engines to enable more flexible render strategies.

# HandlerExtender

`HandlerExtender` defines a function extension mechanism for converting any types into `HandlerFuncs`.
The core idea is to automatically choose closure functions based on object types and convert them into `HandlerFuncs`,
encapsulating common behavior in closures.
**Although powerful, it should be used with caution to avoid management complexity.**
The framework provides three default implementations: `Base`, `Warp`, and `Tree`.

- `NewHandlerExtenderBase`: Provides the basic function extension implementation. 
  Responsible for registering extension functions and generating the corresponding `HandlerFuncs`.
- `NewHandlerExtenderWarp`: Supports chained extensions. If it cannot create `HandlerFuncs`, 
  it will automatically fall back to the parent `HandlerExtender` for handling.
- `NewHandlerExtenderTree`: Path-tree-based function extension. 
  It selects the applicable `HandlerExtender` based on path matching to achieve targeted extension.
- `NewHandlerExtender`: Returns `NewHandlerExtenderBase`, 
  but with the framework’s built-in default conversion functions preloaded.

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

- **RegisterExtender**: Registers a conversion function for handling request context:
  - The parameter must be a function.
  - The function's in parameter types must be one of: function, interface, or pointer; and it must return a `HandlerFunc`.
  - Supports registering conversion functions for multiple interface types. 
    If a type implements multiple interfaces, they will be checked in registration order.
  - Example:  
    `func(func(...)) HandlerFunc`  
    `func(http.Handler) HandlerFunc`
- **CreateHandlers**: Converts an object of type `any` into `HandlerFuncs` based on registered extension functions.
- **List**: Returns all registered extension function paths and types, which helps with inspection and management.

Compared to other frameworks that use fixed handler function types, `eudore` supports any handler functions.
You only need to register a conversion function to transform any object into a `eudore.HandlerFunc`,
significantly enhancing flexibility and extensibility.
In a router-benchmark test without handlers, the performance overhead from closure conversion was under 1%.

example：

```go
func main() {
	app := eudore.NewCore()
	// registering a function with error handling
	app.GetFunc("/check", func(ctx eudore.Context) error {
		if len(ctx.GetQuery("value")) > 3 {
			return fmt.Errorf("value is %s len great 3", ctx.GetQuery("value"))
		}
		return nil
	})
	// register a function that returns data
	app.GetFunc("/data", func(ctx eudore.Context) interface{} {
		return map[string]string{
			"a": "1",
			"b": "2",
		}
	})
	// start the server
	app.Listen(":8080")
	app.Run()
}
```

> [!IMPORTANT]
> The `HandlerExtender` documentation only covers the basics. Please refer to the source code for detailed usage.

## Implementing Custom Extension Functions

If you're using the request context extension mechanism, you can define your own custom request context type.

In the following example, `MyContext` implements an additional `Hello` method and registers a conversion function using `eudore.RegisterHandlerExtend`.

1. Define a closure function `func(fn func(MyContext)) eudore.HandlerFunc` to convert handlers with `MyContext` into `eudore.HandlerFunc`.
2. Use `eudore.RegisterHandlerExtend` to register the conversion function so the framework can recognize the custom `MyContext`.
3. Directly use custom `MyContext` handlers in your routes.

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
> By default, only function and interface types are allowed for extension. Other types are disabled but can be enabled via configuration.
> The custom `MyContext` can be reused by modifying `App.ContextPool`, 
  and type conversion is done using type assertions, improving both performance and code simplicity.

## Name

Thanks to the design of `HandlerExtender`, any type object can be extended into a `HandlerFunc`.
For the resulting closure function, its name is obtained via `runtime.FuncForPC().Name()`,
which typically returns the name of the closure function itself.

example:
```go
	fn := http.Dir(".")
	fmt.Println(runtime.FuncForPC(reflect.ValueOf(eudore.NewHandlerFileSystem(fn)).Pointer()).Name())
	fmt.Println(eudore.DefaultHandlerExtender.CreateHandlers("", fn)[0])
	fmt.Println(eudore.DefaultHandlerExtender.CreateHandlers("", http.NotFound)[0])
```

Output:
```text
main.main.NewHandlerFileSystem.func8
net/http.FileSystem(NewHandlerFileSystem)
net/http.NotFound(NewHandlerHTTPFunc2)
```

- When printing a closure function directly, it shows the actual closure name, making it hard to distinguish functions.
- After being wrapped by `HandlerExtender`, the name format becomes: `TypeName(ClosureName)` or `OriginalFuncName(ClosureName)`, 
  making it more readable.

This naming optimization is implemented using the [unsafe](https://pkg.go.dev/unsafe) package to access 
internal structures and memory layouts of functions.
It aims to restore the function's origin and wrapping structure as accurately as possible.
However, some functions may still fail to be correctly parsed or restored.

> [!TIP]
> Closures of function types retain their original function names when displayed; 
  closures of non-function types will display their type name, such as: `embed.FS(NewHandlerFileEmbed.NewHandlerFileSystem)`.

Below is the memory layout definition of functions and reflection methods (with personal modifications):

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