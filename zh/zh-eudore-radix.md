# Radix

Radix 树是一种高效的**前缀匹配数据结构**，通过合并路径的公共前缀来优化存储和查找效率，特别适用于多路径的快速匹配。

Radix 树通过压缩前缀来减少节点数量，如果一个节点只有唯一的子节点，则会将它与父节点合并。

> [!TIP]
> **Trie Tree**（前缀树）与 **Radix Tree**（基数树）的核心思想相同，都是基于字符前缀构建的树结构。区别在于节点的存储方式：Trie Node 的每个节点只存储一个字符；Radix Node 的每个节点可以存储多个连续字符（子串）。
> 因此，**Radix Tree** 也被称为“压缩前缀树”，相比 Trie 更节省空间，适合处理大量前缀重复的路径结构。

## Radix 构建


以下是 Radix 树构建的示例：

1. **添加 "test"**  
   初始状态，只有一个节点 `test`：  
   ```
   test
   ```

2. **添加 "team"**  
   `test` 和 `team` 具有公共前缀 `te`，提取 `te` 作为父节点，子节点为 `st` 和 `am`：  
   ```
   te
   ├── st
   └── am
   ```

3. **添加 "api"**  
   `api` 与现有节点没有公共前缀，直接添加到根节点：  
   ```
   te
   ├── st
   └── am
   api
   ```

三次插入操作后，Radix 树结构如下：

从root到每个末端节点都对应一个完整的键路径，其中每个中间节点都可能存储一条数据。


```block
main.radixNode{
	path: string(""),
	children: []*main.radixNode[
		0: main.radixNode{
			path: string("te"),
			children: []*main.radixNode[
				0: main.radixNode{
					path: string("st"),
				},
				1: main.radixNode{
					path: string("am"),
				},
			},
		},
		1: main.radixNode{
			path: string("api"),
		},
	},
}
```

## Radix 查找

在查找字符串时，需匹配字符串与节点字符串的前缀。如果匹配成功，则继续匹配剩余字符串。

例如，查找 `append`：
1. 节点 (root.1) 匹配 `app`，若找到移除匹配部分，剩余未匹配部分为 `end`，然后重复执行。
2. 节点 (root.1.1) 匹配 `end`，最终查找成功。

示例树结构：

```
te
├── st
│   └── 22
├── am
app
├── le
└── end
interface
```

```block
main.radixNode{
	path: string(""),
	children: []*main.radixNode[
		0: main.radixNode{
			path: string("te"),
			children: []*main.radixNode[
				0: main.radixNode{
					path: string("st"),
					children: []*main.radixNode[
						0: main.radixNode{
							path: string("22"),
							val: interface {} string("test22"),
						},
					},
					val: interface {} string("test"),
				},
				1: main.radixNode{
					path: string("am"),
					val: interface {} string("team"),
				},
			},
			val: interface {}(nil),
		},
		1: main.radixNode{
			path: string("app"),
			children: []*main.radixNode[
				0: main.radixNode{
					path: string("le"),
					val: interface {} string("apple"),
				},
				1: main.radixNode{
					path: string("end"),
					val: interface {} string("append"),
				},
			},
			val: interface {}(nil),
		},
		2: main.radixNode{
			path: string("interface"),
			val: interface {} string("interface"),
		},
	},
	val: interface {}(nil),
}
```

## Radix 实现

以下是 Radix 树的 Golang 实现，支持插入、删除和查找操作：

