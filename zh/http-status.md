# Status

HTTP 响应状态代码指示特定 HTTP 请求是否已成功完成。响应分为五类：信息响应，成功响应，重定向，客户端错误和服务器错误。

|  Status | Text  | Rfc  |  Spec |
| ------------ | ------------ | ------------ | ------------ |
| 100 | Continue 继续          | RFC 7231, 6.2.1 | 请求header存在`Expect: 100-continue`时不会发送body，服务端**检查请求行成功**后响应100，客户端再收到响应内容100后才开始发送body。|
| 101 | SwitchingProtocols 协议转换 | RFC 7231, 6.2.2 | 请求header存在`Connection: Upgrade`时，服务端将http协议转换成其他协议，返回101和对应响应，拿到tcp连接转换成请求header`Upgrade`指定的协议，例如**Websocket**。 |
| 102 | Processing         | RFC 2518, 10.1 | 请求处理中时返回临时状态码102，在请求处理完成后返回最终状态码 |
| 103 | EarlyHints         | RFC 8297 |  |
| 200 | OK       成功    | RFC 7231, 6.3.1 | 正常请求成功时返回200，其他20x状态码会额外附加一些成功含义。 |
| 201 | Created  已创建  | RFC 7231, 6.3.2 | 表示一个资源创建成功，例如在resetful Post创建一个对象后。 |
| 202 | Accepted 已接收  | RFC 7231, 6.3.3 | 服务端成功接收一个请求，但是不会立刻处理，可以异步查询这个请求结果。 |
| 203 | NonAuthoritativeInfo | RFC 7231, 6.3.4 | 表示请求被处理，但是响应内容被代理服务端修改。 |
| 204 | NoContent            | RFC 7231, 6.3.5 | 表示响应没有body内容，与HEAD响应没有body一样，例如cors Options方法请求检查成功时返回204。|
| 205 | ResetContent   内容重置 | RFC 7231, 6.3.6 | 客户端接收此状态码时，重置相关输入框内容，例如登录失败清空密码和验证码。 |
| 206 | PartialContent 内存分段 | RFC 7233, 4.1 | 请求header存在`Content-Range`时，使用**Range**分段请求资源，返回206状态码和指定片段的内容。 |
| 207 | MultiStatus          | RFC 4918, 11.1 | 返回一组数据记录多个响应状态码。 |
| 208 | AlreadyReported      | RFC 5842, 7.1 | |
| 226 | IMUsed               | RFC 3229, 10.4.1 | |
| 300 | MultipleChoices   | RFC 7231, 6.4.1 |  |
| 301 | MovedPermanently  | RFC 7231, 6.4.2 | 永久重定向，请求方法变为GET，响应header `Location`记录重定向地址。 |
| 302 | Found             | RFC 7231, 6.4.3 | 永久重定向，保持原请求方法，响应header `Location`记录重定向地址。 |
| 303 | SeeOther          | RFC 7231, 6.4.4 | 请求方法未GET或POST，重定向到一个查看结果或进度的地址。 | 
| 304 | NotModified       | RFC 7232, 4.1   | 请求header存在`If-Modified-Since`或`If-Range`，判断资源资源修改时间和`Etag`，如果匹配返回304表示服务端资源没有发生变化，客户端可以继续使用上一次请求缓存**Cache**的资源版本。 |
| 305 | UseProxy          | RFC 7231, 6.4.5 |  |
| 307 | TemporaryRedirect | RFC 7231, 6.4.7 | 临时重定向，请求方法变为GET，响应header `Location`记录重定向地址。 |
| 308 | PermanentRedirect | RFC 7538, 3     | 临时重定向，保持原请求方法，响应header `Location`记录重定向地址。 |
| 400 | BadRequest                   | RFC 7231, 6.5.1 | |
| 401 | Unauthorized                 | RFC 7235, 3.1   | 请求未认证；在**BasicAuth**时返回401状态码和响应header WWWAuthenticate，浏览器会自动弹出简易用户密码输入框。|
| 402 | PaymentRequired              | RFC 7231, 6.5.2 | |
| 403 | Forbidden                    | RFC 7231, 6.5.3 | 权限拒绝，例如系统文件权限、ip白名单或应用权限系统拒绝请求等。 |
| 404 | NotFound                     | RFC 7231, 6.5.4 | 资源或请求路径不存在。 |
| 405 | MethodNotAllowed   方法不允许 | RFC 7231, 6.5.5 | 请求路径不接收请求返回，同时返回响应header `Allow`记录允许的请求方法。 |
| 406 | NotAcceptable                | RFC 7231, 6.5.6 | |
| 407 | ProxyAuthRequired            | RFC 7235, 3.2 | |
| 408 | RequestTimeout               | RFC 7231, 6.5.7 | |
| 409 | Conflict                     | RFC 7231, 6.5.8 | |
| 410 | Gone                         | RFC 7231, 6.5.9 | |
| 411 | LengthRequired        需要请求长度       | RFC 7231, 6.5.10 | 请求header缺少`Content-Length`或`Transfer-Encoding`来指定body长度。|
| 412 | PreconditionFailed           | RFC 7232, 4.2 | 存在请求header存在`If-Unmodified-Since`或`If-None-Match`，判断资源修改时间和`Etag`，如果匹配返回412，用于检查资源的修改时间和hash。 |
| 413 | RequestEntityTooLarge 请求内容太多       | RFC 7231, 6.5.11 | 请求boby太大无法处理，通常服务端有Max Body大小限制。 |
| 414 | RequestURITooLong     请求URI太长       | RFC 7231, 6.5.12 | 请求URI太长，例如GET请求url包含过多参数。|
| 415 | UnsupportedMediaType         | RFC 7231, 6.5.13 | 请求header中`Content-Type`或`Content-Encoding`不被服务端支持。|
| 416 | RequestedRangeNotSatisfiable | RFC 7233, 4.4 | 使用**Range**分段请求资源，请求header `Content-Range`指定区间不存在或非法时返回。 |
| 417 | ExpectationFailed            | RFC 7231, 6.5.14 | 请求header存在`Expect: 100-continue`时，服务端**检查请求行失败**时返回417也可用返回40x。 |
| 418 | Teapot                       | RFC 7168, 2.3.3 | |
| 421 | MisdirectedRequest           | RFC 7540, 9.1.2 | |
| 422 | UnprocessableEntity          | RFC 4918, 11.2 | |
| 423 | Locked                       | RFC 4918, 11.3 | 表示资源被锁定，例如请求WebDAV锁定的资源。 |
| 424 | FailedDependency             | RFC 4918, 11.4 | |
| 425 | TooEarly                     | RFC 8470, 5.2. | |
| 426 | UpgradeRequired              | RFC 7231, 6.5.15 | |
| 428 | PreconditionRequired         | RFC 6585, 3 | 请求header存在`Expect: 100-continue`时，服务端**检查请求行条件不足**时返回428。|
| 429 | TooManyRequests      请求太多 | RFC 6585, 4 | 请求被限流拒绝时返回。 |
| 431 | RequestHeaderFieldsTooLarge  | RFC 6585, 5 | 请求header太长。 |
| 451 | UnavailableForLegalReasons   | RFC 7725, 3 | 因法律或政策原因无法处理请求。|
| 499 | ClientClosedRequest          |             | 这是一个nginx自定义状态码，在服务端反向代理后端未处理完请求但是客户端关闭了连接，通常后端服务端请求处理超时了。 |
| 500 | InternalServerError           | RFC 7231, 6.6.1 | 服务内部服务错误，可以用于服务端任意请求处理失败。 |
| 501 | NotImplemented                | RFC 7231, 6.6.2 |  |
| 502 | BadGateway                    | RFC 7231, 6.6.3 | 网关不可用，通常反向代理的后端服务不可用。 |
| 503 | ServiceUnavailable            | RFC 7231, 6.6.4 | 服务当前状态不可用，例如k8s ingress没有可用endpoints或服务在启动中。 |
| 504 | GatewayTimeout                | RFC 7231, 6.6.5 |  |
| 505 | HTTPVersionNotSupported       | RFC 7231, 6.6.6 | 服务端不支持请求http协议版本 |
| 506 | VariantAlsoNegotiates         | RFC 2295, 8.1 |  |
| 507 | InsufficientStorage           | RFC 4918, 11.5 | 服务端磁盘存储空间不足 |
| 508 | LoopDetected                  | RFC 5842, 7.2 | 在WebDAV协议中中断一个操作 |
| 510 | NotExtended                   | RFC 2774, 7 |  |
| 511 | NetworkAuthenticationRequired | RFC 6585, 6 |  |
