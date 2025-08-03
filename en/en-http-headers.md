# HTTP Headers

This document lists HTTP headers I encountered in real-world use, organized with reference to [MDN](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers).

The table includes many common HTTP headers. It will be updated continuously based on practical experience. If you have any questions or suggestions, feel free to discuss them.

The `Type` column indicates whether a header is a request header(r), a response header(w). If blank, it applies to both directions.
If the `Effect` or `Description` column is empty, it means I have not yet fully clarified its meaning.

| Name                                   | Type| Effect     | Description                                                                                            |
| -------------------------------------- | --- | ---------- | ------------------------------------------------------------------------------------------------------ |
| Accept                                 | r   | General    | Indicates acceptable response types to the server, which returns the best match based on order/weight. |
| Accept-Charset                         | r   | General    | Character sets supported by the client.                                                                |
| Accept-Encoding                        | r   | General    | Compression encodings supported by the client.                                                         |
| Accept-Language                        | r   | General    | Languages supported by the client.                                                                     |
| Accept-Ranges                          | w   | Range      | Returned during a Range request, typically as `Accept-Ranges: bytes`, indicating the type of range supported. |
| Accept-Post                            | w   |            | Lists supported MIME types for POST. If unsupported, the server returns 415.                           |
| Accept-Patch                           | w   |            | Lists supported MIME types for PATCH. If unsupported, the server returns 415.                          |
| Access-Control-Allow-Credentials       | w   | CORS       | Allows browser to include credentials in cross-origin requests.                                        |
| Access-Control-Allow-Headers           | w   | CORS       | Lists allowed custom headers in actual requests.                                                       |
| Access-Control-Allow-Methods           | w   | CORS       | Lists allowed HTTP methods in actual requests.                                                         |
| Access-Control-Allow-Origin            | w   | CORS       | Specifies allowed request origins. Browsers may not support `*`.                                       |
| Access-Control-Allow-Private-Network   | w   | CORS       | Allows cross-origin access to resources in a private network.                                          |
| Access-Control-Expose-Headers          | w   | CORS       | Lists additional response headers accessible to the client.                                            |
| Access-Control-Max-Age                 | w   | CORS       | Specifies how long a preflight response can be cached.                                                 |
| Access-Control-Request-Headers         | r   | CORS       | Lists custom headers intended to be sent with actual request.                                          |
| Access-Control-Request-Method          | r   | CORS       | Specifies the HTTP method used in the actual request.                                                  |
| Access-Control-Request-Private-Network | r   | CORS       | Prevents internal network address exposure when requesting private resources.                          |
| Age                                    | w   | Proxy      | Indicates how long a resource has been cached by a proxy.                                              |
| Allow                                  | w   | 405        | Lists allowed request methods when 405 Method Not Allowed is returned.                                 |
| Alt-Svc                                | w   | HTTP/3     | Declares HTTP/3 endpoints and supported versions.                                                      |
| Authorization                          | r   | Auth       | Contains client credentials for authentication; if missing/invalid, server returns 401.                |
| Cache-Control                          |     | Cache      | Controls caching behavior for both client and server.                                           |
| Clear-Site-Data                        | w   |            | Instructs the client to clear cached data.                                                      |
| Connection                             |     | General    | `close` closes the connection; `keep-alive` keeps it alive; `upgrade` triggers protocol switch. |
| Content-Disposition                    | w   | General    | Specifies content presentation (e.g., inline or attachment with filename).                      |
| Content-Encoding                       |     | General    | Specifies body encoding like `gzip`, negotiated via `Accept-Encoding`.                          |
| Content-Language                       |     | General    | Indicates language of the response, negotiated via `Accept-Language`.                           |
| Content-Length                         |     | General    | Length of the response body; used in non-chunked long connections.                              |
| Content-Location                       |     | General    |                                                                                                 |
| Content-Range                          | w   | Range      | Specifies the range portion in the response body.                                               |
| Content-Security-Policy                | w   | Security   | Controls resource loading and redirection via CSP rules.                                        |
| Content-Security-Policy-Report-Only    | w   | Security   | Only reports CSP violations, without enforcing them.                                            |
| Content-Transfer-Encoding              | w   |            |                                                                                                 |
| Content-Type                           |     | General    | Specifies media type (e.g., `application/json`, `text/html`).                                   |
| Cookie                                 | r   | Cookie     | Carries cookies in the request.                                                                 |
| Cross-Origin-Embedder-Policy           | w   |            |                                                                                                 |
| Cross-Origin-Opener-Policy             | w   |            |                                                                                                 |
| Cross-Origin-Resource-Policy           | w   |            |                                                                                                 |
| DNT                                    | r   | Chrome     | Do Not Track setting; indicates user doesn't want to be tracked.                                |
| Date                                   |     | General    | Timestamp of the request or response.                                                           |
| Digest                                 | w   | General    | Indicates hash/digest of the requested resource.                                                |
| ETag                                   | w   | Cache      | Resource hash used for validation and cache control.                                            |
| Expect                                 | r   | General    | Used with `Expect: 100-continue` to defer request body until approved.                          |
| Expect-CT                              | w   | Security   | Certificate Transparency policy info.                                                           |
| Expires                                | w   | Cache      | Resource expiration time.                                                                       |
| Forwarded                              | r   | Proxy      | Tracks proxy IPs, similar to `X-Forwarded-For`.                                                 |
| From                                   | r   |            | Email address of request originator.                                                            |
| Host                                   | r   | General    | Required in HTTP/1.1; indicates target host of the request.                                     |
| If-Match                               | r   | Cache      | Returns resource only if ETag matches.                                                          |
| If-Modified-Since                      | r   | Cache      | Returns 304 if resource hasn't changed since the provided timestamp.                            |
| If-None-Match                          | r   | Cache      | Returns 304 if ETag matches (i.e., resource unchanged).                     |
| If-Range                               | r   | Cache      | Combines Range requests and conditional requests with 304 fallback.         |
| If-Unmodified-Since                    | r   | Cache      | Returns 412 if resource was modified after the given time.                  |
| Keep-Alive                             |     | General    | Controls connection persistence settings.                                   |
| Last-Event-Id                          | r   | SSE        | Event ID from previous Server-Sent Events connection to resume state.       |
| Last-Modified                          | w   | Cache      | Server's last modification timestamp of the resource.                       |
| Location                               | w   | Redirect   | Specifies the target URL for redirection.                                   |
| Origin                                 | r   | CORS/WS    | Indicates the origin of the request (especially CORS or WebSocket).         |
| Pragma                                 |     | Cache      | HTTP/1.0 cache control (legacy, similar to `Cache-Control`).                |
| Proxy-Authenticate                     | w   | Proxy/Auth | Returned with 407 to prompt client for proxy credentials.                   |
| Proxy-Authorization                    | r   | Proxy/Auth | Sends proxy credentials from client.                                        |
| Public-Key-Pins                        | w   | Security   | Deprecated HPKP; restricts certificates using public key hashes.            |
| Range                                  | r   | Range      | Requests specific range of a resource.                                      |
| Referer                                | r   | Security   | Referring page URL; some browsers suppress it for cross-origin requests.    |
| Referrer-Policy                        | w   | Security   | Controls when and how `Referer` is sent.                                    |
| Retry-After                            | w   |            | Indicates how long the client should wait before retrying.                  |
| Sec-WebSocket-Accept                   | w   | WS         | SHA1 of `Sec-WebSocket-Key` + magic string for handshake validation.        |
| Sec-WebSocket-Key                      | r   | WS         | Random string sent by WebSocket client.                                     |
| Sec-WebSocket-Protocol                 | r   | WS         | WebSocket subprotocols the client supports.                                 |
| Sec-WebSocket-Version                  | r   | WS         | WebSocket protocol version (usually 13).                                    |
| Server                                 | w   | General    | Server software name; avoid disclosing detailed version for security.       |
| Server-Timing                          | w   | Debug      | Measures backend processing time for performance debugging.                 |
| Set-Cookie                             | w   | Cookie     | Sets cookies on the client.                                                 |
| SourceMap                              | w   | Debug      | Associates `.min.js` files with `.map` for JavaScript debugging.            |
| Strict-Transport-Security              | w   | HTTPS      | HSTS policy to enforce HTTPS and validate pinned certificate hashes.        |
| TE                                     | r   | General    | Specifies transfer encoding the client supports.                            |
| Timing-Allow-Origin                    | w   | CORS       | Specifies which origins can access timing information.                      |
| Trailer                                | w   | General    | Indicates which headers are sent after the message body (chunked encoding). |
| Transfer-Encoding                      | w   | General    | Indicates transfer encoding for hop-by-hop communication.                   |
| Upgrade                                | r   | WS         | Sent during protocol upgrade (e.g., `Upgrade: websocket`).                  |
| Upgrade-Insecure-Requests              | r   | Chrome     | Tells browser to prefer HTTPS on next request (used by Chrome since v70).   |
| User-Agent                             | r   | General    | Identifies the client software.                                             |
| Vary                                   | w   | General    | Lists request headers that affect response content (for caching).           |
| Via                                    | w   | Proxy      | Lists intermediary proxies used.                                            |
| WWW-Authenticate                       | w   | Auth       | Returned with 401 to trigger authentication (e.g., Basic/Digest).           |
| X-Content-Type-Options                 | w   | Security   | Enforces `Content-Type` to prevent MIME-sniffing attacks.                   |
| X-DNS-Prefetch-Control                 | w   | General    | Enables/disables DNS prefetching.                                           |
| X-Forwarded-For                        | r   | Proxy      | Lists client and proxy IPs (similar to `Forwarded`).                        |
| X-Forwarded-Host                       | r   | Proxy      | Original `Host` header value before proxy.                                  |
| X-Forwarded-Proto                      | r   | Proxy      | Protocol (HTTP or HTTPS) used between client and proxy.                     |
| X-Frame-Options                        | w   | Security   | Prevents iframe embedding to mitigate clickjacking.                         |
| X-Powered-By                           | w   | General    | Indicates server-side framework or tech stack; recommended to remove.       |
| X-XSS-Protection                       | w   | Security   | Enables XSS protection in browsers.                                         |
