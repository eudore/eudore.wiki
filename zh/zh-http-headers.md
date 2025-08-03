# HTTP Headers

本文记录了我在实际使用中遇到的 HTTP headers，并结合[MDN](https://developer.mozilla.org/zh-CN/docs/Web/HTTP/Headers)进行了整理。

该表涵盖了 HTTP headers 中常见的部分。随着实际使用中的不断积累，还会不断更新此表。如有任何疑问或补充，请随时留言讨论。

表格中的“方向”表示该 header 是请求头（r）、响应头（w）还是两者都有，若为空，则表示该 header 适用于双向。
若某项“作用”或“解释”为空，表示我对此尚不清楚。

| Name								| 方向	| 作用	| 解释																		|
|-----------------------------------|-------|-------|---------------------------------------------------------------------------|
| Accept							| r	| 通用		| 请求时告知服务端可接受的响应类型，服务端根据顺序和权重返回合适的数据类型。		|
| Accept-Charset					| r	| 通用		| 客户端支持的字符集类型。														|
| Accept-Encoding					| r	| 通用		| 客户端支持的压缩编码方式。													|
| Accept-Language					| r	| 通用		| 客户端支持的语言类型。														|
| Accept-Ranges						| w	| Rang		| 在 Range 请求时返回，通常为 `Accept-Ranges: bytes`，标明返回类型。			|
| Accept-Post						| w	|     		| 在 `POST` 请求时返回允许的 MIME 类型；若服务端不支持返回 415 状态码。			|
| Accept-Patch						| w	|     		| 在 `PATCH` 请求时返回允许的 MIME 类型；若服务端不支持返回 415 状态码。			|
| Access-Control-Allow-Credentials	| w	| CORS		| 允许浏览器读取响应中的认证信息。												|
| Access-Control-Allow-Headers		| w	| CORS		| 允许实际请求中携带的 `Header` 字段。											|
| Access-Control-Allow-Methods		| w	| CORS		| 允许实际请求中使用的 HTTP 方法。												|
| Access-Control-Allow-Origin		| w	| CORS		| 指定允许的请求源，一般为请求中的 `Origin`，部分浏览器不支持 `*`。				|
| Access-Control-Allow-Private-Network	| w  | CORS	| 允许跨域请求访问部署在私网的资源。											|
| Access-Control-Expose-Headers		| w	| CORS		| 允许客户端访问额外的响应 `Header` 信息。										|
| Access-Control-Max-Age			| w	| CORS		| 指定 preflight 请求的结果可以缓存多长时间。									|
| Access-Control-Request-Headers	| r	| CORS		| 请求中需要附带的自定义 `Header` 。											|
| Access-Control-Request-Method		| r	| CORS		| 实际请求所使用的 HTTP 方法。													|
| Access-Control-Request-Private-Network	| r  | CORS	| 请求私网资源时，防止公网站点泄漏内网地址。									|
| Age								| w	| Proxy		| 表示代理缓存的资源时长。														|
| Allow								| w	| 405		| 当返回 405 状态码时，列出允许的请求方法。										|
| Alt-Svc							| w	| HTTP/3	| 服务端通过此 `Header` 表示支持的 HTTP/3 地址和版本。							|
| Authorization						| r	| Auth		| 客户端发送的验证信息。若认证失败或缺失，服务端返回 401 状态码，提示重新认证。		|
| Cache-Control						|	| Cache		| 客户端和服务端分别控制缓存的策略和类型。										|
| Clear-Site-Data					| w	|     		| 服务端返回指令，要求客户端清理缓存数据。										|
| Connection						|	| 通用		| `Close` 表示关闭连接，`Keep-Alive` 表示长连接，`Upgrade` 用于协议升级。		|
| Content-Disposition				| w	| 通用		| 描述响应体内容，例如文件下载的名称或是否直接显示在浏览器中。						|
| Content-Encoding					|	| 通用		| 指示响应体的编码类型，常见的如 `gzip`，由 `Accept-Encoding` 协商决定。			|
| Content-Language					|	| 通用		| 表示响应体使用的语言，通常由 `Accept-Language` 协商。							|
| Content-Length					|	| 通用		| 表示响应体的长度，适用于非分块传输的长连接。									|
| Content-Location					|	| 通用		|																			|
| Content-Range						| w	| Range		| 指示响应体中的一部分数据段。													|
| Content-Security-Policy			| w	| 安全		| CSP 设置，控制浏览器的安全策略，可限制资源加载和跳转规则。						|
| Content-Security-Policy-Report-Only	| w	| 安全	| 仅报告 CSP 违规，不采取实际阻止操作。											|
| Content-Transfer-Encoding			| w	|     		|																			|
| Content-Type						|	| 通用		| 表示响应体的媒体类型，如 `application/json`，`text/html` 等。					|
| Cookie							| r	| Cookie	| 请求时携带的 Cookie 数据。													|
| Cross-Origin-Embedder-Policy		| w	|     		|																			|
| Cross-Origin-Opener-Policy		| w	|     		|																			|
| Cross-Origin-Resource-Policy		| w	|     		|																			|
| DNT (delete)						| r	| Chrome	| 启用 DNT（Do Not Track）后，表示不希望被追踪，具体作用尚不清楚。				|
| Date								|	| 通用		| 请求或响应的时间戳。															|
| Digest							| w	| 通用		| 表示请求资源的摘要信息。														|
| ETag								| w	| Cache		| 响应资源的哈希值，用于客户端校验资源是否改变，避免不必要的下载。					|
| Expect							| r	| 通用		| 发送 `Expect: 100-continue` 时，等待服务端确认再发送请求体。					|
| Expect-CT							| w	| 安全		| 服务端返回证书透明度（CT）相关信息。											|
| Expires							| w	| Cache		| 指定资源缓存的过期时间。														|
| Forwarded							| r	| Proxy		| 记录经过的代理 IP，类似于 `X-Forwarded-For`。								|
| From								| r	|     		| 请求发起者的联系邮箱。														|
| Host								| r	| 通用		| HTTP/1.1 请求中必要的 `Header`，表示请求的目标主机。							|
| If-Match							| r	| Cache		| 发送与之前请求相同的 ETag 值，服务端只有在 ETag 匹配时才返回资源。				|
| If-Modified-Since					| r	| Cache		| 发送资源最后修改时间，用于判断资源是否被修改。若未修改则返回 304 状态码。			|
| If-None-Match						| r	| Cache		| 与 `If-Match` 类似，使用 ETag 校验资源是否变更，若未变更则返回 304 状态码。		|
| If-Range							| r	| Cache		| 在 Range 请求和 304 缓存机制组合时使用。										|
| If-Unmodified-Since				| r	| Cache		| 判断资源在指定时间后是否修改，若未修改则返回 412 状态码。						|
| Keep-Alive						|	| 通用		| 在长连接下设置的 Keep-Alive 配置。											|
| Last-Event-Id						| r	| SSE		| 用于记录上次 SSE 返回的事件 ID，恢复连接时保持正确的状态。						|
| Last-Modified						| w	| Cache		| 响应中返回资源的最后修改时间。												|
| Location							| w	| Redirect	| 用于 HTTP 重定向时，指定新的请求 URL。										|
| Origin							| r	| CORS/WS	| 指定请求源，特别是 CORS 或 WebSocket 升级请求。								|
| Pragma (delete)					|	| Cache		| 用于 HTTP/1.0，功能类似于 `Cache-Control`。									|
| Proxy-Authenticate				| w	| Proxy/Auth	| 在代理服务器需要身份验证时，返回该 `Header` 和 407 状态码。				|
| Proxy-Authorization				| r	| Proxy/Auth	| 客户端发送的代理验证信息。												|
| Public-Key-Pins					| w	| 安全/HPKP	| HTTP 公共密钥钉住（HPKP）策略，记录证书的允许的多个hash，防止证书伪造。			|
| Range								| r	| Range		| 客户端请求服务器返回指定范围的资源。											|
| Referer							| r	| 安全		| 发起请求的页面地址，若为跨域请求，部分浏览器可能会屏蔽此 `Header`。				|
| Referrer-Policy					| w	| 安全		| 控制 `Referer` 的发送规则。													|
| Retry-After						| w	|     		| 表示请求被拒绝后，客户端应该等多久再尝试访问。									|
| Sec-WebSocket-Accept				| w	| ws		| 值为 `Sec-WebSocket-Key` 加固定字符串 "258EAFA5-E914-47DA-95CA-C5AB0DC85B11" 后计算 SHA1，用于验证 WebSocket 握手。 |
| Sec-WebSocket-Key					| r	| ws		| 随机字符串。																|
| Sec-WebSocket-Protocol			| r	| ws		| WebSocket 客户端支持的扩展协议。												|
| Sec-WebSocket-Version				| r	| ws		| WebSocket 协议的版本，通常为 13。											|
| Server							| w	| 通用		| 表示服务端信息。建议不要返回详细版本信息以防止攻击。							|
| Server-Timing						| w	| debug		| 返回服务端处理请求的耗时信息，显示在浏览器 Network 面板 Timing 栏，与链路追踪的 span 类似。|
| Set-Cookie						| w	| Cookie	| 服务端返回的设置 Cookie 信息。												|
| SourceMap							| w	| debug		| 指定 `.min.js` 文件对应的 `.js.map` 文件，用于加载 JavaScript 调试信息。		|
| Strict-Transport-Security			| w	| https		| HSTS 策略，指定多个 HTTPS 证书的哈希值用于客户端验证证书。服务端会通过 308 重定向跳转到 HTTPS。|
| TE								| r	| 通用		| 指定支持的传输编码方式。														|
| Timing-Allow-Origin				| w	| CORS		| 跨域请求时允许的 `Timing-Allow-Origin` 值。									|
| Trailer							| w	| 通用		| 分段传输时，指定在返回主体后再返回的 header 信息。								|
| Transfer-Encoding					| w	| 通用		| 表示跳对跳之间的传输编码方式，与 `Accept-Encoding` 类似。						|
| Upgrade							| r	| ws		| 在 Upgrade 机制时发送，例如 WebSocket 握手时使用 `Upgrade: websocket`，成功后返回 101 状态码。|
| Upgrade-Insecure-Requests			| r	| chrome	| 指示下一个请求使用 HTTPS 协议。Chrome 70 之后支持，如果 CSP 响应了该 header，下一个请求会自动变成 HTTPS，无需 30x 重定向。|
| User-Agent						| r	| 通用		| 记录客户端信息。																|
| Vary								| w	| 通用		| 表示服务端支持的协商 header。												|
| Via								| w	| Proxy		| 指明响应经过的代理服务器信息。												|
| WWW-Authenticate					| w	| auth		| 表示客户端需要验证，通常与 401 状态码一起返回，用于提示用户输入认证信息。		|
| X-Content-Type-Options			| w	| 安全		| 强制要求响应返回 `Content-Type` header，防止浏览器对响应内容类型进行转换。		|
| X-DNS-Prefetch-Control			| w	| 通用		| 启用 DNS 预读取功能，提前解析 DNS 减少请求时间。								|
| X-Forwarded-For					| r	| Proxy		| 与 `Forwarded` 类似，记录经过的代理 IP。										|
| X-Forwarded-Host					| r	| Proxy		| 记录最初请求的 Host 值。														|
| X-Forwarded-Proto					| r	| Proxy		| 记录代理端对端间使用的协议。													|
| X-Frame-Options					| w	| 安全		| 指定 Frame 嵌套策略，禁止网站被嵌入到 iframe 中，防止点击劫持攻击。				|
| X-Powered-By						| w	| 通用		| 用于表明后端技术栈，暴露版本信息可能引发安全漏洞攻击，建议删除。					|
| X-XSS-Protection					| w	| 安全		| 启用浏览器的 XSS 防护功能。													|
 