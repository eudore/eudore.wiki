# http2

# http2 握手

# 流帧模型

HTTP2引入流帧模型，在建立的一个TCP连接上实现多个Stream和多个Frame传输，每个Stream相互独立允许同时传输多个请求数据，同时存在数据传输优先级；使用不同帧类型可以请求一些独特的功能，例如：Push、Ping、传输速度控制等。

- Connect: 建立的一个TCP连接，在一个连接上存在多个Stream。
- Stream: 已经建立连接的双向字节流，用唯一ID标示，可以传输一个或多个Frame。
- Message: 逻辑上的HTTP消息，请求或者响应，由多个Frame组成。
- Frame: HTTP2通信的最小单位，二进制头封装，封装HTTP头部或body。

> HTTP/1.1连接复用在TCP上同一时间只有一个请求，请求读取完后才是下一个请求；HTTP2多个Stream相互独立，同一时间允许存在多个Stream传输多个请求。只能使用长连接进行连续复用，浏览器只允许HTTP/1.1一个Host建立6个连接，同时处理6个HTTP请求；在HTTP2由于使用流帧模型不存在并发限制。

# 帧格式

HTTP2是把一个HTTP Message包分成多个帧发送，每个帧有一个二进制头，并把HTTP分成多个独立小帧，多个帧组成一个Message在流中发送。不同流的帧有可能交错到达，帧的报文头中标示了属于哪一个流。

> 例如：HTTP请求为一个Header帧+Bodt帧。

```
+-----------------------------------------------+

|                Length (24)                    |

+---------------+---------------+---------------+

|  Type (8)     |  Flags (8)    |

+-+-------------+---------------+-------------------------------+

|R|                Stream Identifier (31)                       |

+=+=============================================================+

|                  Frame Payload (0...)                       ...

+---------------------------------------------------------------+
```

帧头为固定的9个字节（(24+8+8+1+31)/8=9）呈现，变化的为帧的内容(payload)，内容是由帧类型（Type）动态定义。

HTTP/2 协议定义了多种不同类型的帧，用于在客户端和服务器之间进行通信和传输数据。以下是 HTTP/2 中的十种主要帧类型：
- 数据帧（DATA Frame）：用于传输请求和响应中的实际数据。
- 头部帧（HEADERS Frame）：用于发送请求和响应的标头信息，包括请求方法、状态码、响应头等。
- 优先级帧（PRIORITY Frame）：用于指定流的优先级，帮助服务器确定哪些流应该优先处理。
- 重置帧（RST_STREAM Frame）：用于取消或终止流的传输，通常由一个端点发送，以表示不再需要该流。
- 设置帧（SETTINGS Frame）：用于在连接级别或流级别发送配置参数，以调整协议参数，如流的最大并发数、流的最大帧大小等。
- 推送帧（PUSH_PROMISE Frame）：用于服务器向客户端发送关于将要推送资源的信息，客户端可以选择接受或拒绝推送。
- PING 帧（PING Frame）：用于检测连接的健康状态，可以由任何一端发送，另一端回应。
- 窗口更新帧（WINDOW_UPDATE Frame）：用于调整流窗口大小，以控制流的数据流量控制。
- 连接关闭帧（GOAWAY Frame）：用于通知对端连接即将关闭，同时指定最后一个有效的流标识符。
- 阻塞帧（CONTINUATION Frame）：用于分隔 HEADERS 和 PUSH_PROMISE 帧，允许它们跨越多个帧传输。

## 数据帧 Data

数据帧在9字节的固定h2帧后，`Frame Payload`数据为`[]byte`类型，记录Body数据，长度在固定帧头记录。

golang Data帧定义：

```golang
type http2writeData struct {
	streamID  uint32
	p         []byte
	endStream bool
}
```

## 头部帧 Headers

`Frame Payload`数据为`http2 Header`，使用Header记录`:authority`、`:method`、`:path`、`:scheme` 4个Header，记录Host、方法、路径、协议，在h2中不存在请求行和响应行，改为Headers帧记录。

在http中使用字符串键值对保存Headers，但是在请求中存在多次重复；因此在h2中使用HPACK 方式压缩Headers 帧数据，减少传输体积。
- 使用静态哈夫曼编码字符串，减少字符串大小。
- 使用Header索引表，在Connect第一次键值对时并保存到索引表，重复传输时仅传输索引就表示一个Header键值；对于 `User-Agent`、`Host`、`Method`、`Cache-Control`、`Accept *`等Header可以大幅减少传输。

> Headers帧里面的Key传输时为小写，但是按照http标准也是使用首字母大写存取。

## Push帧 

在服务端发送Push帧时设置Method、Path、Headers，服务端会模拟出一个请求传递给服务端应用程序处理，然后发送Push帧返回Headers数据和跟随一个Data帧记录Body给客户端。

## Ping帧

`Frame Payload`数据为固定为`int32(1)`。