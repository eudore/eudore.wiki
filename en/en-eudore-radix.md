# Radix

A **Radix Tree** is an efficient **prefix matching data structure** that optimizes storage 
and lookup performance by merging common prefixes in paths
It's particularly suitable for fast matching of multiple paths.

Radix trees reduce the number of nodes by compressing prefixes. If a node has only one child, it merges with its parent node.

> [!TIP]
> The core idea of a **Trie Tree** and a **Radix Tree** is the same: both are tree structures built on character prefixes.
> The difference lies in how nodes store data: each `Trie` node stores a single character, 
  while each `Radix` node can store multiple consecutive characters (a substring).
> Therefore, the **Radix Tree** is also called a "compressed prefix tree". Compared to a Trie, 
  it saves more space and is better suited for handling path structures with many repeated prefixes.

## Radix Construction

Here’s an example of building a Radix tree:

1. **Insert "test"**
   Initial state with a single node `test`:

   ```
   test
   ```

2. **Insert "team"**
   `test` and `team` share a common prefix `te`, so `te` becomes the parent node, with children `st` and `am`:

   ```
   te
   ├── st
   └── am
   ```

3. **Insert "api"**
   `api` shares no common prefix with existing nodes, so it's added directly at the root level:

   ```
   te
   ├── st
   └── am
   api
   ```

After three insertions, the Radix tree structure becomes:

Each path from the root to a terminal node represents a complete key, and any intermediate node may store data.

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

## Radix Lookup

To search a string, match the prefix of the string with the node’s path. If it matches, proceed with the remaining substring.

For example, looking up `append`:

1. Node (root.1) matches `app`, leaving the remainder `end`; then repeat the process.
2. Node (root.1.1) matches `end` — lookup succeeds.

Example tree structure:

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

## Radix Implementation

Below is a Golang implementation of the Radix tree, supporting insert, delete, and lookup operations:

```go
package main

import (
	"fmt"
	"strings"
)

// Definition of a Radix tree node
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

	fmt.Println(tree.Lookup("app"))      // Lookup "app"
	fmt.Println(tree.Lookup("append"))   // Lookup "append"
	tree.Delete("app")                   // Delete "app"
	fmt.Println(tree.Lookup("app"))      // Lookup "app" again
	fmt.Println(tree.Lookup("append"))   // Lookup "append" again
}

// Create a new Radix tree
func newRadixTree() *radixNode {
	return &radixNode{}
}

// Insert operation
func (node *radixNode) Insert(path string, val interface{}) {
	// Use path as default data if val is nil
	if val == nil {
		val = path
	}
	if path == "" {
		node.val = val
		return
	}

	for i := range node.children {
		// Check if current node shares a common prefix
		prefix, find := getSubsetPrefix(path, node.children[i].path)
		if find {
			// If a common prefix exists, split the node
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
	// If no common prefix with any child, add a new path node
	node.children = append(node.children, &radixNode{path: path, val: val})
}

// Delete operation
func (node *radixNode) Delete(path string) bool {
	if path == "" {
		node.val = nil
		return true
	}

	for i, child := range node.children {
		// Not implemented: merge node if it has only one child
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

// Lookup operation
func (node *radixNode) Lookup(path string) interface{} {
	if path == "" {
		return node.val
	}
	// Keep matching and consuming prefixes until the path is fully matched
	for _, child := range node.children {
		if strings.HasPrefix(path, child.path) {
			return child.Lookup(strings.TrimPrefix(path, child.path))
		}
	}
	return nil
}

// Get the longest common prefix between two strings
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

`RouterCoreMux` is a high-performance router independently implemented based on a **Radix Tree** with refix compression optimization.
It implements the `RouterCore` interface, handling route registration and matching via the radix algorithm.
The higher-level wrapping logic is provided by the `Router` interface, while `RouterCore` focuses solely on **registration** and **matching**.

A standard Radix Tree only supports const string path matching and lacks variable routes or wildcard routes.
Therefore, `routerCoreMux` extends the insert and match logic to support **parameters routes** and **wildcard routes**.

Built on the radix tree algorithm, `routerCoreMux` uses **node type classification** for processing,
delivering high performance, rich functionality, and low implementation complexity.
Some functionality in this implementation is simplified;
see: [routerCoreMux simplified version](https://github.com/eudore/eudore/blob/master/_example/benchRouter_test.go#L650).

> [!TIP]
> This implementation uses a different `Handler` function define from [eudore.Router], but the registration and matching mechanism is the same.

Definition of `routerCoreMux`:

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
	path  string // current node path
	name  string // variable or wildcard name
	route string // route string for 405 method info

	// three types of child nodes
	Cchild []*nodeMux
	Pchild []*nodeMux
	Wchild *nodeMux

	// handlers for standard methods and MethodAny
	handlers   []nodeMuxHandler
	anyParams  eudore.Params
	anyHandler Handler
}
```

