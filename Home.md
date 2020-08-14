# golang http of eudore

Welcome to the eudore wiki!

本文档记录go web从http协议到框架相关内容。

- 1.0 http
	- 1.1 [http protocol](1.1-http-protocol)
	- 1.2 [http with https](1.2-http-https)
	- 1.3 http with http2
	- 1.4 [http websocket](1.4-http-websocket)
	- 1.5 [http cookie](1.5-http-cookie)
	- 1.6 [http cors](1.6-http-cors)
	- 1.7 [http csrf](1.7-http-csrf)
	- 1.8 [http post data](1.8-http-post-data)
	- 1.9 [http server detail](1.9-http-server-detail)
	- 1.10 [http security](1.10-http-security)
	- 1.11 [http headers](1.11-http-headers)

- 2.0 nethttp library
	- 2.1 [nethttp request](2.1-nethttp-request)
	- 2.2 [nethttp server](2.2-nethttp-server)
	- 2.3 nethttp client
	- 2.4 [nethttp server source](2.5-nethttp-server-source)
	- 2.5 [nethttp awesome](2.5-nethttp-awesome)

- 3.0 frame of nethttp
	- [3.1 frame app](3.1-frame-app)
	- [3.2 frame server](3.2-frame-server)
	- [3.3 frame router](3.3-frame-router)
	- [3.4 frame logger](3.4-frame-logger)
	- [3.5 frame config](3.5-frame-config)
	- [3.6 frame context](3.6-frame-context)
	- [3.7 frame controller](3.7-frame-controller)
	- [3.8 frame binder](3.8-frame-binder)
	- [3.9 frame renderer](3.9-frame-renderer)
	- [frame of golang http](3-frame-of-golang-http)
	- [frame mirco web](3-frame-mirco-web)
	- [frame golf](3-frame-golf)

- 4.0 [eudore frame](4.0-eudore-frame)
	- 4.1 [eudore application](4.1-eudore-application)
	- 4.2 [eudore config](4.2-eudore-config)
	- 4.3 [eudore logger](4.3-eudore-logger)
	- 4.4 [eudore server](4.4-eudore-server)
	- 4.5 [eudore router](4.5-eudore-router)
	- 4.5.1 [eudore router radix](4.5.1-eudore-router-radix)
	- 4.6 [eudore context](4.6-eudore-context)
	- 4.7 [eudore handler](4.7-eudore-handler)
	- 4.8 [eudore controller](4.8-eudore-controller)

- 6 golang
	- [golang basic](6-golang-basic)
	- [golang godoc](6-golang-godoc)
	- [golang signal](6-golang-signal)
	- [golang reflect](6-golang-reflect.md)
	- [golang type convert](6-golang-type-convert.md)
	- golang server
	- golang http server

# 未整合

[http协议简单实现](../../tree/master/component/server/simple/),简单实现的一个http服务端和客户端

api熔断器及后台

分析静态文件自动push 

类似Rpc编写处理请求

[后台启动程序](../../tree/master/component/command)

[代码更新自动编译重启](../../tree/master/component/notify)

eudore的多方法混合鉴权实现

html自动push且渲染sri值
