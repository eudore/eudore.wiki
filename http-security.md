# ddoc

通过大量无效请求占满服务端资源，使服务端无法正常对外服务。

唯一的防范方法就是购买对应的ddos高防ip服务，由第三方做流量清洗，同时做好自身真实ip隐藏，防止攻击绕过高防直接攻击真实ip。

# sql注入

通过构建特殊的请求参数，服务端如果使用了sql拼接就可能运行特殊的sql。

例如拼接sql字符串：`"select * from user where name='"+name+"'"`

正常值`name=eudore` 查询执行`"select * from user where name='eudore'"`

特殊值`name=eudore';drop table user;` 查询执行`"select * from user where name='eudore';drop table user;'"`

运行就触发删除表，这只是最简单的例子，还要有一些特殊的编码方法。

只要不拼接sql就不会出现sql注入漏洞，如果需要拼接一定需要值校验，不要相信客户端上传的任意数据；sql查询的值尽量使用sql占位符，sql驱动会将sql表达式和sql参数发送给服务端，由服务端解析占位符，所以mysql和postgres的占位符不同但是在不同编程语言中mysql的占位符都是一样。

# XSS

跨站脚本攻击

用户将恶意代码植入到页面中。

例如在用户评论使用富文本格式，上传的富文本html带script标签，直接加载富本文就会解析对应的脚本。

## 转义防范

将需要由客户端提交富文本由服务端在接收的进行验证。

在客户端加载富文本时，使用xss库进行过滤。

## CSP防范

使用CSP减少XSS攻击。

CSP设置禁止内联js和设置js加载来源，js等静态全部写入单独文件。

页面仅保留html，静态资源使用[SRI](https://developer.mozilla.org/zh-CN/docs/Web/Security/%E5%AD%90%E8%B5%84%E6%BA%90%E5%AE%8C%E6%95%B4%E6%80%A7)保证内容正确。

webserver添加header或者html页面添加meta实现。

`<meta http-equiv="Content-Security-Policy" content="script-src 'self'">`

# CSRF

[[http-csrf]]

# Subresource Integrity (SRI)

SRI翻译为子资源完整性，用来检查阅览器链接中的资源完整性，防止资源被篡改。

例如下列引入js文件：

```html
<script src="https://example.com/example-framework.js" integrity="sha384-oqVuAfXRKap7fdgcCY5uykM6+R9GqQ8K/uxy9rx7HNQlGYl1kPzQho1wx4JwY8wC" crossorigin="anonymous"></script>
```

`integrity="sha384-oqVuAfXRKap7fdgcCY5uykM6+R9GqQ8K/uxy9rx7HNQlGYl1kPzQho1wx4JwY8wC"` 声明了该资源的哈希摘要值，算法是sha384，后面是哈希值。

integrity值的格式是`算法-哈希值`，算法存在sha256、sha384、sha512三种，哈希值就是对应算法计算的值。

如果启用SRI后获得跨域资源，非同源域名就需要添加`crossorigin="anonymous"`属性运行从其他域名加载资源。

## 强制SRI

SRI一般都未启用，默认也不是必要，但是可以使用CSP强制启用SRI。

例如添加CSP Header，使script和style强制依赖SRI值，如果资源没有SRI值阅览器就会报错，但是**部分阅览器不一定支持**。

`Content-Security-Policy: require-sri-for script style;`

# Content Security Policy

CSP内容安全策略，用于限制html页面加载资源。

[CSP规则在线生成](https://www.cspisawesome.com)

# 时间攻击

通过比较密码判断时间推测值，如果直接比较字符串相同，最后一位错误和第一位错误执行时间不同，从而比对出头一位字符是否正确。

# 慢速攻击

通常ddoc是使用大量流量请求占满服务端处理能力，而慢速攻击使用极慢的请求速度发送一个请求，使服务端一个简单请求需要超长时间才能处理。

- 慢网速 每秒一kb的速度请求
- 慢header 请求行在没有换行前是没有完成读取请求，会等待header发送完毕；可以设置ReadHeaderTimeout防范。
- 超大body 请求发送一个很大的body占用连接，设置Maxbody防范

# gzip炸弹

服务端将一个1G文件使用最大压缩率压缩成一个炸弹，然后将这个gzip内容返回给客户端，客户端解码时dody将风扇加速(●'◡'●)。