```go
package main

import (
	"fmt"
	"strings"
)

// Radix 树节点定义
type radixNode struct {
	path     string
	children []*radixNode
	val      interface{}
}

func main() {
	tree := newRadixTree()
	tree.Insert("test", nil)
	tree.Insert("test22", nil)
	tree.Insert("team", nil)
	tree.Insert("apple", nil)
	tree.Insert("append", nil)
	tree.Insert("app", nil)
	tree.Insert("append", nil)
	tree.Insert("interface", nil)

	fmt.Println(tree.Lookup("app"))      // 查找 "app"
	fmt.Println(tree.Lookup("append"))   // 查找 "append"
	tree.Delete("app")                   // 删除 "app"
	fmt.Println(tree.Lookup("app"))      // 再次查找 "app"
	fmt.Println(tree.Lookup("append"))   // 再次查找 "append"
}

// 创建新的 Radix 树
func newRadixTree() *radixNode {
	return &radixNode{}
}

// 插入操作
func (node *radixNode) Insert(path string, val interface{}) {
	// 使用path作为默认数据
	if val == nil {
		val = path
	}
	if path == "" {
		node.val = val
		return
	}

	for i := range node.children {
		// 判断与当前Node是否存在公共前缀
		prefix, find := getSubsetPrefix(path, node.children[i].path)
		if find {
			// 存在则分裂成新Node
			if prefix != node.children[i].path {
				node.children[i].path = strings.TrimPrefix(node.children[i].path, prefix)
				node.children[i] = &radixNode{
					path:     prefix,
					children: []*radixNode{node.children[i]},
				}
			}
			node.children[i].Insert(strings.TrimPrefix(path, prefix), val)
			return
		}
	}
	// 与当前Node所有 child 没公共前缀，就添加一个新路径 Node
	node.children = append(node.children, &radixNode{path: path, val: val})
}

// 删除操作
func (node *radixNode) Delete(path string) bool {
	if path == "" {
		node.val = nil
		return true
	}

	for i, child := range node.children {
		// 未实现：如果Node只有一个child，应该合并
		if strings.HasPrefix(path, child.path) && child.Delete(strings.TrimPrefix(path, child.path)) {
			if len(child.children) == 0 {
				copy(node.children[i:], node.children[i+1:])
				node.children = node.children[:len(node.children)-1]
			}
			return true
		}
	}
	return false
}

// 查找操作
func (node *radixNode) Lookup(path string) interface{} {
	if path == "" {
		return node.val
	}
	// 一直匹配并消耗前缀，直到路径全部消耗
	for _, child := range node.children {
		if strings.HasPrefix(path, child.path) {
			return child.Lookup(strings.TrimPrefix(path, child.path))
		}
	}
	return nil
}

// 获取两个字符串的最大公共前缀
func getSubsetPrefix(str1, str2 string) (string, bool) {
	if len(str1) < len(str2) {
		str1, str2 = str2, str1
	}

	for i := range str2 {
		if str1[i] != str2[i] {
			return str1[:i], i > 0
		}
	}
	return str1[:len(str2)], true
}
```

# routerCoreMux

`RouterCoreMux` 是一个基于 Radix Tree（基数树）独立实现的高性能路由器，采用前缀压缩优化策略。它实现了 `RouterCore` 接口，通过 radix 算法完成路由的注册与匹配；上层包装逻辑由 `Router` 接口提供，`RouterCore` 接口仅负责 **注册** 与 **匹配** 两项核心功能。

在标准 Radix 树中，仅支持静态字符串路径匹配，不具备变量路由和通配符的能力。因此 `routerCoreMux` 对插入与匹配过程做了扩展，引入了**变量路由**与**通配符路由**的处理逻辑。

