# POST 数据传递方式

使用 POST 方法发送请求时，可以通过三种方式传递数据（不包括 Header）：**URI 请求参数**、**URL 表单**和 **Form 表单**。其中，后两种方式通常叫做表单提交。

## URI 请求参数

URI 请求参数是将数据直接附加在请求的 URL 中。

例如，以下请求通过 URL 传递了参数 `a=1&b=2`，并使用 URL 编码包含在请求行中：

```bash
[root@localhost ~]# curl -v -XPOST 'www.example.com?a=1&b=2'
* About to connect() to www.example.com port 80 (#0)
*   Trying 93.184.216.34...
* Connected to www.example.com (93.184.216.34) port 80 (#0)
> POST /?a=1&b=2 HTTP/1.1
> User-Agent: curl/7.29.0
> Host: www.example.com
> Accept: */*
> 
< HTTP/1.1 411 Length Required
< Content-Type: text/html
< Content-Length: 357
< Connection: close
< Date: Tue, 16 Jul 2019 09:31:13 GMT
< Server: ECSF (sjc/4E8D)
```

请求数据在请求行:`POST /?a=1&b=2 HTTP/1.1`

## URL 表单

URL 表单使用 `Content-Type: application/x-www-form-urlencoded`，数据以键值对形式保存在请求体（body）中。

这种方式会对数据进行 **URL 编码**。以下示例展示了通过 `curl` 发送一个 URL 表单的请求，可以看到请求头中显示了 `Content-Length: 7` 和 `Content-Type: application/x-www-form-urlencoded`，表示数据 `a=1&b=2` 被编码后存储在请求体中，其长度恰为 7：

```bash
[root@localhost ~]# curl -v -d a=1 -d b=2 www.example.com
* About to connect() to www.example.com port 80 (#0)
*   Trying 93.184.216.34...
* Connected to www.example.com (93.184.216.34) port 80 (#0)
> POST / HTTP/1.1
> User-Agent: curl/7.29.0
> Host: www.example.com
> Accept: */*
> Content-Length: 7
> Content-Type: application/x-www-form-urlencoded
> 
* upload completely sent off: 7 out of 7 bytes
< HTTP/1.1 200 OK
< Accept-Ranges: bytes
< Cache-Control: max-age=604800
< Content-Type: text/html; charset=UTF-8
< Date: Tue, 16 Jul 2019 09:25:44 GMT
< Etag: "1541025663"
< Expires: Tue, 23 Jul 2019 09:25:44 GMT
< Last-Modified: Fri, 09 Aug 2013 23:54:35 GMT
< Server: EOS (vny006/044F)
< Content-Length: 1270
```

请求数据在请求Body内:`a=1&b=2`

## Form 表单

Form 表单使用 `Content-Type: multipart/form-data`，数据以键值对或文件形式保存在请求体（body）中。

以下示例展示了 `curl` 发送一个 Form 表单的请求，可以看到 `Content-Type` 包含了 `multipart/form-data`，以及一个用于解析请求体的边界标识符（`boundary=----------------------------e55eb170f828`）。这种边界标识符用于分隔 Form 表单中的数据项：

```bash
[root@localhost ~]# curl -v --form a=1 --form b=2 www.example.com
* About to connect() to www.example.com port 80 (#0)
*   Trying 93.184.216.34...
* Connected to www.example.com (93.184.216.34) port 80 (#0)
> POST / HTTP/1.1
> User-Agent: curl/7.29.0
> Host: www.example.com
> Accept: */*
> Content-Length: 228
> Expect: 100-continue
> Content-Type: multipart/form-data; boundary=----------------------------e55eb170f828
> 
< HTTP/1.1 100 Continue
< HTTP/1.1 200 OK
< Accept-Ranges: bytes
< Cache-Control: max-age=604800
< Content-Type: text/html; charset=UTF-8
< Date: Tue, 16 Jul 2019 09:24:46 GMT
< Etag: "1541025663"
< Expires: Tue, 23 Jul 2019 09:24:46 GMT
< Last-Modified: Fri, 09 Aug 2013 23:54:35 GMT
< Server: EOS (vny006/044E)
< Content-Length: 1270
```

请求数据在请求Body内:
```
------------------------------e55eb170f828
Content-Disposition: form-data; name="a"

1
------------------------------e55eb170f828
Content-Disposition: form-data; name="b"

2
------------------------------e55eb170f828--
```

## 使用 Go 解析 Form 表单

在 Go 的标准库中，`net/http` 包会自动解析表单数据，同时也可以使用 `mime/multipart` 库手动解析。

### 示例：手动解析 Form 表单

以下示例展示了如何使用 `mime/multipart` 手动解析 Form 表单数据：

```go
// 解析 multipart Form 表单
_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
if err != nil {
	return err
}

form, err := multipart.NewReader(r.Body, params["boundary"]).ReadForm(32 << 20) // 限制为 32MB
if err != nil {
	return err
}
defer form.RemoveAll()

// form 对象包含解析后的数据
form...
```

解析后的 `form` 对象定义在 [`mime/multipart` 包](https://golang.org/pkg/mime/multipart/#Form) 中，其中：
- `Value` 包含键值对数据。
- `File` 包含上传的文件信息（以临时文件形式存储）。

以下是 `Form` 的结构定义：

```go
type Form struct {
	Value map[string][]string
	File  map[string][]*FileHeader
}
```

> 注意：`form` 会将上传的文件存储为临时文件，调用 `RemoveAll()` 方法可以清除这些文件。通过 `net/http` 自动解析出的 Form 文件会自动调用清除操作。

## 使用 `net/http` 的表单处理方法

Go 的 `http.Request` 提供了三个与表单相关的字段：`Form`、`PostForm` 和 `MultipartForm`。

### 字段定义

```go
type Request struct {
	...
	Form           url.Values // 包含 URL 请求参数和 POST 表单数据
	PostForm       url.Values // 包含 POST 表单数据
	MultipartForm  *multipart.Form // 包含 Form 表单数据和上传文件
}
```

### 字段行为

1. **Form**  
   保存解析后的 URL 请求参数及 POST 表单中的键值对数据。

2. **PostForm**  
   保存解析后的 POST 表单数据（`application/x-www-form-urlencoded`）。

3. **MultipartForm**  
   保存解析后的 Form 表单数据，包括 `Value` 和上传的 `File`。

### 方法说明

`net/http` 提供以下方法来触发表单解析：

```go
func (r *Request) ParseForm() error
func (r *Request) ParseMultipartForm(maxMemory int64) error
func (r *Request) FormValue(key string) string
func (r *Request) PostFormValue(key string) string
func (r *Request) FormFile(key string) (multipart.File, *multipart.FileHeader, error)
func (r *Request) MultipartReader() (*multipart.Reader, error)
```

- **ParseForm**  
  解析 URL 请求参数和 POST 表单数据（不支持 Form 表单）。

- **ParseMultipartForm**  
  解析 URL 请求参数、POST 表单数据和 Form 表单数据（默认最大 body 大小为 32MB）。

- **FormValue**  
  获取表单数据，包括 URL 参数和 POST 表单数据。

- **PostFormValue**  
  获取 POST 表单数据（不包含 URL 参数）。

- **FormFile**  
  获取 Form 表单中的文件。

- **MultipartReader**  
  解析 Form 表单中的数据，需手动释放临时文件。

## 框架支持

大部分 Go Web 框架对表单解析进行了封装，但底层仍依赖标准库的 `*http.Request` 对象及其相关方法，可以直接调用标准库提供的表单解析功能。