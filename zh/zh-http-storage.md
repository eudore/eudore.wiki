# 数据存储方式比较

Web 用户数据存储主要有三种方式：**Cookies**、**Session** 和 **JWT**。

| 方案				| Cookies					| Session					| JWT						|
|-------------------|---------------------------|---------------------------|---------------------------|
| **传输体积**		| 大，需要传输所有 Cookie		| 小，仅需传输 `sid`			| 中等，包含数据消息体		|
| **中心化**			| 无，客户端存储				| 有，服务端存储				| 无，请求中包含数据			|
| **数据伪造**		| 可能，客户端可篡改			| 不可能，需服务端验证		 |几乎不可能，需破解签名		|
| **敏感信息**		| 易泄露，暴露全部数据		| 不会泄露，仅存储在服务端		| 易泄露，JWT 数据明文可见	|
| **通用性**			| 高，所有浏览器支持			| 依赖 Cookie 或 URL 重写	| 与 Session 类似			|
| **服务端主动删除**	| 不行，需客户端下一次请求删除	| 可以，直接删除服务端存储数据	| 不行，需等待 Token 过期		|
| **安全性**			| 不安全，易受 CSRF 攻击		| 相对安全					| 相对安全，但需要 HTTPS 保护	|

## Cookies

### 概述
Cookie 是 Web 服务器通过 `Set-Cookie` 响应头发送给客户端的一段数据。客户端会在后续的请求中通过 `Cookie` 头将数据返回给服务器。  
服务器无法直接修改客户端的 Cookie，只能通过发送新的 `Set-Cookie` 覆盖旧的值。

特点：
- **自动发送**：访问对应站点时会自动发送 Cookie 数据。
- **大小限制**：浏览器对 Cookie 的数量和大小有限制，通常单个 Cookie 不超过 4KB（Header 大小限制）。

Cookies 机制涉及以下两个 HTTP 头部：  

1. **客户端发送的 `Cookie`**  
   - 客户端在请求中包含此头部，用于传递之前存储的 `Cookie` 数据。  

2. **服务端响应的 `Set-Cookie`**  
   - 服务端通过此头部向客户端设置新的 `Cookie` 值。  
   - 客户端会自动存储 `Set-Cookie` 的内容，并在后续符合条件的请求中，将对应的 `Cookie` 值添加到请求头中发送给服务端。  

