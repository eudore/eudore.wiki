# net/http.Request

net/http库的Request对象是一个http请求的**信息载体**，保存信息是固定结构体而不需要是一个接口；`Request`对象是net/http库客户端和服务端公用的对象，所以部分属性有时不需要。

Request对象定义：

```golang
type Request struct {
    Method     string
    RequestURI string
    URL        *url.URL
    Proto      string // "HTTP/1.0"
    ProtoMajor int    // 1
    ProtoMinor int    // 0

    Header Header
    Host   string

    Body             io.ReadCloser
    GetBody          func() (io.ReadCloser, error) // Go 1.8
    ContentLength    int64
    TransferEncoding []string
    Trailer          Header


    Form          url.Values
    PostForm      url.Values // Go 1.1
    MultipartForm *multipart.Form

    RemoteAddr string
    TLS        *tls.ConnectionState

    Cancel   <-chan struct{} // Go 1.5
    Close    bool
    Response *Response // Go 1.7
}
```

各属性说明:

| 属性  | 类型  |  C/S | 解释  |
| ------------ | ------------ | ------------ | ------------ |
|  Method | string  |   | 请求方法  |
|  RequestURI | string  |  S |  请求行uri，是未转义前的原始请求行数据 |
|  URL | \*url.URL  |   |  请求行uri解析的数据 |
|  Proto | string  |   | http版本，例如HTTP/1.0 HTTP/1.1 HTTP/2.0  |
|  ProtoMajor |  int |   |  主版本号1 2 |
|  ProtoMinor |  int |   |  次版本号0 1 |
|  Header |  Header |   |  请求中的header，除host和Trailer以外 |
|  Host |  string |   | 请求的host，如果HTTP/1.0则未空  |
|  Body | io.ReadCloser  |   | 请求Body是一个rc接口，可以读取body，  |
|  GetBody |  func() (io.ReadCloser, error) | C  |  如果客户端遇到请求重定向，就需要使用GetBody获得一个Body副本重新发送。 |
|  ContentLength | int64  |   | 记录请求的长度HTTP/1.1，需要长度来区分包的边界。未知值就是-1  |
|  TransferEncoding | []string  |   |  定义传输编码，例如分段传输 |
|  Trailer | Header  |   | Trailer允许先发送Body再发送Header，Trailer需要再分段传输下使用。  |
|  Form | url.Values  | S  |  URL参数和表单数据 |
|  PostForm | url.Values  | S  | 表单数据 |
|  MultipartForm |  \*multipart.Form | S  |  Form表单的完整数据 |
|  RemoteAddr |  string | S  |  客户端连接的地址 |
|  TLS | \*tls.ConnectionState  |  S | tls握手的状态，可以判断是否为https  |
|  Close |  bool | S  |  返回响应后就为true |
|  Cancel | <-chan struct{}  | C  |   |
|  Response | \*Response  | C  |  客户端重定向后响应对象 |

按照类型大致总结下：

- Method到Body、GetBody都是基本的请求信息，请求行、Header、Body的数据。
- ContentLength、TransferEncoding、Trailer和HTTP/1.1长连接传输实现有关，ContentLength是记录body长度，TransferEncoding是分段记录长度，Trailer在分段传输是最后追加header。
- Form、PostForm、MultipartForm是Form请求的数据，包含url参数和两种表单body解析的数据的保存。
- RemoteAddr、TLS等记录一些传输信息。

## 基础方法

- `Clone`方法深拷贝一个Requeest对象；
- `Context`方法返回当前请求的环境上下文；
- `WithContext`设置环境上下文，返回一个新的复制对象。

`Clone` 和 `WithContext` 方法参数一样，区别在与`Clone` 方法是深复制，会复制Header/Form等信息，通常用于服务端；`WithContext`方法是浅复制只修改了Context。

```golang
func (r *Request) Clone(ctx context.Context) *Request
func (r *Request) Context() context.Context
func (r *Request) WithContext(ctx context.Context) *Request
```

## 客户端方法

- `SetBasicAuth`方法就是设置Authorization header值为用户名；
- `AddCookie`方法添加一个Cookie header；
- `Write`方法和`WriteProxy`方法将请求对象按照http协议写入。

