# golang reflect原理解读

reflect包实现具有两个基础unsafe操作内存对齐和runtime包的变量。

# runtime变量

## Value

首先我们按照go的规则先简单的定义一个变量类型Value，Value有两个类型成员属性typ和ptr，typ是类型表示这个变量是什么对象，ptr是一个地址执行这个变量的地址。

当我们去操作一个变量时就按照Type类型来操作，而操作对象的数据就在内存的ptr位置。

```golang
// 如果看reflect或runtime源码会发现两种相识，只不过被我删了不少属性。
type Value struct {
	typ Type
	ptr uintptr
}

type Type interface {
	Name() string         // by all type
	Index(int) Value      // by Slice Array
	MapIndex(value) Value // by Map
	Send(Value)           // By Chan
}
```
## Type

变量类型Type定义的是一个接口，因为不同变量也不同的操作方法，例如Map的获取/设置值，Slice和Array的获取一个索引，Chan具有发送和接实一个对象，Struct可以获得一个结构体属性，属性具有tag，这样不同的类型就具有不同独特的操作方法，如果Map类型调用Index方法无法实现就会panic了。

# reflect Type

```golang
type rtype struct {
	size    uintptr
	ptrdata uintptr
	kind    uint8
	...
}

// arrayType represents a fixed array type.
type arrayType struct {
	rtype
	elem  *rtype // array element type
	slice *rtype // slice type
	len   uintptr
}

// chanType represents a channel type.
type chanType struct {
	rtype
	elem *rtype  // channel element type
	dir  uintptr // channel direction (ChanDir)
}

// ptrType represents a pointer type.
type ptrType struct {
	rtype
	elem *rtype // pointer element (pointed at) type
}

// sliceType represents a slice type.
type sliceType struct {
	rtype
	elem *rtype // slice element type
}

// structType represents a struct type.
type structType struct {
	rtype
	pkgPath name
	fields  []structField // sorted by offset
}

// Struct field
type structField struct {
	name        name    // name is always non-empty
	typ         *rtype  // type of field
	offsetEmbed uintptr // byte offset of field<<1 | isEmbedded
}
```