### Cookie 的本质
Cookie 本质上是 HTTP 请求Header中的 `Cookie` 键值对。例如，访问 [Golang 官网](https://golang.org) 时，在浏览器的网络请求中可以看到类似以下的 Cookie 数据：

```bash
Cookie: __utmc=110886291; __utmz=110886291.1575179973.1.1.utmcsr=(direct)|utmccn=(direct)|utmcmd=(none); _ga=GA1.2.284134183.1575179973; _gid=GA1.2.1463361514.1575348908
```

以上 Cookie 包含多个键值对，我们可以分割成以下几对键值：
- `__utmc=110886291`  
- `__utmz=110886291.1575179973.1.1.utmcsr=(direct)|utmccn=(direct)|utmcmd=(none)`  
- `_ga=GA1.2.284134183.1575179973`  
- `_gid=GA1.2.1463361514.1575348908`  

Cookie 特性：
- **分隔符**  
   每个键值对之间用 `;` 分隔，服务端可根据此分隔符解析多个 Cookie。
   
- **键值对格式**  
   每个键值对格式为 `key=value`，例如 `_ga=GA1.2.284134183.1575179973`。

- **编码要求**  
   Cookie 中的值可能包含特殊字符，这些字符通常会进行 URL 编码，服务端在解析时需要进行解码。

### Set-Cookie 属性  

`Cookie` 的基础属性只有 `Name` 和 `Value`，它们以键值对格式存储，多个 `Cookie` 使用 `;` 分隔。以下列出服务端通过 `Set-Cookie` 设置的其他属性：  

- **Name**  
  必需属性，表示 `Cookie` 的名称，用于标识该 `Cookie`。  

- **Value**  
  必需属性，表示 `Cookie` 的值，与 `Name` 一起构成键值对。  

- **Domain**  
  指定 `Cookie` 生效的域名。  
  - 默认值：请求的当前域名。  
  - 通过设置子域名或主域名控制 `Cookie` 的作用范围。  

- **Path**  
  指定 `Cookie` 生效的路径。  
  - 默认值：请求的当前路径及其子路径。  
  - 例如，设置为 `/app` 后，`Cookie` 仅在 `/app` 及其子路径有效。  

- **Expires**  
  指定 `Cookie` 的过期时间。  
  - 格式为 HTTP 日期（如 `Tue, 13 Dec 2024 12:00:00 GMT`）。  
  - 若设置的时间为过去时间，则会删除该 `Cookie`。  

- **Secure**  
  指定 `Cookie` 是否仅通过 HTTPS 传输。  
  - 设置此属性可提高传输安全性，防止通过非加密的 HTTP 协议泄露 `Cookie` 信息。  

- **HttpOnly**  
  表示该 `Cookie` 是否仅用于 HTTP 请求。  
  - 设置后，客户端脚本（如 JavaScript）无法访问此 `Cookie`，可防止跨站脚本（XSS）攻击。  

- **SameSite**  
  控制 `Cookie` 的跨站发送策略，可以用来防止跨站请求伪造（CSRF）攻击。  
  - 可选值：  
    - `Strict`：仅在同站请求中发送。  
    - `Lax`：允许部分跨站请求（如表单提交）。  
    - `None`：允许所有跨站请求，但需设置 `Secure` 属性。  


### HTTP 中的 Cookie

1. **客户端请求携带 Cookie**  
   浏览器会自动将符合条件的 Cookie 数据附加到 HTTP 请求Header的 `Cookie` 字段中。
   ```bash
   Cookie: user=abc123; session=xyz789
   ```

2. **服务端设置 Cookie**  
   服务端通过响应Header `Set-Cookie` 设置新的 Cookie，浏览器会根据其属性存储或更新 Cookie。
   ```bash
   Set-Cookie: user=abc123; Expires=Wed, 21 Oct 2023 07:28:00 GMT; Secure; HttpOnly
   ```

详见 [RFC 6265](https://tools.ietf.org/html/rfc6265)。

### 浏览器操作 Cookie

在浏览器中，`document.cookie` 提供了对 Cookie 的访问，前提没有设置HttpOnly属性。

以下是一些常见操作：
```js
"use strict";
function getCookie(name){
	var arr, reg = new RegExp("(^| )" + name + "=([^;]*)(;|$)");
	if(arr = document.cookie.match(reg))
		return unescape(arr[2]);
	else
		return null;
}

function setCookie(name, value, expiredays){
	var exp = new Date();
	exp.setDate(exp.getDate() + expiredays)
	document.cookie = name + "=" + escape(value) + ((expiredays==null) ? "" : ";expires=" + exp.toGMTString())
}

function delCookie(name){
	var exp = new Date();
	exp.setTime(exp.getTime() - 1);
	document.cookie = name + "=;expires=" + exp.toGMTString();
}

console.log(document.cookie);
// 查看当前站点 Cookie
// 输出类似 "user=abc123; session=xyz789"
```

## Session 

### 概述
Session 是一种基于服务端的数据存储方案，用于实现用户会话管理。通过分配给每个用户的唯一标识符（`sessionId`，通常存储在 Cookie 或 URL 参数中），服务端可以识别并关联用户的会话数据。

### Session 的特点

- **服务端存储**  
	会话数据存储在服务端，仅需通过客户端传递 `sessionId`（通常简称 `sid`）来进行会话识别。客户端不会直接存储敏感数据，从而提升了安全性。

- **状态管理**  
	服务端维护用户状态，常用于认证、授权等需要跟踪用户状态的场景。

- **生命周期管理**  
	- 会话数据的存储时间可以由服务端设置，支持过期时间、手动清理等机制。  
	- 在用户主动登出或服务端清除会话时，Session 会失效。

- **安全性**  
	Session 通常结合 HTTPS 和其他安全策略（如防止会话固定攻击、跨站请求伪造攻击）来保证通信和数据安全。

---

### Session 的接口定义示例

以下是一个典型的 Session 接口示例，用于管理用户会话的创建、获取和销毁：

```javascript
package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Session 数据存储
var sessionStore = make(map[string]map[string]interface{})

// 创建会话
func createSession(w http.ResponseWriter, r *http.Request) {
	// 生成唯一 Session ID
	sessionID := uuid.New().String()
	// 存储会话数据
	sessionStore[sessionID] = map[string]interface{}{
		"userId": "12345", // 示例用户 ID
		"createdAt": time.Now(),
	}

	// 将 Session ID 写入 Cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "sid",
		Value:    sessionID,
		HttpOnly: true,
		Path:     "/",
	})
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`{"success": true, "sessionId": "%s"}`, sessionID)))
}

// 获取会话
func getSession(w http.ResponseWriter, r *http.Request) {
	// 从 Cookie 中获取 Session ID
	cookie, err := r.Cookie("sid")
	if err != nil {
		http.Error(w, `{"success": false, "message": "No session found."}`, http.StatusUnauthorized)
		return
	}
	sessionID := cookie.Value

	// 查找会话数据
	sessionData, exists := sessionStore[sessionID]
	if !exists {
		http.Error(w, `{"success": false, "message": "Session not found or expired."}`, http.StatusUnauthorized)
		return
	}

	// 返回会话数据
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`{"success": true, "sessionData": %+v}`, sessionData)))
}

// 销毁会话
func destroySession(w http.ResponseWriter, r *http.Request) {
	// 从 Cookie 中获取 Session ID
	cookie, err := r.Cookie("sid")
	if err != nil {
		http.Error(w, `{"success": false, "message": "No session found."}`, http.StatusUnauthorized)
		return
	}
	sessionID := cookie.Value

	// 删除会话数据
	delete(sessionStore, sessionID)

	// 清除 Cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "sid",
		Value:    "",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Path:     "/",
	})
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"success": true, "message": "Session destroyed."}`))
}