`routerCoreMux` 基于 radix tree 算法实现，采用**节点类型分类处理**策略，具备高性能、功能丰富、实现复杂度低等特点。本实现中部分功能已做简化，参考代码详见：[routerCoreMux 简化实现](https://github.com/eudore/eudore/blob/master/_example/benchRouter_test.go#L650)。

> [!TIP]
> 本例实现与 [eudore.Router] 使用的Handler函数参数不同，但是路由器的注册和匹配实现方法相同。

routerCoreMux定义:

```golang
type RouterCore interface {
	HandleFunc(string, string, HandlerFuncs)
	Match(string, string, *Params) HandlerFuncs
}
type routerCoreMux struct {
	root       *nodeMux
	anyMethods []string
	allMethods []string
	params404  eudore.Params
	params405  eudore.Params
	handler404 Handler
	handler405 Handler
}

type nodeMux struct {
	path  string // 当前node路径
	name  string // 存储变量或通配符类型时的变量名称
	route string // 存储405时允许的方法和路径
	// 三类子node
	Cchild []*nodeMux
	Pchild []*nodeMux
	Wchild *nodeMux
	// 标准方法和Any方法的参数和处理函数
	handlers   []nodeMuxHandler
	anyParams  eudore.Params
	anyHandler Handler
}
```

> [!IMPORTANT]
> `nodeMux` 不存在 `kind` 属性判断是否为常量、变量、通配符节点，当name为空时为常量节点，变量和通配符通过判断 `path` 前缀。

routerCoreMux堆栈：

```
HandleFunc // 选择和过滤路由注册方法
	insertRoute // 创建路由node设置路由信息
		getSplitPath // 按照字符串属性 切割路由字符串
		for: // 依次将多个字符串node添加到树
			insertNode // 寻找新增路径的node，不存在则添加
		setHandler // 设置node的处理方法，非Any方法覆盖Any方法
		setRoute  // 设置route保存405时允许的方法和路径，非405时匹配路径在params内
Match // 选择对应的匹配node，处理404 405 匹配命中
	lookNode // 依次匹配常量 变量 通配符
```

## routerCoreMux 注册

`HandleFunc` 方法用于处理路由注册逻辑，根据路由规则方法的类型：

- 如果为 `"NOTFOUND"` 或 `"404"`，则将路径解析结果保存到 `params404`，并将对应的处理器赋值给 `handler404`；
- 如果为 `"METHODNOTALLOWED"` 或 `"405"`，则将路径解析结果保存到 `params405`，并将处理器赋值给 `handler405`；
- 如果为 `MethodAny`，则直接调用 `insertRoute` 注册通配路由；
- 否则，会在 `mux.allMethods` 中查找是否未允许的请求方法，允许则调用 `insertRoute` 进行注册。

```go
func (mux *routerCoreMux) HandleFunc(method string, path string, handler Handler) {
	switch method {
	case "NOTFOUND", "404":
		mux.params404 = eudore.NewParamsRoute(path)[2:]
		mux.handler404 = handler
	case "METHODNOTALLOWED", "405":
		mux.params405 = eudore.NewParamsRoute(path)[2:]
		mux.handler405 = handler
	case eudore.MethodAny:
		mux.insertRoute(method, path, handler)
	default:
		for _, m := range mux.allMethods {
			if method == m {
				mux.insertRoute(method, path, handler)
				return
			}
		}
	}
}
```

在 `insertRoute` 中，路由注册过程从树的根节点（`root`）开始，逐层向下插入新节点。每次插入的节点都会作为下一层插入的基础，最终路径的最后一个节点即为路由终点节点。在该终点节点上设置处理函数和参数信息。

路由注册过程包含以下四个步骤：

- 切割(getSplitPath)： 将原始路径字符串根据 [切割规则](#路径切割)，以 `':'` 和 `'*'` 特征符进行拆分，得到一组不同类型的路径片段。
- 创建(newStdNode)： 遍历路径片段，根据每段前缀判断其类型（静态、参数、通配），并创建相应类型的节点结构，如果路径前缀是 `':'` 和 `'*'` 则对应类型是变量和通配符，否则就是常量节点。
- 插入(insertNode)： 将新节点插入到 radix 树的对应位置；若树中已存在结构相同的节点，则复用该节点。
- 设置(setHandler)： 对最终的叶子节点设置对应的 `Handler` 及路径参数信息，实现完整注册。

```go
func (mux *routerCoreMux) insertRoute(method, path string, val Handler) {
	node := mux.root
	params := eudore.NewParamsRoute(path)

	// create a node
	for _, route := range getSplitPath(params.Get(eudore.ParamRoute)) {
		next := &nodeMux{path: route}
		switch route[0] {
		case ':', '*':
			if len(route) > 1 {
				route = route[1:]
			}
			next.name = route
		}
		node = node.insertNode(next)
		if route[0] == '*' {
			break
		}
	}
	node.route = params.Get(eudore.ParamRoute)
	node.setHandler(method, params[2:], val)
}
```


`setHandler` 方法用于处理方法与处理器的绑定逻辑，当传入方法为 `MethodAny` 时，保存为 `anyHandler` 和 `anyParams`。
否则，会查找当前节点中是否已存在对应方法的处理器：

- 如果存在相同方法，则直接覆盖其参数与处理器；
- 如果不存在，则追加一个新的方法处理项。

```go
func (node *nodeMux) setHandler(method string, params eudore.Params, handler Handler) {
	if method == eudore.MethodAny {
		node.anyParams = params
		node.anyHandler = handler
		return
	}

	for i, h := range node.handlers {
		if h.method == method {
			node.handlers[i].params = params
			node.handlers[i].funcs = handler
			return
		}
	}

	node.handlers = append(node.handlers, nodeMuxHandler{
		method, params, handler,
	})
}
```

## Node 插入

`insertNode` 方法为当前节点插入一个新节点。如果同类型节点已存在，则直接返回对应节点；否则将新节点加入对应的子节点集合中。

```go
// insertNode 向当前节点添加一个子节点。
func (node *nodeMux) insertNode(next *nodeMux) *nodeMux {
	switch {
	case next.name == "": // 常量路径
		// 常量节点由 insertNodeConst 方法处理
		return node.insertNodeConst(next)
	case next.path[0] == ':': // 参数路径
		// 遍历查找是否存在同名参数节点
		for _, n := range node.Pchild {
			if n.path == next.path {
				return n
			}
		}
		node.Pchild = append(node.Pchild, next)
	case next.path[0] == '*': // 通配符路径
		// 若已存在通配符节点，复用并更新其路径与名称
		if node.Wchild != nil {
			node.Wchild.path = next.path
			node.Wchild.name = next.name
			return node.Wchild
		}
		node.Wchild = next
	}
	return next
}
```

`insertNodeConst` 方法专用于插入常量路径（无 `:` 或 `*` 前缀的路径），与Radix实现完全一样。在插入前，会判断是否存在路径重叠并拆分为共享前缀节点，确保 radix 树结构正确。

```go
// insertNodeConst 处理静态常量路径节点的插入。
func (node *nodeMux) insertNodeConst(next *nodeMux) *nodeMux {
	for i := range node.Cchild {
		// 计算当前节点与已存在子节点的公共前缀
		prefix, find := getSubsetPrefix(next.path, node.Cchild[i].path)
		if find {
			// 拆分已有子节点：将公共前缀作为父节点，原节点挂为其子节点
			if len(prefix) != len(node.Cchild[i].path) {
				node.Cchild[i].path = node.Cchild[i].path[len(prefix):]
				node.Cchild[i] = &nodeMux{
					path:   prefix,
					Cchild: []*nodeMux{node.Cchild[i]},
				}
			}

			// 继续递归插入剩余路径
			next.path = next.path[len(prefix):]
			if next.path == "" {
				return node.Cchild[i]
			}
			return node.Cchild[i].insertNodeConst(next)
		}
	}

	// 插入新常量节点并按首字母排序
	node.Cchild = append(node.Cchild, next)
	for i := len(node.Cchild) - 1; i > 0; i-- {
		if node.Cchild[i].path[0] < node.Cchild[i-1].path[0] {
			node.Cchild[i], node.Cchild[i-1] = node.Cchild[i-1], node.Cchild[i]
		}
	}
	return next
}
```

## routerCoreMux 匹配

`Match` 是用于请求路由匹配的方法。其核心逻辑如下：
- 节点查找： 首先调用 `lookNode` 方法，根据请求路径查找对应的节点。如果返回的节点为空，说明路径未匹配成功，此时返回默认的 `404` 参数与处理函数。
- 指定方法匹配： 如果路径匹配成功，接下来会在节点中查找与请求方法对应的处理函数。如果存在，则直接返回。
- any 方法支持： 如果当前节点包含 `any` 方法（`MethodAny`）对应的处理函数，则会进一步检查该请求方法是否在允许的 `anyMethods` 集合中。若匹配成功，则使用 `any` 对应的处理函数。
- 未匹配方法处理： 若节点中不存在当前方法对应的处理函数，也未通过 `any` 匹配，则返回默认的 `405` 参数和处理函数，表示请求方法不被允许。

在 `node` 方法中，优先匹配具体的请求方法，再判断是否存在 `ANY` 方法，从而实现了方法匹配的优先级策略：
`指定方法 > Any 方法`（即指定方法会覆盖 `Any` 方法，反之不成立）。

> [!WARNING]
> 需要注意，`any` 并不表示支持所有 HTTP 方法，而是一个特定方法子集，其定义为：`eudore.DefaultRouterAnyMethod`，所以允许的方法为：`eudore.DefaultRouterAllMethod`。

```golang
// 匹配一个请求，如果方法不允许直接返回node405，未匹配返回node404。
func (mux *routerCoreMux) Match(method, path string, params *eudore.Params) Handler {
	node := mux.root.lookNode(path, params)
	// 处理404
	if node == nil {
		*params = params.Add(mux.params404...)
		return mux.handler404
	}

	// 指定方法
	params.Set(eudore.ParamRoute, node.route)
	for _, h := range node.handlers {
		if h.method == method {
			*params = params.Add(h.params...)
			return h.funcs
		}
	}
	// any 方法
	if node.anyHandler != nil {
		for _, m := range mux.anyMethods {
			if m == method {
				*params = params.Add(node.anyParams...)
				return node.anyHandler
			}
		}
	}
	// 处理405
	*params = params.Add("allow", strings.Join(mux.getAllows(node), ", ")).Add(mux.params405...)
	return mux.handler405
}
```

## Node 查找


`lookNode` 方法是路由查找的核心函数，采用递归方式执行路径匹配，查找逻辑主要分为四步：

1. **当前节点终止匹配检测**
   当路径 `key` 已匹配完且当前节点存在路由（`node.route != ""`），表示完整路径命中，直接返回当前节点。
2. **常量节点匹配**
   遍历当前节点的常量子节点 `Cchild`，查找是否存在路径前缀匹配的子节点。  
   若匹配成功，则截取匹配部分后递归查找剩余路径；找到匹配节点后立即返回，终止递归。
3. **变量节点匹配**
   遍历变量子节点 `Pchild`，以第一个 `'/'` 分隔当前路径，提取该段作为变量值，并递归匹配剩余路径。  
   如果某个变量节点匹配成功，将该段路径添加为参数，并返回对应节点。
4. **通配符节点匹配**
   若当前节点存在通配符子节点 `Wchild`，则视为剩余路径全部匹配，将路径作为参数传入，并返回通配符节点。
5. 如果上述四步均未命中任何子节点，则返回 `nil` 表示匹配失败。

由于常量、变量和通配符子节点是分别存储的，因此天然实现了如下匹配优先级：**常量 > 变量 > 通配符**

该实现结构清晰，递归深度可控，且整体代码复杂度仅为 13，**未使用 `goto` 语句**，是一个极简但完整的 radix 路由查找实现。

> [!TIP]
> 当前采用递归方式进行路径匹配，但是未进行递归消除，可能存在性能优化空间；若递归消除，将会显著提升代码复杂度。

```go
func (node *nodeMux) lookNode(key string, params *eudore.Params) *nodeMux {
	if key != "" {
		// 2. 常量路径匹配
		for _, child := range node.Cchild {
			if child.path[0] >= key[0] {
				length := len(child.path)
				if len(key) >= length && key[:length] == child.path {
					if n := child.lookNode(key[length:], params); n != nil {
						return n
					}
				}
				break
			}
		}

		// 3. 变量路径匹配
		if node.Pchild != nil {
			pos := strings.IndexByte(key, '/')
			if pos == -1 {
				pos = len(key)
			}
			currentKey, nextkey := key[:pos], key[pos:]
			for _, child := range node.Pchild {
				if n := child.lookNode(nextkey, params); n != nil {
					*params = params.Add(child.name, currentKey)
					return n
				}
			}
		}
	} else if node.route != "" {
		// 1. 路由终止条件：完整路径命中
		return node
	}

	// 4. 通配符路径匹配
	if node.Wchild != nil {
		*params = params.Add(node.Wchild.name, key)
		return node.Wchild
	}
	return nil
}
```

## 路径切割

路由路径在注册时需要根据节点类型进行拆分，便于后续按类型创建对应的 `node` 并插入到路由树中。本方法通过分析字符模式，将路径按静态、参数、通配符进行划分。

例如路径 `/api/:get/*` 中，`:get` 表示参数节点，`*` 表示通配符节点，因此应将其拆分为多个部分：`[/api/ :get / *]`，再逐步创建对应Node并插入到路由树中。


字符串路径切割示例：

```go
 /                       [/]
 /api/note/              [/api/note/]
 //api/*                 [//api/ *]
 //api/*name             [//api/ *name]
 /api/get/               [/api/get/]
 /api/get                [/api/get]
 /api/:get               [/api/ :get]
 /api/:get/*             [/api/ :get / *]
 {/api/**{}:get/*}       [/api/**{ :get / *}]
 /api/:name/info/*       [/api/ :name /info/ *]
 /api/:name|^\\d+$/info  [/api/ :name|^\d+$ /info]
 /api/*|{^0/api\\S+$}    [/api/ *|^0/api\S+$]
 /api/*|^\\$\\d+$        [/api/ *|^\$\d+$]
```

路径切割函数实现如下：

```go
func getSplitPath(path string) []string {
	var strs []string
	bytes := make([]byte, 0, 64)
	var isblock, isconst bool
	for _, b := range path {
		// 块模式
		if isblock {
			if b == '}' {
				if len(bytes) != 0 && bytes[len(bytes)-1] != '\\' {
					isblock = false
					continue
				}
				// escaping }
				bytes = bytes[:len(bytes)-1]
			}
			bytes = append(bytes, string(b)...)
			continue
		}
		switch b {
		case '/':
			// constant mode, creates a new string in non-constant mode
			if !isconst {
				isconst = true
				strs = append(strs, string(bytes))
				bytes = bytes[:0]
			}
		case ':', '*':
			// variable pattern or wildcard pattern
			isconst = false
			strs = append(strs, string(bytes))
			bytes = bytes[:0]
		case '{':
			isblock = true
			continue
		}
		bytes = append(bytes, string(b)...)
	}
	strs = append(strs, string(bytes))
	if strs[0] == "" {
		strs = strs[1:]
	}
	return strs
}
```

当调用 `Router.AddHandler` 注册 `TEST` 方法时，会输出 `getSplitPath()` 的切割结果，方便调试和观察路径拆解效果。
