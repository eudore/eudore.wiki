Package policy 实现基于策略的数据权限访问控制。

# 术语表

| 名词 | 描述 | 解释 |
| ------------ | ------------ | ------------ |
| policy | 策略 | pbac最基本的策略内容 |
| member | 成员 | 策略和用户id绑定关系 |
| statement | 策略描述 | 策略的描述块，每个statement对象定义一项权限内容 |
| effect | 影响 | 定义statement对象鉴权结果为Allow/Deny |
| action | 行为 | 定义statement匹配的参数action |
| resource | 资源 | 定义statement匹配的参数resource |
| conditions | 条件 | 定义statement匹配的检查条件  |
| data | 数据权限 | 定义statement匹配的数据权限  |

类型定义json tag含义`omitempty`均为可选属性；本文档内数组均指golang切片类型，数组类型方便描述。

# policy

policy对象是pbac基本的策略描述对象，定义策略的权限内容，使用Statement对象描述具体的策略内容。

鉴权时存在一个Statement对象匹配请求时，就将返回Statement.Effect结果。

```go
type Policy struct {
    PolicyID    int         `json:"policy_id" alias:"policy_id"`
    PolicyName  string      `json:"policy_name,omitempty" alias:"policy_name"`
    Description string      `json:"description,omitempty" alias:"description"`
    Statement   []Statement `json:"statement" alias:"statement"`
}
```

# member

member对象描述pbac授权，记录UserID和PolicyID的形成策略绑定关系。

pbac策略描述存在Allow/Deny两种鉴权结果，因此需要Index值描述授权优先级，处理绑定的policy描述优先级。

expiration属性记录授权过期时间，可选。

```go
type Member struct {
    UserID      int       `json:"user_id" alias:"user_id"`
    PolicyID    int       `json:"policy_id" alias:"policy_id"`
    Index       int       `json:"index" alias:"index" description:"越大优先级越高，如果小于0移除授权"`
    Description string    `json:"description,omitempty" alias:"description"`
    Expiration  time.Time `json:"expiration,omitempty" alias:"expiration"`
}
```

# statement

policy对象描述具有多个statement对象，而每一个statement对象为一个权限描述。

Statement的Effect描述鉴权结果是Allow/Deny。

Action和Resource属性记录Statement匹配的行为和资源，鉴权时匹配任意Action和任意Resource，这个Statement对象就算匹配，将返回Effect结果。

Action和Resource属性中可以使用`*`通配符代表任意字符串，例如`Get*`就描述了Get任意资源。

注意：在`Package policy`中，如果`*`通配符不在字符串结尾，则字符串不会匹配Action和Resource的默认分隔符`:`和`/`，需要手动指定多个字符串描述。

```go
type Statement struct {
	Effect       bool                         `json:"effect"`
	Action       []string                     `json:"action"`
	Resource     []string                     `json:"resource"`
	Description  string                       `json:"description,omitempty" alias:"description"`
	treeAction   *starTree
	treeResource *starTree
}
```

例如：允许任意服务 任意控制器 的Get\*行为,资源要是对象users或groups。

```json
{
	"policy_id": 1,
	"policy_name": "GuestGet",
	"description": "访客权限",
	"statement": [
		{
			"effect": true,
			"action": ["*:*:Get*"],
			"resource": ["users/*",	"groups/*"],
			"description": "允许任意服务 任意控制器 的Get*行为,资源要是对象users或groups"
		}
	]
}
```

# condition

Condition是Statement定义在Action和Resource属性之外额外需要的匹配条件，允许设置自定义的条件规则，`Statement.Conditions`是一个可选数据。

在Statement中定义`Conditions map[string]json.RawMessage`接受json字符串数据，在`Statement.UnmarshalJSON`方法解析json将Conditions字符串对象解析为`conditions Condition`对象用于匹配使用。

```go
type Statement struct {
	Effect       bool                         `json:"effect"`
	Action       []string                     `json:"action"`
	Resource     []string                     `json:"resource"`
	Description  string                       `json:"description,omitempty" alias:"description"`
	Conditions   map[string]json.RawMessage   `json:"conditions,omitempty"`
	treeAction   *starTree
	treeResource *starTree
	conditions   Condition                `json:"-"`
}
```

Condition对象定义默认是一个接口，使用`eudore.Context`获取请求上下文与eudore框架绑定，可以通过函数注册自定义条件构造函数（版本迭代遗漏）。

自定义的Condition对象通过实现`UnmarshalJSON`和`MarshalJSON`方法实现json接口，实现Condition对象解析。

```go
type Condition interface {
	Match(ctx eudore.Context) bool
}

// 默认策略构造函数
conditionObjects = map[string]func() Condition{
	"and":      func() Condition { return &conditionAnd{} },
	"or":       func() Condition { return &conditionOr{} },
	"sourceip": func() Condition { return &conditionSourceIP{} },
	"date":     func() Condition { return &conditionDate{} },
	"time":     func() Condition { return &conditionTime{} },
	"method":   func() Condition { return &conditionMethod{} },
	"params":   func() Condition { return &conditionParams{} },
}
```

例如：限制策略要求客户端ip是127或192。

```json
{
	"policy_id": 1,
	"policy_name": "GuestGet",
	"description": "访客权限",
	"statement": [
		{
			"effect": true,
			"action": ["*:*:Get*"],
			"resource": ["users/*",	"groups/*"],
			"description": "允许任意服务 任意控制器 的Get*行为,资源要是对象users或groups 限制策略要求客户端ip是127或192",
			"conditions": {
				"sourceip": ["127.0.0.1", "192.168.0.0/24"]
			}
		}
	]
}
```