func main() {
	http.HandleFunc("/session", getSession)
	http.HandleFunc("/session/create", createSession)
	http.HandleFunc("/session/destroy", destroySession)

	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

```

上述代码示例使用 Go 简单实现了 Session 功能，但尚未处理并发安全性问题，建议在实际应用中使用如 `sync.Map` 或分布式存储解决此问题。  

通过 `sid` 作为键从服务端获取会话数据，会话存储可灵活扩展为外部数据库、分布式缓存（如 Redis）、或其他持久化存储方案，以支持更高的性能和可靠性需求。


## JWT

### 概述
JWT（JSON Web Token）是一种无状态的身份验证机制，将用户信息存储为一个安全的 JSON 对象，并在客户端和服务端之间传递。

TODO
rfc7519

特点：
1. **无状态**：不需要服务端存储。
2. **固定格式**：客户端可以解析 JWT 数据，因此不建议存储敏感信息。
3. **防篡改**：通过签名校验，保证数据完整性，难以被篡改。


其格式由 **Header**、**Payload** 和 **Signature** 三部分组成，三部分通过 `.` 连接。
1. **Header**：定义加密算法（如 `HMAC SHA256`）。
2. **Payload**：存储用户数据，经过 Base64 编码。
3. **Signature**：使用私钥或密钥签名，验证数据的完整性。

示例：
```jwt
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxMDAsInVzZXJfbmFtZSI6ImV1ZG9yZSIsImV4cGlyYXRpb24iOjE1NzM0MjY4MDB9.N5HH31PxvttvQRIMSM7Qo8Zcw9_Nq8axeBPaGIyZV8U
```

我们可以尝试对该 JWT 的前两部分使用 Base64 解码，解析结果如下：

1. **Header**（头部）  
   ```json
	{
		"alg": "HS256",
		"typ": "JWT"
	}
   ```
   说明：  
   - `alg` 表示签名算法，此处为 HMAC-SHA256。
   - `typ` 表示令牌类型，此处为 JWT。

2. **Payload**（载荷）  
   ```json
	{
		"user_id":    100,
		"user_name":  "eudore",
		"expiration": 1573426800,
	}
   ```
   说明：  
   - `user_id` 是该令牌中存储的用户标识。
   - `expiration` 是令牌过期时间的Unix时间戳。

3. **Signature**（签名）
   最后的签名值 `N5HH31PxvttvQRIMSM7Qo8Zcw9_Nq8axeBPaGIyZV8U` 是基于前两部分经过 SHA256 算法计算后的值。

   以下 Go 代码展示了如何生成一个 JWT 签名，正是用来生成上述 JWT 的示例：
   ```go
	type SignatureUser struct {
		UserID   int    `alias:"user_id" json:"user_id" yaml:"user_id" protobuf:"name=user_id"`
		UserName string `alias:"user_name" json:"user_name" yaml:"user_name" protobuf:"name=user_name"`
		Expiration int64 `json:"expiration" alias:"expiration"`
	}

	func main() {
		data:= SignatureUser{
			UserID:     100,
			UserName:   "eudore",
			Expiration: time.Now().AddDate(10, 0, 0).Unix(),
		}
		fmt.Println(Signed([]byte("secret"), data))
	}

	func Signed(secret []byte, claims interface{}) string {
		payload, _ := json.Marshal(claims)
		unsigned := `eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.` + base64.RawURLEncoding.EncodeToString(payload)
		h := hmac.New(sha256.New, secret)
		h.Write([]byte(unsigned))
		sig := base64.RawURLEncoding.EncodeToString(h.Sum(nil))
		return fmt.Sprintf("%s.%s", unsigned, sig)
	}
   ```

## HTML5 Web Storage

### 概述
`localStorage` 和 `sessionStorage` 是 HTML5 提供的客户端存储方式。它们不需要与服务端通信，直接在浏览器中存储数据。

### 区别
- **`sessionStorage`**：仅在当前会话有效，关闭页面或浏览器后被清除。
- **`localStorage`**：除非手动清除，否则数据永久保存。

### sessionStorage 数据跨标签共享
可通过利用 `localStorage` 的事件机制实现不同标签页之间的 `sessionStorage` 数据同步：

```js
"use strict";
(function () {
	if (!sessionStorage.length) {
		// 这个调用能触发目标事件，从而达到共享数据的目的
		localStorage.setItem('getSessionStorage', Date.now());
	}
	if (window.localStorage) {
		window.addEventListener("storage", function (event) {
			if (event.key === "getSessionStorage") {
				// 将本页面sessionStorage序列化存储到localStorage，并会触发其他页面的同步。
				localStorage.setItem("sessionStorage", JSON.stringify(sessionStorage));
				localStorage.removeItem("sessionStorage");
			} else if (event.key === "sessionStorage" && !sessionStorage.length) {
				// 将新的sessionStorage取出，并设置到本页面
				const data = JSON.parse(event.newValue);
				for (const key in data) {
					sessionStorage.setItem(key, data[key]);
				}
			}
		});
	}
})();
```

---

## 参考链接

1. [Cookie 文档](https://golang.org/pkg/net/http/#Cookie)
2. [Beego Session 源码](https://github.com/astaxie/beego/blob/master/session/session.go)

[1]: https://golang.org/pkg/net/http/#Cookie
[2]: https://github.com/astaxie/beego/blob/master/session/session.go

