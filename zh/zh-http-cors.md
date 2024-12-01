# CORS

跨域资源共享(Cross-Origin Resource Sharing)

# Header Key

粗体Header Key是必要Header，类型表示这个Header是出现在请求还是响应之中。

|  Header Key |  类型 |  描述 |
| ------------ | ------------ | ------------ |
| **Origin** | Request Header | 记录请求源站地址 |
| **Access-Control-Request-Method** | Request Header | 记录请求方法 |
| Access-Control-Request-Headers | Request Header | 记录请求的额外Header Key |
| **Access-Control-Allow-Origin** | Response Header | 响应`Origin Header`，指定允许请求的源站地址，一般值为'*'或者Origin的值 |
| **Access-Control-Allow-Methods** | Response Header | 响应`Access-Control-Request-Method Header`，指定源站允许使用的请求方法 |
| Access-Control-Allow-Headers | Response Header | 响应`Access-Control-Request-Headers Header`，指定客户端在请求中允许额外添加的Header Key |
| Access-Control-Allow-Credentials | Response Header | 允许浏览器读取Response的认证内容，例如Cookie |
| Access-Control-Expose-Headers | Response Header | 指定客户端在响应中允许额外读取Headers |
| Access-Control-Max-Age | Response Header | 指定浏览器对跨域请求的结果可以被缓存多久 |
| Access-Control-Request-Private-Network | Request Header | 表示是一个公网源站在请求私网源站 |
| Access-Control-Allow-Private-Network | Response Header | 允许公网源站请求私网域名源站 |
| Timing-Allow-Origin | Response Header | 允许其访问Resource Timing API提供的相关信息 |


- Access-Control-Expose-Headers 跨域请求完成后，如果客户端读取Response Header，除了Cache-Control、Content-Language、Content-Type、Expires、Last-Modified、Pragma六个基本Header，其他Header无法读取到，需要在Access-Control-Expose-Headers中指定才能读取到。
- Access-Control-Max-Age 指定跨域验证缓存时间，不用每次跨域都要options验证，减少服务端压力。 在Firefox中，上限是24小时 （即86400秒），而在Chromium 中则是10分钟（即600秒）。Chromium 同时规定了一个默认值 5 秒。如果值为 -1，则表示禁用缓存，每一次请求都需要提供预检请求，即用OPTIONS请求进行检测。
- Access-Control-Request/Allow-Private-Network 在Chrome100左右版本添加的新特性，防止使用浏览器在访问公网站点时，公网站点使用ajax/fetch去请求存在私网上的内部站点进行恶意攻击。

# 浏览器请求

浏览器发送跨域请求时，先判断原始请求是否为简单请求，是简单请求就直接访问；如果不是简单请求，就会自动发送一个同路径的Options请求，进行跨域请求检查；如果Response Header的值满足CORS响应的请求规则，浏览器将发生原始请求，否则就不会发送原始请求并浏览器报错。

### 简单请求

简单请求必须满足以下全部条件
- 请求方法为`HEAD`、`GET`、`POST`之一。
- 设置的请求Headers只有`Accept`、`Accept-Language`、`Content-Language`、`Last-Event-ID`、`Content-Type`等。
- 请求Header `Content-Type`的值为`application/x-www-form-urlencoded`、`multipart/form-data`、`text/plain`之一。

### Options请求

**Options请求一定包含`Origin`和`Access-Control-Request-Method`两个Request Header**，如果原始请求Header包含额外Header Key，会存在`Access-Control-Request-Headers`记录额外Request Header Key。

对于Options请求方法和CORS Headers服务端会一对一做出响应:
- 请求`Options`方法 返回`204`状态码 服务端遇到`Options`方法时直接结束请求没有Body内容。
- 请求`Origin` 返回`Access-Control-Allow-Origin` 记录允许的Origin值。
- 请求`Access-Control-Request-Method` 返回`Access-Control-Allow-Methods` 记录允许的请求方法。
- 请求`Access-Control-Request-Headers` 返回`Access-Control-Allow-Headers` 记录额外使用的请求Header Key。

所以正常Options请求的状态码为204，Response Header一定包含`Access-Control-Allow-Origin`和`Access-Control-Allow-Methods`。

可能存在Response Header `Access-Control-Allow-Credentials`、`Access-Control-Allow-Headers`、`Access-Control-Expose-Headers`、`Access-Control-Max-Age`


### 原始请求

跨域请求和非跨域请求仅添加了`Origin` Header，因此Response Header也会存在`Access-Control-Allow-Origin`。

> 只有跨域请求和Websocket请求存在`Origin` Header。

# 服务端验证

CORS所有请求必须包含Origin Header,如果发送一个非简单请求：
- 客户端发送带Origin Header的Options方法请求。
- 服务端验证Orgin是否是允许值，不允许返回403，允许返回204以及允许时的各种信息Header包含`Access-Control-Allow-Origin`。
- 客户端在Options验证通过后，检查是否可以发送非简单请求，如果允许就继续执行请求，发送非简单请求并带有Origin Header。
- 服务端验证非简单请求第一步还是验证Origin是否是允许的，不允许返回403，允许添加`Access-Control-Allow-Origin` Header并继续下一步程序处理。

建议启动两个端口服务，参考开源CORS实现逻辑，从零写一遍CORS服务端逻辑，观察浏览器报错看一遍什么清楚了。
