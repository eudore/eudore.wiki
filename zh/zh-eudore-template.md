# Render Template

## html模板简述

`html/template` 库是在 `text/template` 库的基础上增加了 HTML 相关的功能，两个库`*Template`对象方法完全一致，`html/template` 库对内容使用了 HTML 编码和防止XSS攻击。

在 Godoc 中，`html/template` 库并没有说明模板语法。要了解模板语法，需要查看 [text/template 库](https://pkg.go.dev/text/template) 的文档。在 [html/template 库](https://pkg.go.dev/html/template) 的文档中，仅介绍了与 HTML 相关的内容。

在 `text/template` 对 `Template` 的定义中存在5个属性。
- name 定义了模板名称，使用`New`函数、模板 `define` 指定定义、文件名称这三种方法设置名称。
- Tree 为模板定义的内容解析后的AST树，也就是模板内容。
- leftDelim rightDelim 定义模板的左右分隔符，默认为 `{{ }}`，也可以使用`Delims`方法修改为 `<< >>`
- common 可以叫做模板组，里面保存了模板组内所有可用的模板和函数。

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

template库的Parse函数会创建模板和模板组，而Template对象的Parse方法则会创建模板并加入模板组。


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
// 0xc000024080 0xc000024080 0xc000024080
// <nil> <nil>
```

## 标准库下使用模板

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

### 优化模板渲染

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

> 渲染方法1忽略了 `Lookup` 模板不存在问题和 `Execute` 渲染可能返回错误。

> `ParseGlob` 加载文件规程参考 `filepath.Glob` 函数，如果使用`go run`启动时 `ParseGlob`找不到文件时，可以使用`log.Println(os.Getwd())`函数查看是否运行在临时目录，然后使用`os.Chdir`切换回去。

> 由于缓存了模板解析，在开发阶段需要一定的方法来进行重新加载模板。

## Render Template

在eudore `Context` 中没有 `Template` 相关方法，默认使用 `Render` 调用 `RendexxxxxrHTML` 实现模板渲染。

因为请求是 `Accept: text/html` 时返回html，`Accept: application/json` 时返回JSON数据，两种请求数据相同，只是数据返回格式不同，因此将模板渲染作为`Render`实现之一。

使用 `Render` 实现 `NewHandlerDataRenderTemplates` 时也借助了 `Render` 机制，请求处理函数仅返回数据，不需要处理模板在 `Lookup` 和 `Execute` 时返回的错误。

### NewHandlerDataRenderTemplates

NewHandlerDataRenderTemplates函数从os和iofs同时加载路径pattrens到基础模板。

解析存在三种结果
- cong从文件加载模板，此时reload是true，如果dhdtr也是true就会启用模板自动加载。
- 如果不自动加载模板，解析结果是error，hdf不渲染数据返回模板错误。
- 如果不自动加载模板，解析正常，那么hdf执行正常模板渲染过程。


### NewHandlerDataRenderTemplates

`NewHandlerDataRenderTemplates` 函数用于从 `os` 和 `io/fs` 同时加载路径模式（patterns）到基础模板中。

解析结果有三种情况：  
1. **从文件加载模板**  
   - 如果 `reload` 为 `true`，且 `dhdtr` 也为 `true`，则启用模板的自动加载功能。  

2. **解析失败**  
   - 如果模板未启用自动加载且解析结果为 `error`，`hdf` 不会渲染数据，而是直接返回模板错误。

3. **解析成功**  
   - 如果模板未启用自动加载且解析成功，`hdf` 将执行正常的模板渲染过程。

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

模板解析



```go
func parseTemplates(temp *template.Template, fs fs.FS, patterns []string,
) (*template.Template, bool, error) {
	temp, err := temp.Clone()
	if err != nil {
		return nil, false, err
	}
	size0 := len(temp.Templates())
	if fs != nil && len(patterns) > 0 {
		_, err := temp.ParseFS(fs, patterns...)
		if err != nil {
			return nil, false, err
		}
	}

	size1 := len(temp.Templates())
	for i := range patterns {
		names, err := filepath.Glob(patterns[i])
		if err != nil {
			return nil, false, err
		}
		if len(names) > 0 {
			_, err = temp.ParseFiles(names...)
			if err != nil {
				return nil, false, err
			}
		}
	}
	size2 := len(temp.Templates())

	if patterns != nil && size0 == size2 {
		dir, _ := os.Getwd()
		return nil, false, fmt.Errorf(ErrHandlerDataRenderTemplateNotLoad,
			dir, patterns,
		)
	}

	// append default template
	for _, t := range DefaultHandlerDataRenderTemplateAppend.Templates() {
		if temp.Lookup(t.Name()) == nil {
			_, _ = temp.AddParseTree(t.Name(), t.Tree)
		}
	}
	return temp, size1 != size2, nil
}
```

模板渲染

### eudore.App使用模板

在默认Render时请求为`Accept: text/html`就会调用`RenderHTML`。

模板名称可以设置在路由默认参数，也可以调用 `SetParam` 方法设置模板名称。

```golang
func handleView(ctx eudore.Context) any {
	ctx.SetParam("template","index")
	return map[string]any{}
}

app.SetValue(eudore.ContextKeyTemplate, template.Must(template.ParseGlob("template/**/*.tmpl")))
app.GetFunc("/index/* template=index", handleView)
```

这个例子运行时，`Accept: text/html`请求返回渲染后html，`Accept: application/json`请求返回json格式数据。

### RenderHTML 实现

例如一个正常JSON渲染，仅需要io.Writer和data即可。

```golang
func RenderJSON(ctx Context, data any) error {
	renderSetContentType(ctx, MimeApplicationJSONCharsetUtf8)
	encoder := json.NewEncoder(ctx)
	// ...
	return encoder.Encode(data)
}
```

但是HTML渲染需要 `*template.Template` 来执行渲染，并且渲染不同请求需要的模板可能不同，因此需要额外获得到`模板组`和`模板名称`来获得模板。模板组从上下文获得，模板名称从参数获得。

简化代码：

```golang
func RenderHTML(ctx Context, data any) error {
	tpl, ok := ctx.Value(ContextKeyTemplate).(*template.Template)
	if !ok {
		return ErrRenderHandlerSkip
	}

	tpl = tpl.Lookup(ctx.GetParam("template"))
	if tpl == nil {
		return ErrRenderHandlerSkip
	}

	renderSetContentType(ctx, MimeTextHTMLCharsetUtf8)
	return tpl.Execute(ctx, data)
}
```


> 闭包参数也可以直接使用`*template.Template`，也可以使用字符串指定模板目录解析出模板。