# golang 地址集合

- 官网：[https://golang.org](https://golang.org)
- 中文镜像站：[https://golang.google.cn](https://golang.google.cn)
- 在线运行环境：[https://play.golang.org](https://play.golang.org)
- 在线文档：[https://godoc.org](https://godoc.org)
- go.dev：[https://go.dev/](https://go.dev/)
- github地址：[https://github.com/golang/go](https://github.com/golang/go)
- 下载地址：[https://golang.org/dl](https://golang.org/dl)
- 语法描述：[https://golang.org/ref/spec](https://golang.org/ref/spec)


## 安装

### 二进制安装

下载官网地址：golang.org
bash脚本


```bash
VERSION=1.10.1
wget -P /tmp/ https://dl.google.com/go/go${VERSION}.linux-amd64.tar.gz
tar axf /tmp/go${VERSION}.linux-amd64.tar.gz -C /usr/local
echo 'export GOROOT=/usr/local/go' >> /etc/profile.d/go.sh
echo 'export GOPATH=$HOME/go' >> /etc/profile.d/go.sh
echo 'export PATH=$PATH:$GOROOT/bin:$(echo $GOPATH | cut -d: -f1)/bin' > /etc/profile.d/go.sh
echo 'export GOPROXY=https://goproxy.cn' >> /etc/profile.d/go.sh
```

### GoGet

Go可以使用自身命令安装其他版本`go install golang.org/dl/go1.10.3@latest`

### env

`go env`可以查找当前golang的环境变量

goroot是go的安装目录

gopath相关于go的工作区间，

### 依赖包

#### go get安装

`go get packagename`

go get拉的包会放到$GOPATH的第一个目录的src下面，可以使用的package先查找$GOROOT/src下，然后查找$GOPATH/src下是否存在。

以下两种都可以获取一个包,

`go get -v golang.org/x/oauth2`

`git clone https://github.com/golang/oauth2.git $GOPATH/src/golang.org/x/oauth2`

#### 手动解压

# golang Package

go一个包就是一个目录，一个目录下全部文件是在同一个包内，每个文件内的变量函数都可以相互使用，就像定义在同一个文件内容一样，包的名称就是所在目录名称。

go的main包是程序的入口,go程序会调用main.main函数,**main包是一个文件即为一个包**，如果目录下存在多个mian文件，多个mian文件之间相互独立、互不关联。

内部包之间可以相互访问，内部包只能被所在的包内访问，所在包外无法访问，见图：

```
by GO语言学习笔记-197页/雨痕
src/
 |
+-- main.go
 |
 +-- lib/                # 内部包 internal、a、b 仅能被lib、lib/x、lib/x/y 访问
      |
      +-- internal/      # 内部包之间可以相互访问
      |      |
      |      +-- a/      # 可导入外部包，比如 lib/x/y
      |      |
      |      +-- b/
      |
      +-- x/
          |
          +-- y/
```

go使用gopath为包依赖管理方案，在go1.11开始加入gomod包依赖管理，**gopath与gomod两种方法互不兼容**，后续说明两种包管理时均不考虑另外一种。

## gopath

go存在环境变量GOATH指定多个gopath目录，在gopath目录的src目录下存在目录即为一个包，可以goenv找到默认的GOPATH然后查看里面的文件加深理解。

所有的代码均组织来GOPATH目录内，如果需要一个包，程序会在GOROOT寻找包，然后多个GOPATH依次在src下寻找包。

如果goget包初始超时等网络错误，需要配置影梭之类的软件使用代理拉包。

## gomod

gomod是从go1.11开始加入的依赖管理，在目录下执行go mod init就可以初始化一个gomod包，使包不需要再GOPATH目录内。

go1.11开始加入了环境`GO111MODULE`作为gomod是开关，使用值on/off/auto，auto在GOPATH为关其他位置为开，不同版本的默认值不同。

同时gomod可以配置goproxy代理。

# go 常用命令


## env

go env命令可以显示go的环境变量。

GOROOT指定go的安装目录，可以通过修改GOROOT和PATH两个环境变量实现go的版本切换。

GOPATH是go包的存放目录，例如gopath文件在$GOPATH/src内,gomod文件在$GOPATH/pkg/mod内；如果GOPATH有多个目录（例如：`GOPATH="/root/go:/data/web/golang"`），gopath会在多个目录内依次搜寻包，但是goget的文件在第一个gpath内。

GOARCH和GOOS指定平台架构和操作系统，可以修改变量来编译其他平台下的程序，例如:`CGO_ENABLED=0 GOOS=linux go build`编译linux系统的的程序；`go tool dist list`命令可以显示go支持的平台。

在go version >= 1.13时可以使用go env -w xxx=xxx来保存设置环境变量。

## run

go run 命令一般用来运行一个go的main文件；需要go run xxx指定mian文件运行。

> 注意:go run会把可执行程序编译到系统临时目录然后执行，会导致相对路径文件无法找到，使用os.Chdir()改变目录或gobuild再运行解决,可以使用` fmt.Println(os.Getwd()) `输出当前运行目录位置

## build

go build编译代码成可执行文件，在gomod或者go1.13+中，build时会自动goget依赖。

go build 有三种main参数空、文件、包，文件就指定一个或多个mian文件编译，指定包就编译整个包里面全部的man文件，空就是相当于指定的包为当前目录。

## get

go get xxx拉去一个包，可以使用-v参数显示过程，-u(update)更新一个包，会根据是否使用`GO111MODULE`环境变量判断是否为gopath、gomod。

如果是gopath包存放的位置在$GOPATH/src中，如果是gomod包存放的位置在$GOPATH/pkg/mod内。

如果执行goget命令没有任何结果就是执行成功的，默认只有出现错误的时候才会显示错误，可以使用参数-v可以显示过程，如果拉包超时等失败，需要配置代理，gopath配置系统代理，gomod配置goproxy即可。

goproxy文档: [goproxy.io](https://goproxy.io)、[goproxy.cn](https://goproxy.cn)

## doc

godoc是golang自动生成文档的工具，根据代码的注释和代码组织格式生成文档。

`godoc xxxx`,显示一个包的文档。

`godoc -http=:80`,80端口启动web文档服务，会显示goroot和gopath里面所有包的文档，相对一个本地的官网镜像服务。

[godoc](https://godoc.org)是一个godoc的在线运行版本，可以用来查看一些公开的包的godoc文档。

例如:[https://godoc.org/github.com/eudore/eudore](https://godoc.org/github.com/eudore/eudore)就是eudore的godoc文件，uri就是包的路径。


# godoc

godoc是golang自动生成文档的工具，根据代码的注释和代码组织格式生成文档。

使用命令`go get -v golang.org/x/tools/cmd/godoc`即可安装godoc。

`godoc xxxx`,显示一个包的文档。

`godoc -http=:80`,80端口启动web文档服务，会显示goroot和gopath里面所有包的文档，相当一个本地的官网镜像服务。

可以在阅览器控制台输入下列js代码，可以统计这个包定义的函数和类型数量。

```javascript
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

[godoc.org](https://godoc.org)是一个官方在线运行的godoc，可以用来查看一些公开的包的godoc文档。

例如: [https://godoc.org/github.com/eudore/eudore](https://godoc.org/github.com/eudore/eudore)

godoc.org就是一个公开的godoc server地址，github.com/eudore/eudore是包名称，也是uri路径。


## 使用web查看api

首先使用命令行`godoc -http=:8020`启动web服务，会使用GOROOT和GOPATH两个环境变量，GOROOT是godoc里面的标准库代码，GOPATH是godoc里面的第三方服务代码；或者使用[https://godoc.org](https://godoc.org)这个go官网的godoc服务。

登录地址`http://192.168.75.4:8020/pkg/github.com/eudore/eudore`，地址为为ip+`/pkg/`+包名称

例如最上边就是阅览器地址，下面就是这个包的godoc内容。

![image](https://raw.githubusercontent.com/wiki/eudore/eudore/resource/img/golang-basic-37e89cad505387c0fd54ee6e83419d46.png)

godoc目录结构为Overview、Index、Examples、Subdirectories。
- Overview为介绍是定义在`package eudore`前面的注释内容，通常在doc.go里面。
- Index是可导出的函数和对象的列表，按照字符顺序排序，可以点击跳转到对应的godoc。
- Examples定义在example_test.go文件，golang.org的example还可以在线运行。
- Subdirectories是当前包的子包。

例如eudore.App对象定义：

![image](https://raw.githubusercontent.com/wiki/eudore/eudore/resource/img/golang-basic-e3d8c095d0c719b5ca37df166659cada.png)

可以继续点击对象跳转到定义或者源码，godoc中链接都是蓝色文字可以跳转定义或源码。


## fmt

fmt是go代码格式化工具。

例如: gofmt main.go、gofmt github.com/eudore/eudore/...

格式化一个文件或者格式化一个包及子目录。

## test

go test目录可以执行gotest文件。

gotest文件名称为xxx_test.go格式，在gotest文件内，函数名称为`func TestXxxx(*testing.T)`或`func BenchmarkXxxx (*testing.B)`。

Test函数使用go test命令时会执行测试函数。

Benchmark函数在使用go test -bench=.命令时执行benchmakr函数，进行压力测试。
 
- benchmack go test使用benchmark测试可以显时每个功能的消耗的时间和内存，可以用来对比性能。
- pprof go test支持-cpuprofiles输出cpu文件，然后转换成pprof函数调用关系图，可以清楚看到每部消耗多少资源
- cover go test -cover使用-coverprofile参数输出覆盖测试文件，然后tool转换成覆盖描述文件，可以查看那些代码没有运行测试到。
- 性能测试
- 输入输出数据校验
- 测试行覆盖率
- 运行性能分析

## list

go list命令可以查看指定包的引用文件信息。

## flag

gcflags
- -m 选项会输出编译器对代码的优化
- -N: 禁止编译器优化
- -l: 关闭内联 (inline)
- -c int: 编译过程中的并发数，默认是1

ldflags
- -w不生成 DWARF 调试信息
- -s关闭符号表


`go build -o /tmp/app -gcflags "github.com/eudore/eudore= -m -m" _example/appNew.go 2>&1 | grep loggerstd | grep cost`

` gonotify --build='go build -o /tmp/app _example/appNew2.go' --start='/tmp/app --pidfile=/var/run/zero.pid --command=disable --ServicePort=8087'`

CGO_ENABLED=1 go test -v -timeout=2m -race -cover -coverprofile=coverage.out -coverpkg='github.com/eudore/eudore,github.com/eudore/eudore/middleware,github.com/eudore/eudore/policy' *_test.go && go tool cover -html coverage.out -o /data/web/golang/src/github.com/eudore/endpoint/pkg/website/static/coverage.html


CGO_ENABLED=1 go test -v -timeout=2m -race -cover -coverprofile=coverage.out -coverpkg='github.com/eudore/eudore,github.com/eudore/eudore/middleware,github.com/eudore/eudore/policy' *_test.go && go tool cover -html coverage.out -o coverage.html



## type params


```golang
package main

import "fmt"

func main() {
    p(N{"xx"})
}


func typeAny[T any]()                   {}
func typeComparable[T comparable]()     {}
func typeSet[T ~string]()               {}
func typeUnion[T string | bool]()       {}
func typeInterface[T fmt.Stringer]([]T) {}
func typePtr[P Ptr[T], T any]()         {}
func typeMixin[T Mixin]()               {}

type Ptr[T any] interface {
    *T
}

type Struct interface {
    ~struct{ Name string }
}

type Mixin interface {
    ~int | ~string
    fmt.Stringer
}
```