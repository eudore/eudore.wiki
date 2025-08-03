# HTTP 响应状态码说明

HTTP 响应状态代码指示特定 HTTP 请求是否已成功完成。响应分为五类：**信息响应**、**成功响应**、**重定向**、**客户端错误**和**服务器错误**。

| Status | Text								| RFC				| 说明																					|
|--------|----------------------------------|-------------------|---------------------------------------------------------------------------------------|
| 100 | Continue 继续						| RFC 7231, 6.2.1	| 请求头包含 `Expect: 100-continue` 时，服务端在检查请求行成功后返回 100，客户端再发送请求 body。	|
| 101 | Switching Protocols 协议转换			| RFC 7231, 6.2.2	| 服务端响应协议切换请求（如 `Upgrade: websocket`），成功切换协议返回 101 状态码。	|
| 102 | Processing							| RFC 2518, 10.1	| 请求处理中时返回临时状态码 102，在处理完成后返回最终状态码。						|
| 103 | Early Hints							| RFC 8297			| 提前返回一些提示信息，通常用于提示客户端加载某些资源（如预加载 CSS 和 JS）。			|
| 200 | OK 成功								| RFC 7231, 6.3.1	| 请求成功时返回标准响应状态码 200。							|
| 201 | Created 已创建						| RFC 7231, 6.3.2	| 表示资源成功创建，例如通过 RESTful API 的 POST 请求。			|
| 202 | Accepted 已接收						| RFC 7231, 6.3.3	| 服务端已接收到请求，但尚未处理（可异步处理）。					|
| 203 | Non-Authoritative Information		| RFC 7231, 6.3.4	| 请求成功，但响应内容由代理服务端修改。							|
| 204 | No Content 无内容					| RFC 7231, 6.3.5	| 表示请求成功但无响应内容，常用于 CORS 的 OPTIONS 请求。		|
| 205 | Reset Content 内容重置				| RFC 7231, 6.3.6	| 要求客户端重置视图，例如表单提交失败时清空输入框内容。			|
| 206 | Partial Content 部分内容				| RFC 7233, 4.1		| 支持分段请求的响应码，使用 `Range` 请求部分资源。				|
| 207 | Multi-Status						| RFC 4918, 11.1	| 表示多个状态码的集合，常用于 WebDAV。							|
| 208 | Already Reported					| RFC 5842, 7.1		| 表示资源已经在当前响应中被列出，避免重复。						|
| 226 | IM Used								| RFC 3229, 10.4.1	| 															|
| 300 | Multiple Choices					| RFC 7231, 6.4.1	| 客户端可选择多个重定向目标。									|
| 301 | Moved Permanently 永久重定向			| RFC 7231, 6.4.2	| **永久**重定向，请求方法变为**GET**，重定向地址在`Location` Header。	|
| 302 | Found 临时重定向						| RFC 7231, 6.4.3	| **临时**重定向，请求方法**不变**，重定向地址在`Location` Header。		|
| 303 | See Other 查看其他资源				| RFC 7231, 6.4.4	| 重定向到一个查看结果的 URL，常用于 POST 请求完成后的跳转。		|
| 304 | Not Modified 未修改					| RFC 7232, 4.1		| 请求的资源未被修改，客户端可以继续使用缓存的版本，协商缓存使用。	|
| 305 | Use Proxy							| RFC 7231, 6.4.5	| 表示资源必须通过代理访问。									|
| 307 | Temporary Redirect 临时重定向		| RFC 7231, 6.4.7	| **临时**重定向，请求方法变为**GET**，重定向地址在`Location` Header。	|
| 308 | Permanent Redirect 永久重定向		| RFC 7538, 3		| **永久**重定向，请求方法**不变**，重定向地址在`Location` Header。		|
| 400 | Bad Request 请求错误					| RFC 7231, 6.5.1	| 表示客户端请求无效。											|
| 401 | Unauthorized 未授权					| RFC 7235, 3.1		| 客户端需要认证后才能访问资源，BasicAuth、Digest等自定义时使用。	|
| 402 | Payment Required					| RFC 7231, 6.5.2	| 预留状态码。												|
| 403 | Forbidden 禁止访问					| RFC 7231, 6.5.3	| 客户端没有权限访问资源，例如 IP 被限制等原因。					|
| 404 | Not Found 未找到						| RFC 7231, 6.5.4	| 请求资源不存在。												|
| 405 | Method Not Allowed 方法不允许		| RFC 7231, 6.5.5	| 资源不支持当前请求方法，响应Header `Allow`中记录允许的请求方法。	|
| 406 | Not Acceptable 不可接受				| RFC 7231, 6.5.6	| 服务端无法生成客户端可接受的内容。例如无效的请求Header `Accept`。	|
| 407 | Proxy Authentication Required		| RFC 7235, 3.2		| 客户端需要通过代理认证后才能访问资源。							|
| 408 | Request Timeout 请求超时				| RFC 7231, 6.5.7	| 客户端在规定时间内未发送完整请求。							|
| 409 | Conflict 冲突						| RFC 7231, 6.5.8	| 请求与资源的当前状态冲突，例如并发编辑问题。					|
| 410 | Gone 资源已删除						| RFC 7231, 6.5.9	| 请求的资源已被永久删除，不再可用。							|
| 411 | Length Required 需要长度				| RFC 7231, 6.5.10	| 请求缺少 `Content-Length` 头部，是无效的请求服务端拒绝处理。	|
| 412 | Precondition Failed					| RFC 7232, 4.2		| 资源的状态未满足请求头中指定的条件。协商缓存`If-Match`不匹配。	|
| 413 | Payload Too Large 负载过大			| RFC 7231, 6.5.11	| 请求体过大，服务端无法处理。常见于文件上传。					|
| 414 | URI Too Long URI过长					| RFC 7231, 6.5.12	| 请求的 URI 过长，例如包含过多查询参数。						|
| 415 | Unsupported Media Type 不支持媒体类型	| RFC 7231, 6.5.13	| 请求的 `Content-Type` 或 `Content-Encoding` 不被服务端支持。	|
| 416 | RequestedRangeNotSatisfiable		| RFC 7233, 4.4		| 使用**Range**分段请求资源，请求header `Content-Range`指定区间不存在或非法时返回。 |
| 417 | ExpectationFailed					| RFC 7231, 6.5.14	| 请求header存在`Expect: 100-continue`时，服务端**检查请求行失败**时返回417也可用返回40x。 |
| 418 | Teapot								| RFC 7168, 2.3.3	|  															|
| 421 | MisdirectedRequest					| RFC 7540, 9.1.2	|  															|
| 422 | UnprocessableEntity					| RFC 4918, 11.2	|  															|
| 423 | Locked								| RFC 4918, 11.3	| 表示资源被锁定，例如请求WebDAV锁定的资源。					|
| 424 | FailedDependency					| RFC 4918, 11.4	|  															|
| 425 | TooEarly							| RFC 8470, 5.2		|  															|
| 426 | UpgradeRequired						| RFC 7231, 6.5.15	|  															|
| 428 | PreconditionRequired				| RFC 6585, 3		| 请求header存在`Expect: 100-continue`时，服务端**检查请求行条件不足**时返回428。|
| 429 | TooManyRequests 请求太多				| RFC 6585, 4		| 请求被限流拒绝时返回。										|
| 431 | RequestHeaderFieldsTooLarge			| RFC 6585, 5		| 请求header太长。											|
| 451 | UnavailableForLegalReasons			| RFC 7725, 3		| 因法律或政策原因无法处理请求。								|
| 499 | ClientClosedRequest					| Nginx自定义		| 这是一个nginx自定义状态码，在服务端反向代理后端未处理完请求但是客户端关闭了连接，通常后端服务端请求处理超时了。 |
| 500 | Internal Server Error 服务器内部错误	| RFC 7231, 6.6.1	| 服务端发生未知错误。											|
| 501 | Not Implemented 未实现				| RFC 7231, 6.6.2	| 服务端不支持请求方法。										|
| 502 | Bad Gateway 错误网关					| RFC 7231, 6.6.3	| 代理服务器从后端获取响应失败。通常反向代理后端服务异常。			|
| 503 | Service Unavailable 服务不可用		| RFC 7231, 6.6.4	| 服务不可用，可能是超时、过载或维护中。							|
| 504 | Gateway Timeout 网关超时				| RFC 7231, 6.6.5	| 网关代理超时未收到后端响应。									|
| 505 | HTTP Version Not Supported 不支持 HTTP 版本	| RFC 7231, 6.6.6	| 服务端不支持请求的 HTTP 协议版本。					|