> [!IMPORTANT]
> The `nodeMux` structure does not have a `kind` field to distinguish between const, parameter, or wildcard nodes.
> A node is considered a **const node** when `name` is empty, 
  while **parameter** and **wildcard** nodes are identified by checking the prefix of `path`.


`routerCoreMux` call stack:

```
HandleFunc     // top-level method to register a route
  insertRoute  // builds the node tree and sets routing info
    getSplitPath   // splits the path string into segments
    for:           // adds each segment as a tree node
      insertNode   // finds or adds a new node for the segment
    setHandler     // assigns the handler for the node
    setRoute       // sets route path (for 405), or stores param route path
Match          // matches a route, handles 404 and 405
  lookNode     // tries constant → parameter → wildcard nodes in order
```

## Route Registration

The `HandleFunc` method handle route registration based on the route method type:

- If method is `"NOTFOUND"` or `"404"`, store the parsed path in `params404` and assign the handler to `handler404`.
- If method is `"METHODNOTALLOWED"` or `"405"`, store the parsed path in `params405` and assign the handler to `handler405`.
- If method is `MethodAny`, call `insertRoute` to register a wildcard route.
- Otherwise, check if the method is allowed via `mux.allMethods`; if so, register it using `insertRoute`.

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

In `insertRoute`, the route registration starts from the root node and inserts nodes level by level.
The last node in the path is the route endpoint where handler and parameter info are stored.

