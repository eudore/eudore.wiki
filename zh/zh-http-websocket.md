# WebSocket

WebSocket 是一种全双工通信协议，允许客户端与服务端在单个 TCP 连接上实现实时数据交换。详细信息请参考 [RFC 6455](https://tools.ietf.org/html/rfc6455)。

## 协议握手

协议的握手基于 HTTP 的 `Upgrade` 机制，通过劫持 TCP 连接，实现协议切换到 WebSocket。  

### 请求示例

以下是一个典型的 WebSocket 握手请求头：

```bash
GET /chat HTTP/1.1
Host: server.example.com
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Key: x3JJHMbDL1EzLkh9GBhXDw==
Sec-WebSocket-Protocol: chat, superchat
Sec-WebSocket-Version: 13
Origin: http://example.com
```

#### 关键 Header 说明

- **Upgrade: websocket**  
  表示请求协议升级为 WebSocket。

- **Connection: Upgrade**  
  指示这是一次协议升级请求。

- **Sec-WebSocket-Key**  
  一个随机生成的 Base64 字符串，用于服务端验证请求的合法性。服务端需返回 `Sec-WebSocket-Accept`，其值为 `Sec-WebSocket-Key` 拼接固定字符串 `258EAFA5-E914-47DA-95CA-C5AB0DC85B11` 后计算的 SHA1 哈希值。

- **Sec-WebSocket-Protocol**  
  指定客户端支持的子协议列表。

- **Sec-WebSocket-Version**  
  表示 WebSocket 协议版本，通常为 `13`。

- **Origin**  
  表示请求的来源域名，用于安全校验。这是 WebSocket 使用 `Origin` Header 的两种场景之一（另一种是 CORS）。

> [!TIP]
> `Upgrade` 机制只能使用http/1.1版本；在支持h2时tls扩展协议指定为http/1.1，避免建立h2版本连接。


### 响应示例

以下是服务端对上述 WebSocket 握手请求的典型响应头：

```bash
HTTP/1.1 101 Switching Protocols
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Accept: HSmrc0sMlYUkAGmm5OPpG2HaGWk=
Sec-WebSocket-Protocol: chat
```

#### 关键 Header 说明

- **HTTP/1.1 101 Switching Protocols**  
  状态行表示协议切换成功，服务端同意将协议从 HTTP 升级到 WebSocket。

- **Upgrade: websocket**  
  确认协议升级为 WebSocket。

- **Connection: Upgrade**  
  确认当前连接已升级。

- **Sec-WebSocket-Accept**  
  服务端返回的验证值，通过将客户端提供的 `Sec-WebSocket-Key` 拼接固定字符串 `258EAFA5-E914-47DA-95CA-C5AB0DC85B11` 后计算 SHA1 哈希值，并将结果转换为 Base64 编码。

- **Sec-WebSocket-Protocol**  
  确认协商的子协议。在多个选项中，服务端选择支持的协议（如 `chat`），并将其返回。如果客户端未提供 `Sec-WebSocket-Protocol`，服务端可以省略该 Header。

### 响应说明

1. **握手完成后**: 服务端和客户端的连接正式切换为 WebSocket 协议。后续通信将基于二进制帧格式在同一 TCP 连接上进行。
2. **安全校验**: `Sec-WebSocket-Accept` 用于确保握手请求的合法性，避免伪造请求。
3. **子协议协商**: 子协议的选择由服务端决定，未匹配到时可以省略返回协议，客户端需自行处理。

## 消息帧结构

WebSocket 协议采用分帧二进制格式传输数据，帧类型包括以下几种：
- **继续帧**(Continuation Frame)
- **文本帧**(Text Frame)
- **二进制帧**(Binary Frame)
- **Ping 帧**
- **Pong 帧**
- **关闭帧**(Close Frame)

### 帧使用场景

1. **继续帧**  
   当数据较大需要分多次发送时，使用继续帧传递后续数据。  
   例如，在`gobwas`库的示例代码中，就有对继续帧的应用。

2. **文本帧 & 二进制帧**
  - 文本帧用于发送可显示的文本数据。
  - 二进制帧用于传输二进制数据，特别是在某些包含特殊字符的数据无法通过文本帧读取的情况下。

3. **关闭帧**  
   通常在连接关闭时发送关闭帧，用于通知对方关闭连接。浏览器大多会在关闭连接时自动发送关闭帧。

4. **Ping帧 & Pong帧**
  - Ping帧通常用于发送心跳包，检测连接是否仍然保持活跃。
  - 部分浏览器在收到Ping帧后会自动回复Pong帧，无需额外代码处理。

通过合理使用不同类型的帧，可以确保WebSocket连接的稳定性和高效性。
### 帧结构示意图

下图展示了 WebSocket 帧的二进制结构（来源于 [RFC 6455, 第 5.2 节](https://tools.ietf.org/html/rfc6455#section-5.2)）：

```
  0                               1
  0 1 2 3 4 5 6 7 8 9 a b c d e f 0 1 2 3 4 5 6 7 8 9 a b c d e f
 +-+-+-+-+-------+-+-------------+-------------------------------+
 |F|R|R|R| opcode|M| Payload len |    Extended payload length    |
 |I|S|S|S|  (4)  |A|     (7)     |             (16/64)           |
 |N|V|V|V|       |S|             |   (if payload len==126/127)   |
 | |1|2|3|       |K|             |                               |
 +-+-+-+-+-------+-+-------------+ - - - - - - - - - - - - - - - +
 |     Extended payload length continued, if payload len == 127  |
 + - - - - - - - - - - - - - - - +-------------------------------+
 |                               |Masking-key, if MASK set to 1  |
 +-------------------------------+-------------------------------+
 | Masking-key (continued)       |          Payload Data         |
 +-------------------------------- - - - - - - - - - - - - - - - +
 :                     Payload Data continued ...                :
 + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - +
 |                     Payload Data continued ...                |
 +---------------------------------------------------------------+
```

### 关键字段解析

- **FIN**: 表示是否为最后一个分片。1 表示是最后一个分片，0 表示还有后续分片。
- **RSV1/RSV2/RSV3**: 预留位，通常为 0。若协议扩展需要，可协商为非 0。
- **Opcode**: 表示帧类型：
  - `0x0`: 继续帧
  - `0x1`: 文本帧
  - `0x2`: 二进制帧
  - `0x8`: 关闭帧
  - `0x9`: Ping 帧
  - `0xA`: Pong 帧
- **Mask**: 表示是否对 Payload 数据进行掩码处理。客户端发送消息时必须设置为 1，服务端响应时必须为 0。
- **Payload Length**: 表示数据长度：
  - `0-125`: 表示实际长度。
  - `126`: 后续 2 字节表示长度。
  - `127`: 后续 8 字节表示长度（最高有效位必须为 0）。
- **Masking-key**: 32位掩码值，仅当`MASK`标志位为1时才包含该字段。
- **Payload Data**: 数据部分，长度由`Payload Length`字段指定。

一个完整的WebSocket帧由 **Header** 和 **Payload** 组成，通过长度字段来明确帧的边界，从而实现有效的分割。

WebSocket帧主要由以下五个部分构成：
1. **标志位**: 包含操作码、FIN位等，通常可以忽略不关注。
2. **帧类型**: 指定消息帧类型。
3. **掩码数据（Masking-key）**: 仅在需要解析数据时使用，用于解码负载数据。
4. **数据长度（Payload Length）**: 指定数据部分的长度。
5. **数据（Payload Data）**: 实际传输的内容。

> [!TIP]
> WebSocket帧的固定结构及明确的长度字段使得数据传输具有较强的边界感。  
当帧的结构中读取到数据长度时，接收方即可计算数据的结束位置，因此能够避免因TCP粘包导致的数据边界混淆问题。
> 由于掩码存在，服务端不能将WS帧直接转发给客户端，响应解析Payload再转发Payload。

## Golang 中的 WebSocket 实现

在 Go 中，WebSocket 协议的实现依赖于 `http.Hijacker` 接口。通过该接口，可以从 HTTP 请求中劫持底层的 `net.Conn` TCP 连接，并基于此封装 WebSocket 协议。

### WebSocket 协议流程
WebSocket 的协议转换流程可以概括为：  
**HTTP → TCP(net.Conn) → WebSocket**

基于 HTTP 协议的 `Upgrade` 机制，客户端发送协议升级请求，服务端通过 HTTP 的协议响应切换到 TCP 连接，`net/http` 标准库实现了这一部分的功能。

在成功建立的 TCP 连接上，客户端和服务端遵循 WebSocket 的二进制帧协议进行数据传输，数据包括文本帧、二进制帧等。

开发者还可以基于 WebSocket 的框架实现自定义客户端和服务端协议逻辑。
例如，通过使用 WebSocket 的基础帧机制，在此基础上传输独特的业务协议数据。

通过 HTTP 协议的 `Upgrade` 机制建立的 TCP 连接，可以不仅用于 WebSocket，还可以在此基础上开发并传输自定义协议，灵活适应特定场景的需求。

在 Golang 中，可通过以下库实现 WebSocket 协议：
1. `golang.org/x/net/websocket`（已不推荐使用）
2. `github.com/gorilla/websocket`（常用，提供高层封装）
3. `github.com/gobwas/ws`（底层工具，操作 `net.Conn`）

### 使用 `Upgrade` 

WebSocket 协议依赖 HTTP 的 `Hijacker` 接口，劫持 TCP 连接，完成协议切换。以下是接口定义：

```go
type Hijacker interface {
	Hijack() (net.Conn, *bufio.ReadWriter, error)
}
```

以下代码展示了如何使用 `http.Hijacker` 接口使用 `Upgrade` 机制：

```go
package main

import (
	"log"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Server does not support hijacking", http.StatusInternalServerError)
		return
	}
	conn, bufrw, err := hj.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer conn.Close()
	bufrw.WriteString("Connection upgraded to WebSocket.\n")
	bufrw.Flush()
}
func main() {
	http.HandleFunc("/ws", handler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

以下是一个简单的 WebSocket Echo：

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"golang.org/x/net/websocket"
)

func echoHandler(ws *websocket.Conn) {
	var message string
	for {
		if err := websocket.Message.Receive(ws, &message); err != nil {
			log.Println("Receive Error:", err)
			break
		}
		fmt.Println("Received:", message)
		if err := websocket.Message.Send(ws, "Echo: "+message); err != nil {
			log.Println("Send Error:", err)
			break
		}
	}
}

func main() {
	http.Handle("/echo", websocket.Handler(echoHandler))
	log.Fatal(http.ListenAndServe(":1234", nil))
}
```
