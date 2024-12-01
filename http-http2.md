# http2

# http2 握手

# 流帧模型

HTTP2引入了一下的三个新概念：

Stream: 已经建立连接的双向字节流，用唯一ID标示，可以传输一个或多个消息，相当于一个TCP连接。
Message: 逻辑上的HTTP消息，请求或者响应，包含多个frame。
Frame: HTTP2通信的最小单位，二进制头封装，封装HTTP头部或body。

HTTP2是把一个HTTP数据包分成多个帧发送，每个帧有一个二进制头，并把HTTP分成多个独立小帧，多个帧组成一个Message在流中发送。不同流的帧有可能交错到达，帧的报文头中标示了属于哪一个流。

在HTTP1.1时只能使用长连接进行连续复用，浏览器只允许建立6个连接，同时处理6个HTTP请求；在HTTP2由于使用流帧模型

# 帧格式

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

## 头部帧 Headers

## 推送帧 Push

type http2writeData struct {
	streamID  uint32
	p         []byte
	endStream bool
}
type http2writeResHeaders struct {
	streamID    uint32
	httpResCode int      // 0 means no ":status" line
	h           Header   // may be nil
	trailers    []string // if non-nil, which keys of h to write. nil means all.
	endStream   bool

	date          string
	contentType   string
	contentLength string
}


 