```golang
func (r *Request) SetBasicAuth(username, password string)
func (r *Request) AddCookie(c *Cookie)
func (r *Request) Write(w io.Writer) error
func (r *Request) WriteProxy(w io.Writer) error
```
## 服务端基本方法

- `Referer`、`UserAgent`方法分别返回Referer和User-Agent两个header的值；
- `BasicAuth`方法返回Authorization header值解码后的用户名，解码失败ok为false；
- `Cookies`方法解析全部Cookie Header返回多个Cookie数据；
- `Cookie`方法就从Cookies的数据中遍历获得对应的name的数据；
- `ProtoAtLeast`方法检测http版本号。

```golang
func (r *Request) Referer() string
func (r *Request) UserAgent() string
func (r *Request) BasicAuth() (username, password string, ok bool)
func (r *Request) Cookies() []*Cookie
func (r *Request) Cookie(name string) (*Cookie, error)
func (r *Request) ProtoAtLeast(major, minor int) bool
```

## 服务端数据获取

http.Request中Form、PostForm、MultipartForm三个对象保存相关表单数据。

表单的`Content-Type` Header 存在两种值，`application/x-www-form-urlencoded` 和 `multipart/form-data"` 分别称作`url表单`和`form表单`；表单上传文件时就是`form表单`。

```golang
type Request struct {
	...
	Form url.Values
	PostForm url.Values // Go 1.1
	MultipartForm *multipart.Form
}
```

- `Form`属性中包含： URL请求参数、`url表单`数据、`form表单`数据。
- `PostForm`属性中包含：`url表单`数据、`form表单`数据。
- `MultipartForm.File`属性中包含：`form表单`文件。

```golang
// from godoc
type Request
    func (r *Request) ParseForm() error
    func (r *Request) ParseMultipartForm(maxMemory int64) error
    func (r *Request) FormValue(key string) string
    func (r *Request) PostFormValue(key string) string
    func (r *Request) FormFile(key string) (multipart.File, *multipart.FileHeader, error)
    func (r *Request) MultipartReader() (*multipart.Reader, error)
```

net/http库上述6个方法在解析时存在相互嵌套，逻辑不清晰。

`Form`、`PostForm`、`MultipartForm`三个对象默认都是nil，需要调用相关函数后才会开始解析Body数据并保存数据，相关一共存在6个方法；
解析后可以直接使用请求的`Form`、`PostForm`、`MultipartForm`三个对象。如果直接使用`Form`属性无法获取到数据，就是没有触发数据解析。

- `ParseForm`方法：如果是请求方法为`POST`、`PUT`、`PATCH`且body内容是`url表单`会解析body保存到`PostForm`和`Form`中，然后再解析url请求行数据到`Form`中，**该方法无法解析form表单**。
- `ParseMultipartForm`方法：先调用`ParseForm`方法一遍，如果不返回err，然后使用body解析成`form表单`数据保存在`MultipartForm`中，再复制`MultipartForm.Value`数据到`Form`和`PostForm`中，默认最大body是32<<20byte即32MB。
- `FormValue`方法：先调用`ParseMultipartForm`方法，然后从`Form`返回数据。
- `PostFormValue`方法：先调用`ParseMultipartForm`方法，然后从`PostForm`返回数据，与`FormValue`方法的区别忽略url请求参数。
- `FormFile`方法：先调用ParseMultipartForm方法，然后从`MultipartForm.File`返回文件。
- `MultipartReader`方法：封装请求body成`*multipart.Reader`,然后可以调用方法解析出Form对象，该行为需要调用`Form.RemoveAll`方法释放临时文件。

## 服务端方法演示

```golang
func Example(w http.ResponseWriter, r *http.Request) {
    log.Printf("method: %s path: %s", r.Method, r.URL.path)
    log.Printf("host: %s", r.Host)
    log.Printf("cookie: %v", r.Cookies())
    log.Printf("cookie id: %#v", r.Cookie("id"))
    log.Printf("headers %v", r.Header)

    // 未解析Form name值一定是空
    log.Printf("name %s", r.Form["name"])
    // 解析url表单后获取数据
    r.ParseForm()
    log.Printf("name %s", r.Form["name"])
    // 解析form表单后获取文件
    r.ParseMultipartForm(32<<20)
    r.FormFile("file")
}
```