# data

Data是Statement定义在数据权限，允许设置自定义的条件规则，`Statement.Data`是一个可选数据。

在Statement中定义`Data map[string][]json.RawMessage`接受json字符串数据，在`Statement.UnmarshalJSON`方法解析json将Conditions字符串对象解析为`data map[string][]interface{}`对象用于匹配使用。

```go
type Statement struct {
	Effect       bool                         `json:"effect"`
	Action       []string                     `json:"action"`
	Resource     []string                     `json:"resource"`
	Description  string                       `json:"description,omitempty" alias:"description"`
	Conditions   map[string]json.RawMessage   `json:"conditions,omitempty"`
	Data         map[string][]json.RawMessage `json:"data,omitempty"`
	treeAction   *starTree
	treeResource *starTree
	conditions   Condition                `json:"-"`
	data         map[string][]interface{} `json:"-"`
}
```

Data对象为`interface{}`类型，可以由自定义构造函数返回类型，可以通过函数注册自定义数据构造函数（版本迭代遗漏）。

自定义的Data对象通过实现`UnmarshalJSON`和`MarshalJSON`方法实现json接口，实现Data对象解析。

在Statement中数据权限定义为`map[string][]interface{}`类型存储，map的key为数据权限的名称，value为数据权限的数组值。

将数据存储定为数组类型，可以使用切片append函数直接将同类数据相互合并，然后将同类数据权限集合附加到请求上下文。

```go
// 默认数据构造函数
dataObjects = map[string]func() interface{}{
	"menu": func() interface{} { return new(string) },
}
```


statement1就定义了权限，statement2定义了menu数据权限，请求aciton=GetMenu就能拉到menu列表，业务渲染widget就判断权限列表是否有某个值。

```json
{
	"policy_id": 1,
	"policy_name": "GuestGet",
	"description": "访客权限",
	"statement": [
		{
			"effect": true,
			"action": ["*:*:Get*"],
			"resource": ["users/*",	"groups/*"],
			"description": "允许任意服务 任意控制器 的Get*行为,资源要是对象users或groups 限制策略要求客户端ip是127或192",
			"conditions": {
				"sourceip": ["127.0.0.1", "192.168.0.0/24"]
			}
		},
		{
			"action": ["GetMenu"],
			"description": "加载用户菜单数据权限 限制策略要求客户端ip是127或192",
			"conditions": {
				"sourceip": ["127.0.0.1", "192.168.0.0/24"]
			},
			"data": {
				"menu": ["*:*:Get*"]
			}			
		}
	]
}
```

# example

```json
{
	"policy_id": 1,
	"policy_name": "PolicyExample",
	"description": "show polict all example",
	"statement": [
		{
			"effect": true,
			"action": ["*:*:Get*"],
			"resource": ["users/*",	"groups/*"],
			"conditions": {
				"and": {},
				"or": {},
				"method": ["GET", "POST", "OPTIONS"],
				"sourceip": ["127.0.0.1", "192.168.0.0/24"],
				"time": {"before": "2020-01-01", "after": "2222-01-01"},
				"params": {
					"user_id": ["1", "2"],
					"group_id": ["1"]
				}
			},
			"data": {
				"menu": ["Get*"],
				"database": [
					{
						"schema":"",
						"table":"",
						"disable": ["password","salf"],
						"conditions": [
							{"expr":"creat_time<now()-3d"},
							{"expr":"user_id=?", "values": ["value:param:Userid"] }
						]
					},
					{
						"schema":"",
						"table":"Accopt:UserMenu",
						"conditions": [{"expr": "MenuName='Home'"} ]
					}
				],
				"fitle": [
					{
						"package":"",
						"name":"",
						"rows":[
							{"creat_time": "now-3d"} 
						],
						"cloumns": [
							{"field": "email", "action": "zero"}
						]
					}
				]
			}
		}
	]
}
```


	app.AnyFunc("/menu action=Menu", func(ctx eudore.Context) {
		ctx.Render(ctx.Value(eudore.NewContextKey("policy-menu")))
	})

	pbac.AddPolicy(`{"policy_id":9,"statement":[{"effect":true,"action":["Menu"],"data":{"menu":["Home"]}}]}`)
	pbac.AddPolicy(`{"policy_id":10,"statement":[{"effect":true,"action":["Menu"],"data":{"menu":["Index"]}}]}`)

	client.NewRequest("GET", "/menu").Do().Callback(eudore.NewResponseReaderOutBody())


在pbac结果存在effect=true/false两种情况，增加了一种半过的状态为数据权限，检查策略如果effect=true/false && data==null为允许或拒绝结果，如果 data!=null，为数据权限结果，匹配全部策略将全部的数据权限slice拼接成，然后附加到请求上下文中。
effect=true 请求通过
data!=null  请求半过，正常处理 数据条件限制，pbac外增加的数据权限中间态。
effect=false 请求拒绝

创建一个api 指定action=Menu，作用从上下文拿到数据 policy-menu。
在策略里面设置多个statement， statement1是操作1的权限，statement2是菜单1的数据权限。
当请求action=Menu，从请求上下文拿到对应的policy-menu数据权限，为全部的menu值，当前menu为空没有处理，应该返回["\*"]。



