# HTTP Response Status

HTTP response status codes indicate whether a specific HTTP request has been successfully completed. 
They are categorized into five classes: **Informational responses**, **Successful responses**, **Redirection messages**, **Client error responses**, and **Server error responses**.

| Status | Text                            | RFC              | Description                                                                                |
| ------ | ------------------------------- | ---------------- | ------------------------------------------------------------------------------------------ |
| 100    | Continue                        | RFC 7231, 6.2.1  | Sent when the request includes `Expect: 100-continue`; the server allows sending the body. |
| 101    | Switching Protocols             | RFC 7231, 6.2.2  | Indicates successful protocol switch (e.g., `Upgrade: websocket`).                         |
| 102    | Processing                      | RFC 2518, 10.1   | Temporary status while the request is being processed; final status sent afterward.        |
| 103    | Early Hints                     | RFC 8297         | Sends early hints (e.g., preload CSS or JS) before the final response.                     |
| 200    | OK                              | RFC 7231, 6.3.1  | Standard response for a successful request.                                                |
| 201    | Created                         | RFC 7231, 6.3.2  | Resource created successfully, typically for POST requests in RESTful APIs.                |
| 202    | Accepted                        | RFC 7231, 6.3.3  | Request accepted for processing, but not completed (asynchronous).                         |
| 203    | Non-Authoritative Information   | RFC 7231, 6.3.4  | Response modified by a proxy, not the original server.                                     |
| 204    | No Content                      | RFC 7231, 6.3.5  | Successful request, no content returned. Often used for OPTIONS requests in CORS.          |
| 205    | Reset Content                   | RFC 7231, 6.3.6  | Instructs client to reset view, e.g., clear form fields after failure.                     |
| 206    | Partial Content                 | RFC 7233, 4.1    | Partial resource returned for `Range` requests.                                            |
| 207    | Multi-Status                    | RFC 4918, 11.1   | Returns multiple status codes in one response, typically used in WebDAV.                   |
| 208    | Already Reported                | RFC 5842, 7.1    | Indicates the resource was already listed in the response to avoid duplication.            |
| 226    | IM Used                         | RFC 3229, 10.4.1 |                                                                                            |
| 300    | Multiple Choices                | RFC 7231, 6.4.1  | Multiple possible redirection targets available.                                           |
| 301    | Moved Permanently               | RFC 7231, 6.4.2  | **Permanent** redirect; method changes to **GET**; location in `Location` header.          |
| 302    | Found                           | RFC 7231, 6.4.3  | **Temporary** redirect; method **unchanged**; location in `Location` header.               |
| 303    | See Other                       | RFC 7231, 6.4.4  | Redirect to a different resource, commonly after a POST.                                   |
| 304    | Not Modified                    | RFC 7232, 4.1    | Resource not modified; client may use cached version (conditional GET).                    |
| 305    | Use Proxy                       | RFC 7231, 6.4.5  | Resource must be accessed through a proxy.                                                 |
| 307    | Temporary Redirect              | RFC 7231, 6.4.7  | **Temporary** redirect; method changes to **GET**; location in `Location` header.          |
| 308    | Permanent Redirect              | RFC 7538, 3      | **Permanent** redirect; method **unchanged**; location in `Location` header.               |
| 400    | Bad Request                     | RFC 7231, 6.5.1  | Client sent an invalid request.                                                            |
| 401    | Unauthorized                    | RFC 7235, 3.1    | Authentication required to access the resource. (e.g., BasicAuth, Digest)                  |
| 402    | Payment Required                | RFC 7231, 6.5.2  | Reserved for future use.                                                                   |
| 403    | Forbidden                       | RFC 7231, 6.5.3  | Access to the resource is forbidden (e.g., IP restriction).                                |
| 404    | Not Found                       | RFC 7231, 6.5.4  | The requested resource does not exist.                                                     |
| 405    | Method Not Allowed              | RFC 7231, 6.5.5  | Request method not allowed. Allowed methods in `Allow` header.                             |
| 406    | Not Acceptable                  | RFC 7231, 6.5.6  | Server cannot generate a response matching the `Accept` header.                            |
| 407    | Proxy Authentication Required   | RFC 7235, 3.2    | Client must authenticate with a proxy.                                                     |
| 408    | Request Timeout                 | RFC 7231, 6.5.7  | Client failed to send the request in time.                                                 |
| 409    | Conflict                        | RFC 7231, 6.5.8  | Request conflicts with the current resource state (e.g., concurrent edits).                |
| 410    | Gone                            | RFC 7231, 6.5.9  | The resource has been permanently deleted.                                                 |
| 411    | Length Required                 | RFC 7231, 6.5.10 | Missing `Content-Length` header; server refuses the request.                               |
| 412    | Precondition Failed             | RFC 7232, 4.2    | Preconditions failed, such as a mismatch in `If-Match` headers.                            |
| 413    | Payload Too Large               | RFC 7231, 6.5.11 | Request body is too large for the server to handle.                                        |
| 414    | URI Too Long                    | RFC 7231, 6.5.12 | Request URI is too long (e.g., excessive query parameters).                                |
| 415    | Unsupported Media Type          | RFC 7231, 6.5.13 | `Content-Type` or `Content-Encoding` is not supported.                                     |
| 416    | Requested Range Not Satisfiable | RFC 7233, 4.4    | Returned when a `Range` request specifies an invalid or unavailable range in the `Content-Range` header.                       |
| 417    | Expectation Failed              | RFC 7231, 6.5.14 | Returned when the server cannot meet the `Expect: 100-continue` header; may also return a 40x code.                            |
| 418    | I'm a Teapot                    | RFC 7168, 2.3.3  |                                                                                            |
| 421    | Misdirected Request             | RFC 7540, 9.1.2  |                                                                                            |
| 422    | Unprocessable Entity            | RFC 4918, 11.2   |                                                                                            |
| 423    | Locked                          | RFC 4918, 11.3   | The resource is locked (e.g., locked via WebDAV).                                          |
| 424    | Failed Dependency               | RFC 4918, 11.4   |                                                                                            |
| 426    | Upgrade Required                | RFC 7231, 6.5.15 |                                                                                            |
| 428    | Precondition Required           | RFC 6585, 3      | Returned when preconditions in headers (e.g., `Expect: 100-continue`) are insufficient.    |
| 429    | Too Many Requests               | RFC 6585, 4      | The user has sent too many requests in a given amount of time (rate limiting).             |
| 431    | Request Header Fields Too Large | RFC 6585, 5      | The server is unwilling to process the request due to overly large headers.                |
| 451    | Unavailable For Legal Reasons   | RFC 7725, 3      | The resource is unavailable for legal or policy reasons.                                   |
| 499    | Client Closed Request           | Nginx specific   | A custom status code in Nginx indicating the client closed the connection before the backend responded (often due to timeout). |
| 500    | Internal Server Error           | RFC 7231, 6.6.1  | An unexpected server-side error occurred.                                                  |
| 501    | Not Implemented                 | RFC 7231, 6.6.2  | Server does not support the request method.                                                |
| 502    | Bad Gateway                     | RFC 7231, 6.6.3  | Invalid response from the upstream server (e.g., reverse proxy backend error).             |
| 503    | Service Unavailable             | RFC 7231, 6.6.4  | Service is unavailable due to timeout, overload, or maintenance.                           |
| 504    | Gateway Timeout                 | RFC 7231, 6.6.5  | No timely response from the upstream server.                                               |
| 505    | HTTP Version Not Supported      | RFC 7231, 6.6.6  | The server does not support the requested HTTP version.                                    |
