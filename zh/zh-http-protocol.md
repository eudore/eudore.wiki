# HTTP 协议

**学习 HTTP 协议最有效的方式是通过抓包，具体抓包方法请参考 [tools部分](#tools)。**

HTTP 请求遵循问答模式，即发送请求后会返回一个对应的响应。本篇主要讲解 HTTP 的基础概念，关于具体实现细节可参考 [HTTP 细节][http-server-detail]。

详细协议说明可查阅 RFC 2616 以及其后续更新：

- [RFC 2616](https://tools.ietf.org/html/rfc2616)
- [中文 PDF 下载](../resource/pdf/rfc-2616-hypertext-transfer-protocol-chinese.pdf)

## HTTP 协议版本演变

HTTP 协议最初定义于 1999 年的 RFC 2616（共 176 页）。经历了 2007 到 2014 年的更新和改进，RFC 2616 和 RFC 2617 已被一系列新 RFC 取代，共计 10 个 RFC，如下所示：

- **RFC 7230**: 消息语法和路由
- **RFC 7231**: 语义和内容
- **RFC 7232**: 条件请求
- **RFC 7233**: 范围请求
- **RFC 7234**: 缓存
- **RFC 7235**: 身份验证
- **RFC 7236**: 身份验证方案注册
- **RFC 7237**: 方法注册
- **RFC 7238**: 308 状态码
- **RFC 7239**: 转发 HTTP 扩展

## HTTP 请求

HTTP 请求报文包含三部分：请求行、请求头和请求正文。

### 请求示例（GET 请求）

```bash
GET / HTTP/1.1
User-Agent: curl/7.29.0
Host: www.example.com
Accept: */*
```

- **请求行**：`GET / HTTP/1.1` 说明了请求方法、URI 和 HTTP 协议版本。
- **请求头**：每个 header 是一个键值对，使用 `\r\n` 分隔。
- 请求头后有一个空行，之后是请求正文（对于 `GET` 请求，通常正文为空）。

### 请求示例（POST 请求）

```bash
POST / HTTP/1.1
User-Agent: curl/7.29.0
Host: www.example.com
Accept: */*
Content-Length: 9
Content-Type: application/x-www-form-urlencoded

Post body
```

- 在 `POST` 请求中，请求头后面会有正文内容。`Content-Length` 头部指定了正文的长度。

## HTTP 响应

HTTP 响应报文由三部分组成：状态行、响应头和响应正文。

### 响应示例

```bash
HTTP/1.1 302 Moved Temporarily
Server: example
Date: Sun, 27 Jan 2019 08:50:13 GMT
Content-Type: text/html
Content-Length: 155
Connection: keep-alive
Location: https://www.example.com/
Strict-Transport-Security: max-age=15768000

<html>
<head><title>302 Found</title></head>
<body bgcolor="white">
<center><h1>302 Found</h1></center>
<hr><center>example</center>
</body>
</html>
```

- **状态行**：`HTTP/1.1 302 Moved Temporarily` 描述了协议版本、状态码及其含义。
- **响应头**：与请求头类似，包含多个键值对，每行一个。

## HTTP 协议版本

HTTP 协议经历了多个版本的演变：

- **HTTP/0.9**：初始版本。
- **HTTP/1.0**：完善协议。
- **HTTP/1.1**：引入 Host 头、长连接和连接复用等。
- **SPDY**：HTTP/2 的实验版本。
- **HTTP/2**：优化传输层，采用流帧传输模型和二进制报文格式，实现多路复用和头部压缩。
- **QUIC**：HTTP/3 的实验版。
- **HTTP/3**：优化链路层，使用 UDP 协议传输，并内置 TLS。

相关协议：
- **HTTPS**：在 TLS 上传输 HTTP 或 HTTP/2。
- **WebSocket**：基于 Upgrade 机制实现的 TCP 连接协议，支持双向数据传输。
- **CGI**：Web 服务器与应用程序之间的通信协议，如 FastCGI 和 uWSGI。

## HTTP 方法

HTTP/1.1 支持以下常用方法：`GET`、`HEAD`、`POST`、`PUT`、`DELETE`、`PATCH`、`OPTIONS`、`CONNECT`、`TRACE`，详细定义见 [RFC2616](https://tools.ietf.org/html/rfc2616)。

WebDAV 协议扩展了额外的自定义方法，如：`COPY`、`MOVE`、`MKCOL`、`PROPPATCH`、`PROPFIND`、`LOCK`、`UNLOCK`。

### 常见 HTTP 方法及其特性

在RESTful API风格中，主要区分是安全性和幂等性，使用GET查询 POST创建 PUT修改 DELETE删除操作RESTful资源对象。

| HTTP Method | 幂等性 | 安全性 |
| ----------- | ------- | ------ |
| `GET`       | 是      | 是     |
| `HEAD`      | 是      | 是     |
| `PUT`       | 是      | 否     |
| `POST`      | 否      | 否     |
| `DELETE`    | 是      | 否     |
| `PATCH`     | 否      | 否     |
| `OPTIONS`   | 是      | 是     |

- **安全方法**：不修改资源的 HTTP 方法（如 GET 和 HEAD）。
- **幂等方法**：无论调用多少次，结果都相同（如 GET、PUT 和 DELETE）。

## HTTP 状态码

HTTP 响应状态码指示请求的处理结果，分为以下几类：
- 信息响应（1xx）
- 成功响应（2xx）
- 重定向（3xx）
- 客户端错误（4xx）
- 服务器错误（5xx）

[详细状态码信息][http-status] 可以查看 [Mozilla 说明](https://developer.mozilla.org/zh-CN/docs/Web/HTTP/Status) 和 [Go 语言定义](https://pkg.go.dev/net/http#pkg-constants)。

## HTTP 头部

HTTP 头部包含关于请求或响应的附加信息，如内容类型、缓存策略等。详细信息请参考：[HTTP 头部][http-headers] 和 [Mozilla 说明](https://developer.mozilla.org/zh-CN/docs/Web/HTTP/Headers)。

## 实现协议

利用tcp协议简单实现一个http server和http client。

[Client 链接](https://github.com/eudore/eudore/tree/e8c1fd0a0563cdc0e5e40ca732e5f268eed33bc2/_example/otherHttpClient.go)

[Server 链接](https://github.com/eudore/eudore/tree/e8c1fd0a0563cdc0e5e40ca732e5f268eed33bc2/_example/otherHttpServer.go)

## 使用工具调试 HTTP

### 使用 TCP 服务

可以通过编写一个简单的 TCP 服务，观察 HTTP 请求内容，帮助理解协议工作原理。

```go
package main

import (
	"io"
	"log"
	"net"
	"os"
)

func main() {
	ln, err := net.Listen("tcp", ":80")
	if err != nil {
		log.Panic(err)
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			break
		}
		go io.Copy(os.Stdout, conn)
	}
}
```

该服务监听 80 端口，客户端访问时可以在终端查看请求内容。

### 使用 `curl`

`curl` 工具支持通过 `-v` 参数查看请求和响应内容，或者使用 `-I` 查看响应头。例如：

```bash
curl -v example.com
```

此命令会展示请求行和状态行等详细信息。

### 使用 `telnet`

`telnet` 用于手动发送 HTTP 请求。通过 `telnet` 建立 TCP 连接并输入请求内容。

例如：

```bash
telnet example.com 80
```

然后输入以下内容：

```
GET / HTTP/1.1
Host: example.com
```

创建一个简单请求，然后输出两次换行就可以看到结果。

[http-server-detail]: ../zh-http-server-detail
[rfc2616]: https://tools.ietf.org/html/rfc2616
[rfc2616cn]: ../resource/pdf/rfc-2616-hypertext-transfer-protocol-chinese.pdf
[http-status]: ../zh-http-status
[http-headers]: ../zh-http-headers
