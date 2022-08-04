# RouterCoreStd 实现

RouterCoreStd是使用Radix算法独立实现的高性能路由器，

## Radix基础

RouterCoreStd是基于基数树(Radix)实现，压缩前缀树，是一种更节省空间的Trie（前缀树）。对于基数树的每个节点，如果该节点是唯一的子树的话，就和父节点合并。

如果依次向树添加test、team、api，那么过程应该如下，test和team具有公共前缀te，te是st和am公共前缀。

添加test，只有唯一子节点。

```
test
```

添加team，team和test具有相同前缀te，那么提取te为公共前缀，然后子节点有两个，分叉成st和am。

```
te
--st
--am
```

添加api，api和te没有相同前缀（首字母不同），给根节点添加一个新的子节点api。

```
te
--st
--am
api
```

如果需要查找应该字符串，匹配字符串的和节点字符串是否为查找的字符串前缀，是才表示匹配，然后截取剩余字符串，进行下一步匹配。

如果查找append，根节点只有te、app、interface三个子节点，匹配命中app，剩余未匹配的是le。

然后使用a的子节点le、end，两个子节点匹配恰好le。

```
te
--st
----22
--am
app
---le
---end
interface

```


[Radix实现](https://github.com/eudore/eudore/blob/master/_example/routerRadix.go)

插入和查找的radix实现：

```golang
package main

import (
	"fmt"
	"strings"
)

type radixNode struct {
	path     string
	children []*radixNode
	val      interface{}
}

func main() {
	tree := newRadixTree()
	tree.Insert("test", 1)
	tree.Insert("test22", 1)
	tree.Insert("team", 3)
	tree.Insert("apple", 4)
	tree.Insert("append", 12)
	tree.Insert("app", 5)
	tree.Insert("append", 6)
	tree.Insert("interface", 7)
	fmt.Println(tree.Lookup("app"))
	fmt.Println(tree.Lookup("append"))
	tree.Delete("app")
	fmt.Println(tree.Lookup("app"))
	fmt.Println(tree.Lookup("append"))
}

func newRadixTree() *radixNode {
	return &radixNode{}
}

func (node *radixNode) Insert(path string, val interface{}) {
	if path == "" {
		node.val = val
		return
	}
	for i := range node.children {
		// 检查当前遍历的Node和插入路径是否有公共路径,subStr是两者的公共路径，find表示是否有
		subStr, find := getSubsetPrefix(path, node.children[i].path)
		if find {
			// 如果child路径大于公共最大路径，则进行node分裂
			if subStr != node.children[i].path {
				node.children[i].path = strings.TrimPrefix(node.children[i].path, subStr)
				node.children[i] = &radixNode{
					path:     subStr,
					children: []*radixNode{node.children[i]},
				}
			}
			node.children[i].Insert(strings.TrimPrefix(path, subStr), val)
			return
		}
	}
	// 没有相同前缀路径存在，直接添加为child
	node.children = append(node.children, &radixNode{path: path, val: val})
}

func (node *radixNode) Delete(path string) bool {
	if len(path) == 0 {
		node.val = nil
		return true
	}
	for i, child := range node.children {
		if contrainPrefix(path, child.path) && child.Delete(strings.TrimPrefix(path, child.path)) {
			if len(child.children) == 0 {
				for ; i < len(node.children)-1; i++ {
					node.children[i] = node.children[i+1]
				}
				node.children = node.children[:len(node.children)-1]
			}
			return true
		}
	}
	return false
}

// Lookup 递归获得searchNode路径为searchKey的Node数据。
func (node *radixNode) Lookup(path string) interface{} {
	if len(path) == 0 {
		return node.val
	}
	for _, child := range node.children {
		// 寻找相同前缀node,截取为匹配的路径,然后当前Node递归判断
		if contrainPrefix(path, child.path) {
			return child.Lookup(strings.TrimPrefix(path, child.path))
		}
	}
	return nil
}

// 判断字符串str1的前缀是否是str2
func contrainPrefix(str1, str2 string) bool {
	if sub, find := getSubsetPrefix(str1, str2); find {
		return sub == str2
	}
	return false
}

// 获取两个字符串的最大公共前缀，返回最大公共前缀和是否拥有最大公共前缀
func getSubsetPrefix(str1, str2 string) (string, bool) {
	findSubset := false
	for i := 0; i < len(str1) && i < len(str2); i++ {
		if str1[i] != str2[i] {
			retStr := str1[:i]
			return retStr, findSubset
		}
		findSubset = true
	}

	if len(str1) > len(str2) {
		return str2, findSubset
	} else if len(str1) == len(str2) {
		//fix "" not a subset of ""
		return str1, str1 == str2
	}

	return str1, findSubset
}
```


## routerCoreStd

定义RouterCore对象实现路由匹配算法，上层包装方法由Router实现，RouterCore接口存在注册和匹配这两个方法。

routerCoreStd基于radix tree算法实现，使用节点按类型分类处理，**实现匹配优先顺序、易扩展、低代码复杂度的特点**。

[RouterCore简化实现](https://github.com/eudore/eudore/blob/master/_example/routerCore.go)，该实现移除了校验匹配和路由注销实现。

```golang
type RouterCore interface {
	HandleFunc(string, string, HandlerFuncs)
	Match(string, string, *Params) HandlerFuncs
}
type stdNode struct {
	isany uint16 // 表示默认6个方法位上方法是否位any方法
	kind  uint16 // node类型
	pnum  uint32 // 变量类型子node数量，等于len(Pchildren)
	path  string // 当前node路径
	name  string // 存储变量或通配符类型时的变量名称
	route string // 存储405时允许的方法和路径

	// 标准方法和其他方法的参数和处理函数
	params    [7]Params
	handlers  [7]HandlerFuncs
	others    map[string]stdOtherHandler
	// 三类子node
	Wchildren *stdNode
	Cchildren []*stdNode
	Pchildren []*stdNode
}
```

RouterCore堆栈：

```
HandleFunc // 选择路由注册方法
	insertRoute // 创建路由node设置路由信息
		getSplitPath // 按照字符串属性 切割路由字符串
		for: // 依次将多个字符串node添加到树
			newStdNode // 基于字符串前缀创建三种不同类型node
			insertNode // 寻找新增路径的node，不存在则添加
		setHandler // 设置node的处理方法，非Any方法覆盖Any方法
		setRoute  // 设置route保存405时允许的方法和路径，非405时匹配路径在params内
Match // 选择对应的匹配node，处理404 405 匹配命中
	lookNode // 依次匹配常量 变量 通配符
```

### 路由注册

`HandleFunc`方法仅判断注册方法，如果为404个405由root存储信息，如果是标准方法和RouterAllMethod允许的额外方法就调用`insertRoute`注册路由。

在`insertRoute`时，先从树根(root)依次插入新增的node，然后新增后node作为下一次新增的基点，依次插入依次向树访问，最后一个结点就是树底了，然后给树底的新结点设置处理函数和参数。

路由注册存在四步：
- 切割 将路由根据':' '\*'切割成不同类型的字符串(getSplitPath)。
- 创建 根据切割后字符串前缀判断字符类型，创建对应类型node(newStdNode)。
- 插入 将当前node插入到树对应位置上，如果存在相同node使用已存在node(insertNode)。
- 设置 将上一步返回的node给设置对应的请求方法和信息(setHandler setRoute)

```golang
// HandleFunc 给路由器注册一个新的方法请求路径
//
// 路由器会从中间件树中匹配当前路径可使用的处理者，并添加到处理者前方。
func (r *routerCoreStd) HandleFunc(method string, path string, handler HandlerFuncs) {
	switch method {
	case "NotFound", "404":
		r.params404 = NewParamsRoute(path)[2:]
		r.handler404 = handler
	case "MethodNotAllowed", "405":
		r.params405 = NewParamsRoute(path)[2:]
		r.handler405 = handler
	case MethodAny, MethodGet, MethodPost, MethodPut, MethodDelete, MethodHead, MethodPatch:
		r.insertRoute(method, path, handler)
	default:
		for _, m := range RouterAllMethod {
			if method == m {
				r.insertRoute(method, path, handler)
				return
			}
		}
	}
}

func (r *routerCoreStd) insertRoute(method, path string, val HandlerFuncs) {
	var currentNode = r.root
	params := NewParamsRoute(path)
	for _, path := range getSplitPath(params.Get(ParamRoute)) {
		currentNode = currentNode.insertNode(path, r.newStdNode(path))
	}
	currentNode.setHandler(method, params, val)
	currentNode.setRoute()
}
```

#### 切割

基于node类型拆分路径字符串，使不同类型路径字符串拆，后于创建对应类型node然后插入，具体实现省略。

例如`/api/:get/*`中`:get`和`*`明显是变量和通配符节点。所以两种前后需要切分开来，结果为`[/api/ :get / *]`,`/api/`增加变量子节点`:get`，依次添加完成树。

字符串路径切割例子：

```golang
/*
/				[/]
/api/note/		[/api/note/]
//api/*			[/api/ *]
//api/*name		[/api/ *name]
/api/get/		[/api/get/]
/api/get		[/api/get]
/api/:get		[/api/ :get]
/api/:get/*		[/api/ :get / *]
/api/:name/info/*		[/api/ :name /info/ *]
/api/:name|^\\d+$/info	[/api/ :name|^\d+$ /info]
/api/*|{^0/api\\S+$}	[/api/ *|{^0/api\S+$}]
/api/*|^\\$\\d+$		[/api/ *|^\$\d+$]
*/
func getSplitPath(key string) []string {
	...
}
```

#### 创建 

判断每个字符串的前缀即可知道node类型，然后设置基础信息。

```golang
// 创建一个Radix树Node，会根据当前路由设置不同的节点类型和名称。
//
// '*'前缀为通配符节点，':'前缀为参数节点，其他未常量节点,如果通配符和参数结点后带有符号'|'则为校验结点。
func (r *routerCoreStd) newStdNode(path string) *stdNode {
	newNode := &stdNode{path: path}
	switch path[0] {
	case '*':
		newNode.kind = stdNodeKindWildcard
		if len(path) == 1 {
			newNode.name = "*"
		} else {
			newNode.name = path[1:]
		}
	case ':':
		newNode.kind = stdNodeKindParam
		newNode.name = path[1:]
	// 常量Node
	default:
		newNode.kind = stdNodeKindConst
	}
	return newNode
}
```
#### 插入

给一个node插入新node，存在node直接返回，否则新增node到Children。

```golang
func (r *stdNode) insertNode(path string, nextNode *stdNode) *stdNode {
	if len(path) == 0 {
		return r
	}
	nextNode.path = path
	switch nextNode.kind {
	case stdNodeKindConst:
		// 遍历添加常量node
		for i := range r.Cchildren {
			subStr, find := getSubsetPrefix(path, r.Cchildren[i].path)
			if find {
				// 如果常量node路径比公有前缀长，需要拆分node路径
				// 公有路径作为一个父node和拥有剩余路径的子node，使父node路径一定为新增node的前缀
				if subStr != r.Cchildren[i].path {
					r.Cchildren[i].path = strings.TrimPrefix(r.Cchildren[i].path, subStr)
					r.Cchildren[i] = &stdNode{
						kind:      stdNodeKindConst,
						path:      subStr,
						Cchildren: []*stdNode{r.Cchildren[i]},
					}
				}
				return r.Cchildren[i].insertNode(strings.TrimPrefix(path, subStr), nextNode)
			}
		}
		r.Cchildren = append(r.Cchildren, nextNode)
		// 常量node按照首字母排序。
		for i := len(r.Cchildren) - 1; i > 0; i-- {
			if r.Cchildren[i].path[0] < r.Cchildren[i-1].path[0] {
				r.Cchildren[i], r.Cchildren[i-1] = r.Cchildren[i-1], r.Cchildren[i]
			}
		}
	case stdNodeKindParam:
		for _, i := range r.Pchildren {
			if i.path == path {
				return i
			}
		}
		r.pnum++
		r.Pchildren = append(r.Pchildren, nextNode)
	case stdNodeKindWildcard:
		if r.Wchildren == nil {
			r.Wchildren = nextNode
		} else {
			r.Wchildren.path = nextNode.path
			r.Wchildren.name = nextNode.name
		}
		return r.Wchildren
	}
	return nextNode
}
```

#### 设置

setHandler方法处理Any方法优先级，实现非Any方法覆盖Any方法处理。

setRoute方法设置当前node的允许的请求方法和路径，用于响应405请求，请求方法需要根据允许的方法计算值。

使用属性isany存储每个方法是否为any方法请求，可以判断实现any方法的优先级。

### 路由匹配

Match是匹配方法，先使用lookNode方法获得请求路径对应的node，如果返回node为空即未匹配，返回404参数和处理函数。

然后从默认路由方法和其他路由方法中找到方法对应的参数和处理函数。

最后在node中不存在方法对处理函数，返回默认405参数和处理函数。

```golang
// 匹配一个请求，如果方法不允许直接返回node405，未匹配返回node404。
func (r *routerCoreStd) Match(method, path string, params *Params) HandlerFuncs {
	node := r.root.lookNode(path, params)
	if node == nil {
		// 处理404
		*params = params.Set(ParamRoute, "404").Add(r.params404...)
		return r.handler404
	}
	// default method
	for i, m := range defaultRouterAnyMethod {
		if m == method {
			if node.handlers[i] != nil {
				*params = params.Set(ParamRoute, node.params[i][1]).Add(node.params[i][2:]...)
				return node.handlers[i]
			}
			break
		}
	}
	// other method
	handlers, ok := node.others[method]
	if ok {
		*params = params.Set(ParamRoute, handlers.params[1]).Add(handlers.params[2:]...)
		return handlers.handler
	}
	// 处理405
	pos := strings.IndexByte(node.route, ';')
	*params = params.Set(ParamRoute, node.route[pos+1:]).Add(ParamAllow, node.route[:pos]).Add(r.params405...)
	return r.handler405
}
```

lookNode方法递归查找主要分为四步。

第一步检测当前节点是否匹配，匹配则添加参数然后返回。

第二步检测当前节点的常量子节点是否和匹配路径前缀，有前缀表示有可能匹配到了，然后截取路径递归匹配，然后不为空就表示匹配命中，返回对象

第三步检测当前节点的变量子节点是否匹配，直接截取两个'/'间路径为当前的变量匹配内容，然后检测进一步匹配。

第四步检测当前节点是否拥有通配符结点，如果有直接执行通配符匹配。

最后如果前面四步没有匹配名字，返回nil。

因为三类子节点类型分开存储，因此保证了路由匹配优先级，常量>变量>通配符。

```golang
func (r *stdNode) lookNode(searchKey string, params *Params) *stdNode {
	// constant match, return data
	// 常量匹配，返回数据
	if len(searchKey) == 0 && r.route != "" {
		return r
	}

	if len(searchKey) > 0 {
		// Traverse constant Node match
		// 遍历常量Node匹配，数据量少使用二分查找无效
		for _, child := range r.Cchildren {
			if child.path[0] >= searchKey[0] {
				if len(searchKey) >= len(child.path) && searchKey[:len(child.path)] == child.path {
					nextSearchKey := searchKey[len(child.path):]
					if n := child.lookNode(nextSearchKey, params); n != nil {
						return n
					}
				}
				break
			}
		}

		// parameter matching, Check if there is a parameter match
		// 参数匹配 检测是否存在参数匹配
		if r.pnum != 0 {
			pos := strings.IndexByte(searchKey, '/')
			if pos == -1 {
				pos = len(searchKey)
			}
			currentKey, nextSearchKey := searchKey[:pos], searchKey[pos:]

			// 参数匹配
			// 变量Node依次匹配是否满足
			for _, child := range r.Pchildren {
				if n := child.lookNode(nextSearchKey, params); n != nil {
					*params = params.Add(child.name, currentKey)
					return n
				}
			}
		}
	}

	// If the current Node has a wildcard processing method that directly matches, the result is returned.
	// 若当前Node有通配符处理方法直接匹配，返回结果。
	if r.Wchildren != nil {
		*params = params.Add(r.Wchildren.name, searchKey)
		return r.Wchildren
	}

	// can't match, return nil
	// 无法匹配，返回空
	return nil
}
```
