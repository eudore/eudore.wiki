# Server-sent events

服务器发送事件(SSE)

SSE（Server-Sent Events）和 WebSocket 都是用于HTTP实现实时通信的技术，但它们有一些重要的区别：

1. 实现：
   - SSE 实现使用了HTTP协议，支持http和http2，http3未知(理论可行)。
   - WebSocket 是一种独立的协议，它建立在 TCP 上，基于`HTTP Upgrade`机制。

2. 数据传输方式：
   - SSE 是单向的，服务器向客户端推送数据，但客户端不能主动向服务器发送数据。
   - WebSocket 是双向的，客户端和服务器都可以在任何时候发送数据。

3. 浏览器支持：
   - SSE 在现代浏览器中得到广泛支持，包括 Chrome、Firefox、Safari 和 Edge。
   - WebSocket 也在现代浏览器中得到广泛支持，但需要注意一些旧版本浏览器可能不支持或存在限制。

4. 应用场景：
   - SSE 通常用于单向数据流，例如实时通知、新闻推送、股票市场报价等场景，其中服务器主动向客户端推送数据。
   - WebSocket 通常用于需要双向通信的应用程序，如在线聊天、协同编辑、在线游戏等，客户端和服务器都需要能够主动发送和接收数据。

选择 SSE 还是 WebSocket 取决于你的应用需求。如果只需要服务器向客户端推送数据，而客户端不需要向服务器发送数据，SSE 可能更简单和适用。如果需要双向通信或更高级的实时功能，WebSocket 可能更合适。

> SSE原理：通过HTTP流式响应，每次返回可以一个Event数据内容，然后客户端接收处理。

# 数据格式

规范中规定了下面这些字段：
- id 事件 ID，会成为当前`Event`对象的顺序ID，在建立SSE连接请求时，可以附加请求Header `Last-Event-ID`，服务端从lastid开始返回数据。
- event 标识事件的类型；在浏览器会将消息分发给 `sse.addEventListener('event type',(e)=>{})` 注册的监听器，否正会又 `onmessage` 监听器处理事件。
- data 消息的数据字段。当 EventSource 接收到多个以 data: 开头的连续行时，会将它们连接起来，在它们之间插入一个换行符，末尾的换行符会被删除。
- retry 重新连接的等待时间。如果与服务端连接断开，会等待指定时间后自动重新连接，以毫秒为单位指定重新连接的时间。
- `': '`为前缀表示是一个注释内容，客户端会忽略消息，用于调试或Event详细说明。
- 空行 一个或多个连续空行表示一个Event的结尾。


以下是一个完整的 SSE 数据格式示例：

```
id: 1
event: myevent
data: This is some data

: This is a comment

retry: 10000

id: 2
data: This is a new event
```

# 使用Golang简单Event演示

```golang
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

通过`/push`接口会创建4条数据写入给chan；使用`/events`接口从chan获得Event，并按照数据格式将Event写入响应。

> 注意：这只是SSE返回数据格式的演示，并不是SSE完整实现。

> 在Golang中正式环境可以使用`github.com/r3labs/sse`库，功能完善且维护状态相对良好。

# 使用js客户端连接

客户端通过监听一个特定的 HTTP 接口来接收 SSE 事件，当服务器端有新数据推送时，会使用这种格式将数据发送到客户端。
客户端可以通过解析这些数据来处理和显示实时信息。
通常，浏览器提供了一个 `EventSource` 对象，用于简化 SSE 的处理和使用。

在控制台Network请求中，SSE请求存在EventStream页面可以看到服务端响应的Event。

```js
	var sse = new EventSource("/events?stream=messages");
	sse.onmessage = function (e) {
		console.log(e)
	}
	sse.onerror = function (e) {
		console.log(e)
	}
````

# curl连接

使用命令行发送curl请求也查看SSE响应，在curl中会阻塞响应，每当服务端返回Event时，在命令行就会显示SSE数据格式。

```bash
curl 'http://{{host}}/events?stream=messages' \
  -H 'Accept: text/event-stream' \
  -H 'Cache-Control: no-cache' \
  -H 'Connection: keep-alive' \
  -H 'Last-Event-ID: 0' 
```