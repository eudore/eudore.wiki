# euodre杂项

记录未组织分类的信息。

## 命名规则

app对象变量名称统一为app，Context及衍生对象变量名称统一为ctx。基础控制器命名为ControllerXxxx，应用控制器为XxxxController，这些控制器变量命名为ctl。

对象构造函数名称统一为NewTypeName,例如NewLoggerStd.

## 设计思考

## App对象的定位

eudore.App对象只是一个对象复合载体，用于保存各个对象，如果重新实现自定义App对象，eudore.App的方法全部可以忽略，同时仅使用结构体属性，用于传递给其他构造函数。

## 为什么Config、Logger、Router的默认实现中没有App对象？

主要组件嵌套App就循环嵌套，防止App逻辑混乱，所以使用set print的方法来提供日志输出，给予所有组件最小App权限。

## 为什么Context里面没有返回App对象的方法？

App对象是组件载体，不是默认app对象，Context可能需要一个专用的App对象；正确的方法应该是闭包返回一个HandlerFunc。

```golang
func NewHandleOfApp(app *eudore.Core) eudore.HandlerFunc {
    return func(ctx eudore.Context) {
        app.xxx
        ctx.xxx
        ...
    }
}
```

## Context为什么不实现io.StringWriter接口?

一方面`WriteString(string) error`是默认的render一种，与`WriteJSON(interface{}) error`和`WriteFile(string) error`类似，均只返回err不返回写入长度；另一方面依赖ResponseWrite实现io.StringWriter接口，如果再开启gizp后io.StringWriter就无效了，所以过于麻烦也没必要，实际使用WriteString并没有那么多。

## Context为什么不实现GetQueryint这样的方法？

不具有必要性同时对象太多。在ContextData中就实现了这些参数的类型转换的方法，而Context本身获取的param、query、header、cookie、formvalue就五类获取字符串参数，然后每个最少转换5种，就是至少20个额外方法了。

## 为什么独立定义Cookie对象？

请求的Cookie本身就是键值形式，而http.Cookie是被Cookie读写复用的对象，是Cookie也是SetCookie，但是一些SetCookie的属性Cookie不需要，会占用更多的内存分配，同时标准库的http.Cookie想改也无法改了。