The registration process includes four steps:
- Split (`getSplitPath`): The original path string is split into segments using the characters `':'` and `'*'` 
  based on the [splitting rules](#path-splitting), resulting in a sequence of path fragments of different types.
- Create (`newStdNode`): Each path segment is examined to determine its type (const, parameter, or wildcard) based on its prefix. 
  If the segment starts with `':'` or `'*'`, it is a parameter or wildcard node; otherwise, it is a const node. 
  A corresponding node is then created.
- Insert (`insertNode`): The newly created node is inserted into the appropriate position in the radix tree. 
  If a structurally identical node already exists, it is reused.
- Setting (`setHandler`): The final leaf node is assigned its corresponding `Handler` and path parameters to complete the registration process.

```go
func (mux *routerCoreMux) insertRoute(method, path string, val Handler) {
	node := mux.root
	params := eudore.NewParamsRoute(path)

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

The `setHandler` method is used to bind the processing method to the processor.
When the provided method is `MethodAny`, it is stored as `anyHandler` and `anyParams`.
Otherwise, the method checks whether the current node already has a handler for the given method:

- If the method already exists, the handler and params are overwritten.
- If not, a new method-handler entry is appended.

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

## Node Insertion

The `insertNode` method inserts a new node under the current node. If a node of the same type already exists, it is reused;
otherwise, it is added to the appropriate child collection.

```go
// insertNode adds a child node to the current node.
func (node *nodeMux) insertNode(next *nodeMux) *nodeMux {
	switch {
	case next.name == "": // const path
		return node.insertNodeConst(next)
	case next.path[0] == ':': // parameter path
		for _, n := range node.Pchild {
			if n.path == next.path {
				return n
			}
		}
		node.Pchild = append(node.Pchild, next)
	case next.path[0] == '*': // wildcard path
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

The `insertNodeConst` function is used for const path segments (no `:` or `*` prefix).
It ensures correct radix tree structure by splitting overlapping paths into shared prefix nodes before inserting.

```go
// insertNodeConst handles insertion of const path nodes.
func (node *nodeMux) insertNodeConst(next *nodeMux) *nodeMux {
	for i := range node.Cchild {
		prefix, find := getSubsetPrefix(next.path, node.Cchild[i].path)
		if find {
			if len(prefix) != len(node.Cchild[i].path) {
				node.Cchild[i].path = node.Cchild[i].path[len(prefix):]
				node.Cchild[i] = &nodeMux{
					path:   prefix,
					Cchild: []*nodeMux{node.Cchild[i]},
				}
			}
			next.path = next.path[len(prefix):]
			if next.path == "" {
				return node.Cchild[i]
			}
			return node.Cchild[i].insertNodeConst(next)
		}
	}

	node.Cchild = append(node.Cchild, next)
	for i := len(node.Cchild) - 1; i > 0; i-- {
		if node.Cchild[i].path[0] < node.Cchild[i-1].path[0] {
			node.Cchild[i], node.Cchild[i-1] = node.Cchild[i-1], node.Cchild[i]
		}
	}
	return next
}
```

## routerCoreMux Matching

The `Match` method is used to match requests to registered routes. The core logic is as follows:

* **Node Lookup**: It starts by calling the `lookNode` function to find the matching node for the requested path. 
  If no node is found, it means the path did not match any route, and the default `404` parameters and handler are returned.
* **Specific Method Match**: If a node is found, it attempts to locate a handler that matches the HTTP method. 
  If one is found, it is returned directly.
* **MethodAny Support**: If the node has a handler for `MethodAny`, 
  the method will check whether the current HTTP method is included in the allowed `anyMethods` set. If matched, the `any` handler is used.
* **Method Not Allowed**: If no handler is found for the method, and no match is made through `any`, 
  the default `405` parameters and handler are returned, indicating the method is not allowed.

With in the `node`, method-specific handlers take priority over `MethodAny`, forming this precedence:
**Specific Method > MethodAny** (specific handlers override `any`, but not vice versa).

> [!WARNING]
> Note that `MethodAny` does not is "all HTTP methods" — it's limited to a predefined subset defined by `eudore.DefaultRouterAnyMethod`.
> The full list of allowed methods is defined in `eudore.DefaultRouterAllMethod`.

```golang
// Matches a request. If the method is not allowed, returns node405; if not matched at all, returns node404.
func (mux *routerCoreMux) Match(method, path string, params *eudore.Params) Handler {
	node := mux.root.lookNode(path, params)
	// Handle 404
	if node == nil {
		*params = params.Add(mux.params404...)
		return mux.handler404
	}

	// Match method
	params.Set(eudore.ParamRoute, node.route)
	for _, h := range node.handlers {
		if h.method == method {
			*params = params.Add(h.params...)
			return h.funcs
		}
	}
	// Match MethodAny
	if node.anyHandler != nil {
		for _, m := range mux.anyMethods {
			if m == method {
				*params = params.Add(node.anyParams...)
				return node.anyHandler
			}
		}
	}
	// Handle 405
	*params = params.Add("allow", strings.Join(mux.getAllows(node), ", ")).Add(mux.params405...)
	return mux.handler405
}
```

## Node Lookup

The `lookNode` function is the core of the route matching logic. It performs recursive matching in four main steps:

1. **Check for Route Termination**
   If the input `key` (path) is empty and the current node has a registered route (`node.route != ""`), 
   a full match has been found — return this node.

2. **Const Node Matching**
   Iterate through the constant child nodes (`Cchild`) and look for a matching prefix.
   If found, trim the matched part and recursively match the remaining path. Stop once a match is found.

3. **Parameter Node Matching**
   Iterate through parameter child nodes (`Pchild`). Split the path at the first `'/'`, 
   use the first segment as a parameter, and recursively match the rest.
   If matched, store the segment as a parameter and return the node.

4. **Wildcard Node Matching**
   If a wildcard child (`Wchild`) exists, treat the remaining path as matched. Add the path as a wildcard parameter and return the node.

5. **If none match**, return `nil` to indicate a failed match.

Because const, parameter, and wildcard nodes are stored separately, this structure inherently ensures the following **matching priority**:
**Const > Parameter > Wildcard**

This implementation is clean, recursion depth is limited, and complexity remains low (only 13).
It also avoids `goto` statements, making it a minimal yet complete radix-based router matcher.

> [!TIP]
> The matcher uses recursion and does not apply tail-recursion elimination.
> While this keeps the implementation simple, applying recursion elimination could improve performance but would also increase complexity.

```go
func (node *nodeMux) lookNode(key string, params *eudore.Params) *nodeMux {
	if key != "" {
		// 2. Const path matching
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

		// 3. Parameter path matching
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
		// 1. Termination: full route matched
		return node
	}

	// 4. Wildcard path matching
	if node.Wchild != nil {
		*params = params.Add(node.Wchild.name, key)
		return node.Wchild
	}
	return nil
}
```

## Path Splitting

When registering routing paths, they need to be split based on node type to allow corresponding `node` structures to be created
and inserted into the routing tree. This method analyzes character patterns to divide the path into const segments, parameters, and wildcards.

For example, in the path `/api/:get/*`, `:get` represents a parameter node and `*` represents a wildcard node.
Therefore, it should be split into segments: `[/api/ :get / *]`, and each part is used to create and insert the appropriate node into the radix tree.

Example:

```text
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

Function:

```go
func getSplitPath(path string) []string {
	var strs []string
	bytes := make([]byte, 0, 64)
	var isblock, isconst bool
	for _, b := range path {
		// Block mode
		if isblock {
			if b == '}' {
				if len(bytes) != 0 && bytes[len(bytes)-1] != '\\' {
					isblock = false
					continue
				}
				// Escaping }
				bytes = bytes[:len(bytes)-1]
			}
			bytes = append(bytes, string(b)...)
			continue
		}
		switch b {
		case '/':
			// Constant mode, create a new string in non-constant mode
			if !isconst {
				isconst = true
				strs = append(strs, string(bytes))
				bytes = bytes[:0]
			}
		case ':', '*':
			// Variable pattern or wildcard pattern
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

When calling `Router.AddHandler` to register a `TEST` method, the output of `getSplitPath()` will show the split result,
which is useful for debugging and observing the breakdown of the path.
