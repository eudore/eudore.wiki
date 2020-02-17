# godoc

godoc是golang自动生成文档的工具，根据代码的注释和代码组织格式生成文档。

`godoc xxxx`,显示一个包的文档。

`godoc -http=:80`,80端口启动web文档服务，会显示goroot和gopath里面所有包的文档，相当一个本地的官网镜像服务。

可以再阅览器控制台输入下列代码，可以统计这个包定义的函数和类型数量。

```
var func=0,type=0
for(var i of document.getElementById('manual-nav').getElementsByTagName("a")) {
    i = i.innerText
    if(i.indexOf("func ") == 0 ){
        func++
    }
    if(i.indexOf("type ") == 0 ){
        type++
    }
}
console.log("func num:", func)
console.log("type num:", type)
```

[godoc](https://godoc.org)是一个godoc的在线运行版本，可以用来查看一些公开的包的godoc文档。

例如: [https://godoc.org/github.com/eudore/eudore](https://godoc.org/github.com/eudore/eudore)

godoc.org就是一个公开的godoc server地址，github.com/eudore/eudore是包名称，也是uri路径。
