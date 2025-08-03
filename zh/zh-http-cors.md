# CORS（跨域资源共享）

**跨域资源共享**（Cross-Origin Resource Sharing，CORS）是现代Web应用中的一项重要技术，
用于允许或限制从不同源站点（域名、协议或端口不同）发出的HTTP请求，以访问受保护的资源。
CORS是一种机制，服务器可以通过设置特定的HTTP响应头来告诉浏览器，允许从特定源站访问其资源。

## CORS Header

以下是CORS请求和响应过程中，重要的Header，它们分为请求头（Request Headers）和响应头（Response Headers）：

| **Header** | **类型** | **描述** |
| -------------- | -------- | ------- |
| **Origin** | Request Header | 记录请求源站地址（即发起请求的域名、协议和端口），**一定发送**。 |
| **Access-Control-Request-Method** | Request Header | 记录请求使用的HTTP方法（如`GET`、`POST`等）。 |
| Access-Control-Request-Headers | Request Header | 记录请求中额外包含的Header。 |
| **Access-Control-Allow-Origin** | Response Header | 响应请求中的`Origin`，指定允许访问的源站地址，通常为`*`或请求的`Origin`，**一定响应**。 |
| **Access-Control-Allow-Methods** | Response Header | 响应请求中的`Access-Control-Request-Method`，指定服务器允许的请求方法。 |
| Access-Control-Allow-Headers | Response Header | 响应请求中的`Access-Control-Request-Headers`，指定允许的请求头。 |
| Access-Control-Allow-Credentials | Response Header | 允许浏览器发送认证信息（如Cookie）。 |
| Access-Control-Expose-Headers | Response Header | 指定客户端可以读取的额外响应Header。 |
| Access-Control-Max-Age | Response Header | 指定浏览器可以缓存预检请求（OPTIONS请求）的时间，减少服务器压力。 |
| Access-Control-Request-Private-Network | Request Header | 表示请求来自公网，访问私网资源。 |
| Access-Control-Allow-Private-Network | Response Header | 允许公网源站访问私网资源。 |
| Timing-Allow-Origin | Response Header | 允许访问Resource Timing API提供的资源信息。 |

## CORS 请求过程

浏览器发起跨域请求时，通常会有两个步骤：

1. **简单请求**：如果请求满足一定条件，浏览器直接发起请求。
2. **复杂请求**：如果请求不满足简单请求的条件，浏览器会先发起一个预检请求（`OPTIONS` 请求），以检查服务器是否允许该请求。

### 简单请求

简单请求是指同时符合以下条件的请求：

- **请求方法**：只能是`HEAD`、`GET`、`POST`之一。
- **请求头限制**：请求头只能包含以下几种标准字段：`Accept`、`Accept-Language`、`Content-Language`、`Last-Event-ID`、`Content-Type`。
- **`Content-Type`的值**：只能是`application/x-www-form-urlencoded`、`multipart/form-data`、`text/plain`之一。

如果请求符合上述条件，它会被认为是“简单请求”，浏览器会直接发起请求。

### Options预检请求

对于**非简单请求**，浏览器会首先发起一个`OPTIONS`请求（即预检请求）来检查目标服务器是否允许该跨域请求。
这是通过以下Header进行检查：

- **Origin**：请求源（即发起请求的站点）。
- **Access-Control-Request-Method**：原始请求使用的方法（如`POST`、`PUT`等）。
- **Access-Control-Request-Headers**：原始请求中使用的额外Header。

服务器在响应时会返回相应的CORS Header，以允许或拒绝跨域请求：

- **Access-Control-Allow-Origin**：允许跨域访问的源站（可以是`*`或具体的源站）。
- **Access-Control-Allow-Methods**：允许客户端发送的请求方法（如`GET`、`POST`等）。
- **Access-Control-Allow-Headers**：允许客户端读取的Header。

预检请求通过通常返回状态为`204 No Content`，然后浏览器会继续进行实际的跨域请求，如果服务端响应非20x状态码，浏览器就阻止后续请求。

### 原始请求

一旦预检请求通过，浏览器就会发起原始请求。原始请求与非跨域请求的唯一区别在于，它会带上`Origin` Header，表示请求的来源。
响应的Header会包含`Access-Control-Allow-Origin`，指示是否允许该来源的请求。

> [!TIP]
> 只有 `CORS` 和 `WebSocket` 请求会包含`Origin` Header。

## CORS 服务端验证

CORS所有请求必须包含`Origin` Header。
对于非简单请求，客户端会先发送带有`Origin` Header的`OPTIONS`请求，服务端会根据以下步骤进行验证：

1. **判断同源**：检查`Origin`是否空或 `Origin == Host`，对应这样的同源请求则跳过后续。

2. **检查`Origin`**：服务器验证请求的`Origin`是否在允许的范围内。如果不允许，返回403禁止访问。

3. **响应Header**：如果是非`OPTIONS` 方法的正常请求，返回 `Access-Control-Allow-Origin`响应 `Origin` 请求，然后继续后续请求处理；  
如果是 `OPTIONS` 方法的预检请求，不仅返回`Access-Control-Allow-Origin`，还需要返回其他 `CORS` 响应Header，  
并且设置响应状态码204和结束请求处理。  

客户端在`OPTIONS`方法预检请求通过后，继续发送原始请求。服务端再次验证请求的`Origin`，如果允许，继续处理请求并返回响应。

## CORS 其他Header

- **Access-Control-Allow-Credentials**：指示是否允许浏览器发送身份凭证（如Cookie）和认证信息。  
只有当此Header设置为`true`时，浏览器才会在跨域请求中发送Cookie或HTTP认证信息。

- **Access-Control-Expose-Headers**：指定哪些响应头是可以被浏览器客户端访问的。  
默认情况下，只有`Cache-Control`、`Content-Language`、`Content-Type`、`Expires`、`Last-Modified`、`Pragma`等响应头可被客户端访问。  
如果你需要让客户端访问其他头，必须在此头中进行声明。
  
- **Access-Control-Max-Age**：指定浏览器可以缓存预检请求的响应结果的最大时间。通过这个设置，可以减少跨域请求时的预检开销。  
例如，`Access-Control-Max-Age: 86400`表示浏览器可以缓存24小时。  
需要注意的是，不同浏览器的缓存时间限制可能不同（例如，Firefox上限为24小时，而Chromium是10分钟）。

- **Access-Control-Request**：在Chrome100左右版本添加的新特性，防止使用浏览器在访问公网站点时，  
公网站点使用ajax/fetch去请求存在私网上的内部站点进行恶意攻击，允许时使用 `Allow-Private-Network` 响应请求。

## CORS 安全性

- **Origin Header**：服务器仅验证`Origin` Header，允许可信源访问资源。为了防止恶意网站伪造请求，确保只有授权的源站可以访问数据。
- **避免使用`*`**：在`Access-Control-Allow-Origin`中尽量避免使用`*`，特别是在涉及敏感数据时，最好指定具体的域名，增加安全性。

## CORS 实现

为了更好地理解CORS的工作原理，建议在开发时通过创建多个端口或服务来模拟跨域请求，并观察浏览器如何根据CORS响应处理请求。
这样能帮助你更清晰地理解预检请求、原始请求及服务端的处理逻辑。

通过正确配置CORS，我们可以有效管理和控制不同来源的请求权限，保护资源免受恶意跨域攻击，同时优化用户体验。