# Eudore Logger

`Logger` 接口实现结构体化日志输出，本部内容主要定义在 [logger.go](https://github.com/eudore/eudore/blob/master/logger.go#L27-L58) 
[loggerformatter.go](https://github.com/eudore/eudore/blob/master/loggerformatter.go)
[loggerhandler.go](https://github.com/eudore/eudore/blob/master/loggerhandler.go)。

内置实现这些功能：
- 五级日志格式化输出
- 结构化日志支持
- 文件行信息支持
- 初始化日志处理
- 自定义日志处理 Hook
- JSON/Text 格式的有序日志输出
- Fatal日志等级可停止应用
- 统计信息记录
- 基于表达式的日志过滤
- 异步日志超时写入
- 标准输出流支持彩色 Level 显示
- 日志文件输出
- 日志文件滚动
- 日志文件滚动软连接
- 日志文件清理

接口定义：
```go
type Logger interface {
	Debug(args ...any)
	Info(args ...any)
	Warning(args ...any)
	Error(args ...any)
	Fatal(args ...any)
	Debugf(format string, args ...any)
	Infof(format string, args ...any)
	Warningf(format string, args ...any)
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
	WithField(key string, val any) Logger
	WithFields(keys []string, vals []any) Logger
	GetLevel() LoggerLevel
	SetLevel(level LoggerLevel)
}
```

**Logger** 接口除了提供五级日志格式化输出方法，还包含以下方法和组件：
- `WithField` 和 `WithFields`  
  支持结构化日志，方便为日志信息添加上下文数据，使日志内容更具可读性和关联性。
- `SetLevel` 和 `GetLevel`  
  管理日志级别，可以灵活控制输出的日志内容，有助于在不同的环境下调整日志的详细程度。
- **LoggerEntry**  
  结构体用于保存日志的基本信息，例如日志级别、时间戳和消息内容。
- **LoggerHandler**  
  用于实现自定义的日志处理逻辑。  

## NewLogger

```go
type loggerStd struct {
	LoggerEntry
	Handlers []LoggerHandler
	Pool     *sync.Pool
	Logger   bool
	Depth    int32
}

func NewLogger(config *LoggerConfig) Logger {
	if config == nil {
		// ...
	}

	handlers := config.getHandlers()
	size := DefaultLoggerEntryFieldsLength
	buff := DefaultLoggerEntryBufferLength
	pool := &sync.Pool{}
	pool.New = func() any {
		return &loggerStd{
			Handlers: handlers,
			Pool:     pool,
			LoggerEntry: LoggerEntry{
				Level:  config.Level,
				Keys:   make([]string, 0, size),
				Vals:   make([]any, 0, size),
				Buffer: make([]byte, 0, buff),
			},
		}
	}

	log := pool.New().(*loggerStd)
	log.Logger = true
	log.Depth = 4
	if config.Caller {
		log.Depth |= 0x100
	}

	return log
}

func (c *LoggerConfig) getHandlers() []LoggerHandler {
	hs := c.Handlers
	hs = append(hs, c.getFormatter()...)
	hs = append(hs, c.getHooks()...)
	hs = append(hs, c.getWriters()...)
	sort.Slice(hs, func(i, j int) bool {
		return hs[i].HandlerPriority() < hs[j].HandlerPriority()
	})
	return hs
}
```

`NewLogger` 函数通过接受一个 `LoggerConfig` 配置对象，创建一个新的 `Logger` 实例。  
具体步骤包括：
- 配置默认值：如果没有提供配置，则使用默认值。
- 初始化日志处理器（`LoggerHandler`）：根据配置生成适合的处理器。
- 创建日志池（`sync.Pool`）：提高性能，避免日志对象的频繁创建和销毁。
- 初始化日志深度（`Depth`）：决定日志信息中调用栈的深度。
- 返回初始化完成的 `loggerStd` 实例。

> [!TIP]
> 其中 `getHandlers` 包含 Formatter Hook Writer三类，并按照 `HandlerPriority()` 进行优先级排序。

### 日志输出

```go
func (log *loggerStd) Debug(args ...any) {
	log.format(LoggerDebug, args...)
}
func (log *loggerStd) Info(args ...any) {
	log.format(LoggerInfo, args...)
}
func (log *loggerStd) format(level LoggerLevel, args ...any) {
	if log.Level <= level {
		if log.Logger {
			log = log.getLogger()
		}
		log.Level = level
		log.Message = fmt.Sprintln(args...)
		log.Message = log.Message[:len(log.Message)-1]
		log.handler()
		log.Pool.Put(log)
	}
}
func (log *loggerStd) handler() {
	// 已简化
	if len(log.Message) > 0 || len(log.Keys) > 0 {
		switch log.Depth >> 8 {
		case 1:
			fname, file := GetCallerFuncFile(int(log.Depth) & 0xff)
			log.Keys = append(log.Keys, "func", "file")
			log.Vals = append(log.Vals, fname, file)		
		case 2, 3:
			log.Keys = append(log.Keys, "stack")
			log.Vals = append(log.Vals, GetCallerStacks(int(log.Depth&0xff)+1))
		}

		for _, h := range log.Handlers {
			if log.Level < LoggerDiscard {
				h.HandlerEntry(&log.LoggerEntry)
			}
		}
	}
}
```

在`Debug` `Info`等日志输出方法中，
`Debug` 和 `Info` 方法实际上都是调用了 `format` 方法，
传递不同的日志级别（`LoggerDebug` 和 `LoggerInfo`）以及日志内容。

`format` 方法完成以下工作：
- 检查日志级别
- 格式化日志内容
- 处理日志输出
- 管理日志对象池

最后在`handler` 方法中写入调用栈信息和调用日志处理器执行日志操作，
日志处理器中可以将`Level`设置为`LoggerDiscard`结束后续处理，例如丢弃日志。

在 `log.Depth` 属性中：
- 低8位表示调用深度，传递给`GetCallerFuncFile` 获得文件行信息。
- 第9位表示是否记录文件行。
- 第10位表示是否记录调用栈。

### 结构化信息

```go
func (log *loggerStd) WithFields(key []string, value []any) Logger {
	if log.Logger {
		log = log.getLogger()
	}
	log.Keys = append(log.Keys, key...)
	log.Vals = append(log.Vals, value...)
	return log
}

func (log *loggerStd) WithField(key string, value any) Logger {
	if log.Logger {
		log = log.getLogger()
	}
	switch key {
	case "logger":
		val, ok := value.(bool)
		if ok && val {
			log.Logger = true
			return log
		}
	case ParamDepth:
		return log.withFieldDepth(key, value)
	case "time":
		val, ok := value.(time.Time)
		if ok {
			log.Time = val
			return log
		}
	}
	log.Keys = append(log.Keys, key)
	log.Vals = append(log.Vals, value)
	return log
}
```

`WithFields` 方法直接追加结构化的键值对数据，
而 `WithField` 方法会根据 key 值判断是否是特殊字段，并对日志条目进行处理： 
- `logger=true` 将日志条目(`LoggerEntry`)修改成`logger`，条目本身代有部分Fields数据，这样后续日志都会带有这部分Field。
- `depth=int` 修改深度(`depth`)，调整文件行信息的准确性，如果对`Logger`额外进行包装，这样depth获取文件行信息不再准确需要修正。
- `depth=enable|disable|stack` 调整是否记录文件行和调用栈。
- `time=time.Time` 修改日志Time字段，部分日志是先记录时间再输出，这样就需要去修改 time，例如初始化日志和访问日志（结束时输出开始时刻时间）。

## NewLoggerInit

```go
func NewLoggerInit() Logger {
	return NewLogger(&LoggerConfig{
		Handlers: []LoggerHandler{&loggerHandlerInit{
			Entrys: make([]*LoggerEntry, 0, 20),
		}},
		Formatter: "disable",
		HookMeta:  true,
	})
}
```

`NewLoggerInit` 是一个特殊的 `Logger` 配置，用于在 `Logger` 初始化之前记录日志。
此配置仅使用 `loggerHandlerInit` 和 `HookMeta` 统计日志，并且禁用了日志格式化。

```go
func (h *loggerHandlerInit) HandlerEntry(entry *LoggerEntry) {
	h.Lock()
	defer h.Unlock()
	if h.Entrys == nil {
		panic(ErrLoggerInitUnmounted)
	}
	h.Entrys = append(h.Entrys, &LoggerEntry{
		Level:   entry.Level,
		Time:    entry.Time,
		Message: entry.Message,
		Keys:    append([]string{}, entry.Keys...),
		Vals:    append([]any{}, entry.Vals...),
	})
}
```

在 `loggerHandlerInit` 中，`HandlerEntry` 会复制 `LoggerEntry`，并不会执行实际的日志处理。
深复制操作确保在日志池中不会出现数据混乱。

```go
func (h *loggerHandlerInit) Unmount(ctx context.Context) {
	h.Lock()
	defer h.Unlock()
	logger, _ := ctx.Value(ContextKeyLogger).(Logger)
	if logger == nil {
		logger = NewLogger(nil)
	}

	logger = logger.WithField("depth", "disable").WithField("logger", true)
	for _, data := range h.Entrys {
		entry := logger.WithField("time", data.Time).WithFields(data.Keys, data.Vals)
		switch data.Level {
		case LoggerDebug:
			entry.Debug(data.Message)
			...
		}
	}
	h.Entrys = nil
}
```

重点在于`Unmount`方法，在App生命周期管理中，设置新`Logger`后触发`LoggerInit`卸载；
卸载时执行`Unmount`方法获取新`Logger`，将`LoggerInit`保存全部`LoggerEntry`全部输出，
这次输出日志使用的是使用配置创建的新`Logger`。

example:
```go
func main() {
	app := eudore.NewApp()
	app.SetValue(eudore.ContextKeyLogger, eudore.NewLoggerInit())

	app.WithField("depth", "enable").WithField("name", "config").Info("config parse start")
	app.SetValue(eudore.ContextKeyLogger, eudore.NewLogger(&eudore.LoggerConfig{
		Stdout:     true,
		StdColor:   true,
		TimeFormat: "2006",
	}))
	app.WithField("depth", "enable").WithField("name", "config").Info("config parse end")

	app.CancelFunc()
	app.Run()
}
```

ouput:

```log
{"time":"2024","level":"INFO","name":"config","func":"main.main","file":".../loggerInit.go:19","message":"config parse start"}
{"time":"2024","level":"INFO","name":"config","func":"main.main","file":".../loggerInit.go:24","message":"config parse end"}
{"time":"2024","level":"INFO","message":"eudore app context canceled"}
```

默认 `Logger` 和新 `Logger` 的 `Time` 字段格式不同，`NewLoggerInit` 使之前的日志输出都会统一为新 `Logger` 的格式。
输出的日志唯一的区别是日志中显示的文件行号不同。

通过这个`Logger`组件，我们可以让基于配置创建的Logger处理之前的日志，使用完全一样的Logger处理方法。

## NewLoggerNull

```go
func NewLoggerNull() Logger {
	return NewLogger(&LoggerConfig{
		Level:     LoggerDiscard,
		Formatter: "disable",
	})
}
```

`NewLoggerNull` 是一个特殊的 `Logger` 实现，完全不处理日志。
此 `Logger` 用于丢弃所有日志。
例如，当无法获取 `Logger` 时，可以使用 `DefaultLoggerNull` 来避免检查 `nil`。

```go
func NewLoggerWithContext(ctx context.Context) Logger {
	log, ok := ctx.Value(ContextKeyLogger).(Logger)
	if ok {
		return log
	}
	return DefaultLoggerNull
}
```

在应用中，我们可以通过 `NewLoggerWithContext` 获取当前的日志对象，方便全局使用。

# LoggerHandler

在日志系统中，`LoggerHandler` 的作用是处理日志条目并决定其如何输出。

`LoggerHandler` 主要包含两个方法：`HandlerPriority` 和 `HandlerEntry`，
分别用来确定处理优先级和处理日志条目的具体实现。
通过这些处理，我们可以组合多个`LoggerHandler`实现多种功能，如日志格式化、日志过滤、日志统计等。

`LoggerEntry` 结构体保存了日志的基本信息，
像日志级别、时间、消息内容等，同时还维护了一个 `Buffer` 字段， 用来缓存日志的格式化内容。
`Buffer` 字段的作用非常关键，它不仅能提高性能（通过池化和复用），
还与 `Formatter` 和 `Writer` 的分离设计密切相关，使得日志的处理更加灵活高效。

```go
type LoggerHandler interface {
    HandlerPriority() int
    HandlerEntry(entry *LoggerEntry)
}
type LoggerEntry struct {
    Level   LoggerLevel
    Time    time.Time
    Message string
    Keys    []string
    Vals    []any
    Buffer  []byte
}
```

后续内容将介绍各种 `LoggerHandler` 的实现，大致分为`Formatter`、`Hook`、`Writer`三类。

这些`LoggerHandler`可以通过`LoggerConfig`创建，也可以手动创建后传递给`LoggerConfig`。

## Formatter

`Formatter` 实现格式化日志写入`Buffer`。

`LoggerFormat` 默认支持 JSON 和 Text 两种格式，其中 JSON 为默认格式。

```go
func (c *LoggerConfig) getFormatter() []LoggerHandler {
	c.TimeFormat = GetAnyByString(c.TimeFormat,
		DefaultLoggerFormatterFormatTime,
		time.RFC3339,
	)
	c.Formatter = GetAnyByString(c.Formatter,
		DefaultLoggerFormatter,
		"json",
	)

	// formatter
	switch strings.ToLower(c.Formatter) {
	case "json":
		return []LoggerHandler{NewLoggerFormatterJSON(c.TimeFormat)}
	case "text":
		return []LoggerHandler{NewLoggerFormatterText(c.TimeFormat)}
	default:
		return []LoggerHandler{}
	}
}
```

## NewLoggerFormatterJSON / NewLoggerFormatterText

`LoggerConfig` 创建 `Formatter` 时，根据配置和 `DefaultLoggerFormatter` 选择日志格式。

如果使用其他值忽略 `Formatter`，则需要自行实现一个 `Formatter` 来格式化日志并设置合适的优先级，
再通过 `LoggerConfig` 加入。

```go
func (h *loggerFormatterText) HandlerEntry(entry *LoggerEntry) {
	en := &loggerEncoder{
		data: entry.Buffer,
	}
	en.data = entry.Time.AppendFormat(en.data, h.TimeFormat)
	en.data = append(en.data, loggerLevelDefaultBytes[entry.Level]...)
	pos := sliceLastIndex(entry.Keys, "file")
	if pos != -1 {
		if file, ok := entry.Vals[pos].(string); ok {
			en.data = append(en.data, ' ')
			en.formatString(file)
			entry.Keys = entry.Keys[:pos+copy(entry.Keys[pos:], entry.Keys[pos+1:])]
			entry.Vals = entry.Vals[:pos+copy(entry.Vals[pos:], entry.Vals[pos+1:])]
		}
	}
	if entry.Message != "" {
		en.data = append(en.data, ' ')
		en.data = append(en.data, []byte(entry.Message)...)
	}

	for i := range entry.Keys {
		en.data = append(en.data, ' ')
		en.formatString(entry.Keys[i])
		en.data = append(en.data, '=')
		en.formatText(reflect.ValueOf(entry.Vals[i]))
	}
	en.data = append(en.data, '\r', '\n')
	entry.Buffer = en.data
}
```


`例如，FormatterText` 将 `LoggerEntry` 数据写入 `Buffer`，
只有 `any` 类型的 `Vals` 需要额外的格式化函数；
在 JSON 格式中，拼接顺序和 `Vals` 格式方法不同。

默认 JSON 格式化的性能与标准库相当，对于标准 JSON 不支持的类型会输出数据地址。
如果需要可以重新实现 `FormatterJSON` 来更换 JSON 实现，只需替换 `formatJSON` 方法即可。

## Hook

Hook实现自定义日志过滤、修改、统计等功能。

```go
func (c *LoggerConfig) getHooks() []LoggerHandler {
	// hook
	var hooks []LoggerHandler
	if len(c.HookFilter) > 0 {
		hooks = append(hooks, NewLoggerHookFilter(c.HookFilter))
	}
	if c.HookMeta && c.AsyncSize < 1 {
		hooks = append(hooks, NewLoggerHookMeta())
	}
	if c.HookFatal {
		hooks = append(hooks, NewLoggerHookFatal(nil))
	}
	return hooks
}
```

## NewLoggerHookFatal

通常在一般日志库的 `Logger.Fatal` 会调用`os.Exit` 或 `panic`方法结束应用。

但是在`eudore.Logger`中，多数`error`可以正常返回并处理，因此默认情况下会关闭该行为。
可以设置 `LoggerConfig.HookFatal = true`或在 `init` 函数中通过修改 `DefaultLoggerHookFatal` 来启用此功能。

```go
func (h *loggerHookFatal) HandlerEntry(entry *LoggerEntry) {
	if entry.Level == LoggerFatal {
		if h.Callback == nil {
			panic(entry.Message) // 如果没有回调，直接 panic
		}
		h.Callback(entry) // 否则调用回调处理
	}
}
func (h *loggerHookFatal) Mount(ctx context.Context) {
	if h.Callback == nil {
		cancel, ok := ctx.Value(ContextKeyAppCancel).(context.CancelFunc)
		if ok {
			h.Callback = func(_ *LoggerEntry) {
				cancel()
			}
		}
	}
}
```

在 `Mount` 方法中，会尝试从 `context.Context` 获取 `ContextKeyAppCancel`，并将其用作关闭应用的回调函数。

此外，你也可以在手动创建 `NewLoggerHookFatal` 时，直接传递自定义的回调函数。

## NewLoggerHookFilter

`NewLoggerHookFilter` 基于 `FuncCreator` 动态规则创建修改或校验函数，实现日志的修改或过滤功能。
由于其复杂性，目前处于不稳定的情况，因此不做介绍。

## NewLoggerHookMeta

`NewLoggerHookMeta` 实现了统计日志数量和大小的功能，可以通过 `Logger` 获取其 `Metadata` 来获取相关统计数据。

在使用 `middleware.NewMetadataFunc` 或 `Prometheus` 监控时，可以启用此 `Hook` 来收集日志数据。

> [!WARNING]
> 如果通过 `LoggerConfig` 启用 `NewLoggerWriterAsync`，则不会创建 `NewLoggerHookMeta`，因为 `WriterAsync` 会自带 `NewLoggerHookMeta` 的内容，避免重复启用并禁用。

```go
if c.HookMeta && c.AsyncSize < 1 {
	hooks = append(hooks, NewLoggerHookMeta())
}

func (h *loggerHookMeta) HandlerEntry(entry *LoggerEntry) {
	atomic.AddUint64(&h.Size, uint64(len(entry.Buffer))) // 累加日志大小
	atomic.AddUint64(&h.Count[entry.Level], 1) // 累加不同级别的日志计数
}

func (h *loggerHookMeta) Metadata() any {
	return MetadataLogger{
		Health:     true,
		Name:       "eudore.loggerStd",
		Count:      h.Count,
		Size:       h.Size,
		SizeFormat: formatSize(int64(h.Size)), // 格式化日志大小
	}
}
```

example:
```go
func main() {
	app := eudore.NewApp()
	app.SetValue(eudore.ContextKeyLogger, eudore.NewLogger(&eudore.LoggerConfig{
		Stdout:   true,
		StdColor: true,
		HookMeta: true,
	}))
	app.WithField("name", "config").Info("config parse end")
	meta, ok := app.Logger.(interface{ Metadata() any }).Metadata().(eudore.MetadataLogger)
	if ok {
		app.WithField("meta", meta).Info()
	}

	app.CancelFunc()
	app.Run()
}
```

ouput:

```log
{"time":"2024-11-28 18:43:35.050","level":"INFO","name":"config","message":"config parse end"}
{"time":"2024-11-28 18:43:35.050","level":"INFO","meta":{"health":true,"name":"eudore.loggerStd","count":[0,1,0,0,0,0],"size":96,"sizeFormat":"96 B"}}
{"time":"2024-11-28 18:43:35.050","level":"INFO","message":"eudore app context canceled"}
```
 
## Writer

`Writer` 负责日志的输出，默认提供标准流输出（`Stdout`）和文件输出（`File`），但不提供远程日志功能。

```go
func (c *LoggerConfig) getWriters() []LoggerHandler {
	c.Stdout = c.Stdout && DefaultLoggerWriterStdout
	c.StdColor = c.StdColor && DefaultLoggerWriterStdoutColor
	c.Path = strings.TrimSpace(c.Path)
	// writer-stdout
	var writers []LoggerHandler
	if c.Stdout {
		writers = append(writers, NewLoggerWriterStdout(c.StdColor))
	}
	// writer-rotate
	if c.Path != "" {
		var hook []func(string, string)
		if c.Link != "" {
			hook = append(hook, hookFileLink(c.Link))
		}
		if c.MaxAge > 0 || c.MaxCount > 1 {
			hook = append(hook, hookFileRecycle(c.MaxAge, c.MaxCount))
		}
		h, err := NewLoggerWriterRotate(c.Path, c.MaxSize, hook...)
		if err != nil {
			panic(err)
		}
		writers = append(writers, h)
	}
	if c.AsyncSize > 0 && writers != nil {
		sort.Slice(writers, func(i, j int) bool {
			return writers[i].HandlerPriority() < writers[j].HandlerPriority()
		})
		if c.AsyncTimeout == 0 {
			c.AsyncTimeout = time.Second
		}
		return []LoggerHandler{NewLoggerWriterAsync(writers,
			c.AsyncSize, DefaultLoggerEntryBufferLength, c.AsyncTimeout,
		)}
	}
	return writers
}
```

在 `LoggerConfig` 创建 `LoggerHandler` 时，首先会初始化标准流和文件写入的 `Writer`。
如果启用了异步日志（`Async`），则将这两个 `Writer` 放入 `WriterAsync` 中，由异步机制处理日志输出。

## NewLoggerWriterAsync

`WriterAsync` 实现了日志的异步输出,主要用于:

1. 提升性能 - 避免日志 IO 阻塞主业务逻辑
2. 保护系统 - 当日志写入出现问题时,通过超时机制避免完全阻塞

关键特性:
- 使用 chan 实现异步队列
- 支持两次写入尝试,避免日志丢失
- 超时保护机制,避免完全阻塞
- 统计丢弃的日志数量
- 支持优雅关闭

使用建议:
- 对性能要求高的场景建议开启
- AsyncSize 建议设置合理的缓冲区大小
- AsyncTimeout 建议设置适当的超时时间

```go
func (w *loggerWriterAsync) HandlerEntry(entry *LoggerEntry) {
	buf := w.pool.Get().(*[]byte)
	log := &LoggerEntry{
		Level:  entry.Level,
		Buffer: append((*buf)[:0], entry.Buffer...),
	}

	// 尝试写入
	select {
	case w.async <- log:
		return
	default:
	}

	// 如果队列已满，再次尝试写入，超时则丢弃日志并统计
	select {
	case w.async <- log:
	case <-time.After(w.timeout):
		atomic.AddUint64(&w.loggerHookMeta.Count[LoggerDiscard], 1)
		w.pool.Put(buf)
	}
}
func (w *loggerWriterAsync) Mount(ctx context.Context) {
	go func() {
		for {
			select {
			case log := <-w.async:
				for _, h := range w.Handlers {
					h.HandlerEntry(log)
				}
				w.pool.Put(&log.Buffer)
			case <-w.done:
				return
			}
		}
	}()
	for _, h := range w.Handlers {
		anyMount(ctx, h)
	}
}
```

在异步写入过程中，`LoggerEntry` 会被复制部分以保证数据不会被复用和修改，如果需要复制其他数据，请复制并修改这个 `LoggerHandler`。

通过 `chan` 实现两次写入尝试，若第一次无法写入，则等待超时再尝试一次。
如果超时日志会丢弃，并由 `HookMeta` 统计丢失的日志条数。

如果 `Writer` 阻塞，可能会导致正常逻辑的阻塞。
启用 `WriterAsync` 后，若 `chan` 缓冲区已满，正常逻辑会被暂时阻塞，直到 `chan` 有空余空间；
阻塞超时后会丢弃日志，避免完全锁死应用。

## NewLoggerWriterStdout

`WriterStdout` 实现了日志输出到标准输出流（`os.Stdout`）。
如果启用彩色输出，日志级别会以彩色显示。

```go
func NewLoggerWriterStdout(color bool) LoggerHandler {
	if color {
		return &loggerWriterStdoutColor{}
	}
	return &loggerWriterStdout{}
}
```

根据是否启用了彩色输出，选择不同的日志输出方式。
通常情况下，会启用彩色日志输出。
`WriterStdout` 负责将日志输出到标准输出，
而 `WriterStdoutColor` 在输出日志时会为日志级别加上颜色。

```go
func (w *loggerWriterStdoutColor) HandlerEntry(entry *LoggerEntry) {
	// 查找日志级别在前64个字符中的位置
	pos := bytes.Index(entry.Buffer[:64], loggerLevelDefaultBytes[entry.Level])
	w.Lock()
	if pos != -1 {
		// 输出日志：前部分 + 彩色级别 + 后部分
		_, _ = os.Stdout.Write(entry.Buffer[:pos])
		_, _ = os.Stdout.Write(loggerLevelColorBytes[entry.Level])
		_, _ = os.Stdout.Write(
			entry.Buffer[pos+loggerLevelDefaultLen[entry.Level]:],
		)
	} else {
		// 如果没有找到级别信息，直接输出日志
		os.Stdout.Write(entry.Buffer)
	}
	w.Unlock()
}
```

`WriterStdoutColor` 会根据日志级别的位置插入对应的彩色输出。
`Formatter` 和 `Writer` 是分离的，因此输出的日志内容在 `Buffer` 不会直接携带颜色，
可以直接将日志写入到文件或其他地方。

在某些场景下，如果程序在**后台运行或终端不支持标准输出流**，`Stdout` 输出会被禁用。
例如，使用 `daemon` 包时后台启动的程序，设置了 `EnvEudoreDaemonEnable` 环境变量，
`LoggerConfig.getWriters` 会禁用标准流输出。

如果**终端不支持彩色输出**，`DefaultLoggerWriterStdoutColor` 会被设置为 false。
例如，Windows 终端就不支持彩色输出。
通过 `DefaultLoggerWriterStdoutColor = os.Getenv("TERM") != ""` 判断。

windows终端和通过下面代码启用彩色模式：

```golang
// https://github.com/fatih/color/blob/main/color_windows.go
package color

import (
	"os"

	"golang.org/x/sys/windows"
)

func init() {
	// Opt-in for ansi color support for current process.
	// https://learn.microsoft.com/en-us/windows/console/console-virtual-terminal-sequences#output-sequences
	var outMode uint32
	out := windows.Handle(os.Stdout.Fd())
	if err := windows.GetConsoleMode(out, &outMode); err != nil {
		return
	}
	outMode |= windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	_ = windows.SetConsoleMode(out, outMode)
}
```

然后将 `DefaultLoggerWriterStdoutColor` 设置 `true` 启用。

## NewLoggerWriterFile / NewLoggerWriterRotate

`WriterFile` 和 `WriterRotate` 都用于将日志写入到文件，区别在于是否启用了日志滚动功能。

如果**文件大小超过限制**，或文件**路径中包含日期关键字**，会使用 `WriterRotate` 自动滚动日志。  
日期关键字包括："hh", "dd", "mm", "yyyy"，使用全局变量 `DefaultLoggerWriterRotateDataKeys` 定义。

```go
func NewLoggerWriterRotate(name string, maxsize uint64, hooks ...func(string, string)) (LoggerHandler, error) {
	if maxsize == 0 && getNextTime(name).Unix() == roatteMaxTime {
		return NewLoggerWriterFile(name)
	}
	if maxsize == 0 {
		maxsize = roatteMaxSize
	}
	h := &loggerWriterRotate{
		name:      name,
		maxSize:   maxsize,
		nextIndex: getNextIndex(name, maxsize),
		nextTime:  getNextTime(name),
		openhooks: hooks,
	}
	h.pattern = h.getFilePattern()
	return h, h.rotateFile()
}
```

在日志滚动时，支持传入 `hooks` 参数，用于在每次滚动时执行特定操作，如创建软连接、扫描、压缩文件和清理旧日志文件等。
