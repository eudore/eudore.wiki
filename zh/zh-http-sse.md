## Server-Sent Events (SSE)

**Server-Sent Events (SSE)**（服务器推送事件）是一种基于HTTP协议的单向实时通信技术，允许服务器将数据推送到客户端。
SSE使得客户端能够从服务器接收实时事件，而不需要频繁地轮询。
与WebSocket不同，SSE是单向的，只有服务器可以推送数据到客户端，客户端不能主动发送数据到服务器。

### SSE vs WebSocket

虽然**SSE**和**WebSocket**都用于实现实时通信，但它们有以下几方面的区别：

| 特性				| SSE                                   | WebSocket                              |
|-------------------|---------------------------------------|----------------------------------------|
| **实现协议**		| 基于HTTP协议，支持HTTP/1和HTTP/2，HTTP/3未知(理论可行)	| 独立协议，基于HTTP/1，使用HTTP `Upgrade`机制    |
| **数据传输方向**	| 单向传输（从服务器到客户端）				| 双向传输（客户端和服务器均可发送数据）	|
| **浏览器支持**		| 广泛支持（Chrome、Firefox、Safari等）	| 广泛支持（大部分现代浏览器支持）			|
| **运维配置**		| 需要代理修改Write超时时间					| 需要反向代理配置Upgrade					|
| **应用场景**		| 实时通知、股票报价、新闻推送等			| 在线聊天、多人游戏、实时协作等			|

选择SSE或WebSocket取决于你的应用需求。如果仅需要服务器向客户端发送数据（如实时通知），则SSE通常更为简单和高效；
如果需要双向通信（如在线聊天、协作编辑），WebSocket则是更合适的选择。

### SSE工作原理

SSE通过HTTP**流式响应**将事件数据从服务器推送到客户端。
浏览器会通过 `EventSource` 对象接收这些数据，并进行相应处理。
其他HTTP客户端通过流式解析协议Body读取Event数据。

> 原理参考 `Transfer-Encoding` 的实现和作用。

### 数据格式

SSE Event的格式是基于文本的，并且遵循以下标准字段：

- **id**：事件ID，通常用于标识事件的顺序。客户端可以通过请求头 `Last-Event-ID` 来告知服务器从哪个ID开始推送事件。
- **event**：事件的类型，用于区分不同的事件。在浏览器中，事件类型会分发给与之匹配的监听器。
- **data**：事件的数据内容，服务器推送给客户端的实际数据。多个 `data` 行会被合并为一个事件数据。
- **retry**：重连时间，指定服务器连接断开后客户端等待的时间（以毫秒为单位）。
- **注释**：以 `:` 开头的行是注释，客户端会忽略这些行，用于调试或解释。
- **空行**：多个空行是字段分隔符，多个连续空行表示一个 `Event` 的结束。

### 示例数据格式

```text
id: 1
event: myevent
data: This is some data

: This is a comment

retry: 10000

id: 2
data: This is a new event
```

### Golang SSE示例

以下是一个使用Go语言实现SSE响应的简单示例：

```go
package main

import (
	"fmt"
	"net/http"
)

type Event struct {
	Event string
	Data  string
}

func NewEvents(events <-chan *Event) http.HandlerFunc {
	id := 0
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok || r.Header.Get("Accept") != "text/event-stream" {
			w.WriteHeader(415)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.WriteHeader(http.StatusOK)
		flusher.Flush()

		for event := range events {
			id++
			fmt.Fprintf(w, "id: %d\n", id)
			fmt.Fprintf(w, "data: %s\n", event.Data)
			fmt.Fprintf(w, "event: %s\n", event.Event)
			fmt.Fprint(w, "\n")
			flusher.Flush()
		}
	}
}

func NewPush(events chan<- *Event) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		go func() {
			for i := 0; i < 4; i++ {
				events <- &Event{Event: "messages", Data: "ping"}
			}
		}()
	}
}

func main() {
	sse := make(chan *Event, 10)
	mux := http.NewServeMux()
	mux.HandleFunc("/events", NewEvents(sse))
	mux.HandleFunc("/push", NewPush(sse))
	http.ListenAndServe(":8080", mux)
}
```

**解释**：
- `/push`接口用于创建4条事件数据并写入`chan`。
- `/events`接口从`chan`获取数据并将其格式化为SSE事件返回给客户端。

> [!WARNING]
> 这个示例演示了如何格式化SSE返回数据，并非SSE的完整实现，且`chan`写入的数据只会发送给一个客户端。

### 使用JS客户端连接SSE

客户端通过 `EventSource` 对象来连接SSE服务端，并监听事件。以下是一个JavaScript客户端的例子：

```js
var sse = new EventSource("/events?stream=messages");
sse.onmessage = function (e) {
    console.log(e.data);  // 处理事件数据
};
sse.onerror = function (e) {
    console.error("Error:", e);  // 处理错误
};
```

在浏览器的**Network**标签中，你可以看到一个类型为`EventStream`的请求，当服务器推送数据时，浏览器会显示这些事件。

### 使用curl连接SSE

你也可以使用命令行工具 `curl` 来连接并查看SSE响应：

```bash
curl 'http://{{host}}/events?stream=messages' \
  -H 'Accept: text/event-stream' \
  -H 'Cache-Control: no-cache' \
  -H 'Connection: keep-alive' \
  -H 'Last-Event-ID: 0' 
```

在 `curl` 中，响应会被阻塞，直到SSE结束，每当服务器发送一个SSE事件，命令行就会显示对应的数据。
