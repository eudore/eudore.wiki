# Logger

The `Logger` interface implements structured logging output.
The main code is defined in [logger.go](https://github.com/eudore/eudore/blob/master/logger.go#L27-L58)
[loggerformatter.go](https://github.com/eudore/eudore/blob/master/loggerformatter.go)
and [loggerhandler.go](https://github.com/eudore/eudore/blob/master/loggerhandler.go).

Built-in features:
- Five levels of formatted log output
- Structured logging support
- File and line information support
- Logging during program initialization
- Custom log handler hooks
- Ordered log output in JSON/Text format
- Fatal log level can stop the application
- Statistical information recording
- Log filtering based on expressions
- Asynchronous log write timeout
- Standard output stream with color level display
- Log file output
- Log file rotation
- Log file symlink support
- Log file cleanup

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

The **Logger** interface, in addition to providing five levels of formatted log output, also includes the following methods and components:

- `WithField` and `WithFields`  
  Support structured logging, making it easier to add contextual data to log entries for improved readability and traceability.

- `SetLevel` and `GetLevel`  
  Manage the log level, allowing flexible control over what logs are output. This is useful for adjusting log verbosity across different environments.

- **LoggerEntry**  
  A struct that holds basic log information, such as log level, timestamp, and message content.

- **LoggerHandler**  
  Used to implement custom log handling logic.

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

The `NewLogger` function creates a new `Logger` instance by accepting a `LoggerConfig` configuration object.  
The process includes:
- **Configuring defaults**: If no configuration is provided, default values are used.
- **Initializing log handlers (`LoggerHandler`)**: Suitable handlers are created based on the configuration.
- **Creating a log pool (`sync.Pool`)**: This improves performance by avoiding frequent creation and destruction of log objects.
- **Setting log depth (`Depth`)**: Determines the depth of the call stack in the log.
- **Returning the initialized `loggerStd` instance**.

> [!TIP]
> The `getHandlers` function includes three types: Formatter, Hook, and Writer, and sorts them by their `HandlerPriority()` in ascending order.

### Log Output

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
	// Simplified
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

In the `Debug` and `Info` methods, the `format` method is called with different log levels (`LoggerDebug` and `LoggerInfo`), and the log message content.

The `format` method performs the following tasks:
- **Check the log level**: Ensures the log level is appropriate.
- **Format the log content**: Converts log arguments into a formatted message.
- **Handle the log output**: Manages the log writing process.
- **Manage the log object pool**: Puts the log object back into the pool for reuse.

Finally, in the `handler` method, the call stack information and log handler are used to process and output the log entry. Log handlers can discard logs by setting the `Level` to `LoggerDiscard`.

In the `log.Depth` property:
- The lower 8 bits represent the call depth, which is passed to `GetCallerFuncFile` to obtain file and line information.
- The 9th bit indicates whether to record file lines.
- The 10th bit indicates whether to record the call stack.

### Structured Information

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

The `WithFields` method directly appends structured key-value pairs to the log entry.
The `WithField` method, however, interprets certain special keys and modifies the log entry accordingly:

- `logger=true`: Changes the log entry (`LoggerEntry`) type to `logger`. The entry itself includes some predefined `Fields`, which will be attached to all subsequent log outputs.
- `depth=int`: Adjusts the call depth (`depth`) used to determine file and line information. This is necessary when the `Logger` is wrapped, and the default depth no longer reflects the correct source location.
- `depth=enable|disable|stack`: Controls whether to include file, line, and stack trace information in the log.
- `time=time.Time`: Overrides the timestamp of the log entry. This is useful when logs are timestamped at the beginning of a process but output later—for example, during initialization or at the end of a request to show its start time.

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

`NewLoggerInit` is a special `Logger` configuration used to log entries before the `Logger` is fully initialized. This configuration uses `loggerHandlerInit` and `HookMeta` for log statistics and disables log formatting.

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

In `loggerHandlerInit`, the `HandlerEntry` method copies the `LoggerEntry` but does not execute actual log processing. This deep copy ensures that no data corruption occurs in the log pool.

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

The key part is the `Unmount` method. During the application's lifecycle, when a new `Logger` is set, it triggers the unmount of `LoggerInit`. During this unmount, `Unmount` is executed to fetch the new `Logger` and flush all saved `LoggerEntry` entries. These entries are logged using the newly configured logger.

Example:
```go
func main() {
	app := eudore.NewApp()
	app.SetValue(eudore.ContextKeyLogger, eudore.NewLoggerInit())

	app.WithField("depth", "enable").WithField("name", "config").Info("config parse start")
	app.SetValue(eudore.ContextKeyLogger, eudore.NewLogger(&eudore.LoggerConfig{
		Stdout:     true,
		TimeFormat: "2006",
	}))
	app.WithField("depth", "enable").WithField("name", "config").Info("config parse end")

	app.CancelFunc()
	app.Run()
}
```

output:

```log
{"time":"2024","level":"INFO","name":"config","func":"main.main","file":".../loggerInit.go:19","message":"config parse start"}
{"time":"2024","level":"INFO","name":"config","func":"main.main","file":".../loggerInit.go:24","message":"config parse end"}
{"time":"2024","level":"INFO","message":"eudore app context canceled"}
```

The `Time` field format of the default `Logger` and the new `Logger` is different. `NewLoggerInit` makes all previous log outputs unified to the format of the new `Logger`.
The only difference in the output logs is the file line number displayed in the log.

Through this `Logger` component, we can let the Logger created based on the configuration process the previous logs, using exactly the same Logger processing method.

## NewLoggerNull

```go
func NewLoggerNull() Logger {
	return NewLogger(&LoggerConfig{
		Level:     LoggerDiscard,
		Formatter: "disable",
	})
}
```

`NewLoggerNull` is a special `Logger` implementation that completely discards logs. This `Logger` is used to discard all log entries. For example, when it’s not possible to retrieve a logger, you can use `DefaultLoggerNull` to avoid checking for `nil`.

```go
func NewLoggerWithContext(ctx context.Context) Logger {
	log, ok := ctx.Value(ContextKeyLogger).(Logger)
	if ok {
		return log
	}
	return DefaultLoggerNull
}
```

In the application, you can use `NewLoggerWithContext` to retrieve the current logger object, making it easier to use globally.

# LoggerHandler

In the logging system, `LoggerHandler` is responsible for processing log entries and deciding how to output them.

`LoggerHandler` mainly contains two methods: `HandlerPriority` and `HandlerEntry`, which are used to determine processing priority and handle the actual log entry. By combining multiple `LoggerHandler` implementations, you can achieve various functionalities such as log formatting, filtering, and statistics.

The `LoggerEntry` structure holds the basic information of the log, such as log level, time, message, and additional fields. It also maintains a `Buffer` field to cache the formatted log content. The `Buffer` field is crucial for performance (through pooling and reuse) and closely integrates with the separation of `Formatter` and `Writer`, making log processing more flexible and efficient.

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

Subsequent sections will discuss various `LoggerHandler` implementations, which are generally divided into `Formatter`, `Hook`, and `Writer` types.

These `LoggerHandler` instances can be created via `LoggerConfig`, or you can manually create them and pass them to `LoggerConfig`.

## Formatter

`Formatter` implements log formatting and writes the formatted content to the `Buffer`.

`LoggerFormat` supports two default formats: JSON and Text, with JSON being the default.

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

When creating a `LoggerConfig`, it selects the log format based on the configuration and `DefaultLoggerFormatter`.

If another value is used and the `Formatter` is ignored, you must implement a custom `Formatter` to format the log and set the appropriate priority before adding it to the `LoggerConfig`.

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

For `FormatterText`, the `LoggerEntry` data is written to the `Buffer`. Only `any` type `Vals` require additional formatting functions. In the JSON format, the concatenation order and format methods for `Vals` differ.

The default JSON formatting performance is comparable to the standard library, and for types unsupported by standard JSON, the data address will be output. If you need to implement a custom `FormatterJSON` for different JSON implementations, you can modify the `formatJSON` method.

## Hook

`Hook` enables custom log filtering, modification, and statistics functionality.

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

Normally, the `Logger.Fatal` method will call `os.Exit` or `panic` to stop the application. However, in `eudore.Logger`, most `error` cases can return and be handled normally, so this behavior is disabled by default. You can enable this functionality in the `init` function by modifying `DefaultLoggerHookFatal`.

```go
func (h *loggerHookFatal) HandlerEntry(entry *LoggerEntry) {
	if entry.Level == LoggerFatal {
		if h.Callback == nil {
			panic(entry.Message) // Panic if no callback is provided
		}
		h.Callback(entry) // Call the callback handler
	}
}
func (h *loggerHookFatal) Mount(ctx context.Context) {
	if h.Callback == nil {
		cancel, ok := ctx.Value(ContextKeyAppCancel).(context.CancelFunc)
		if ok {
			h

.Callback = func(_ *LoggerEntry) {
				cancel()
			}
		}
	}
}
```

In the `Mount` method, it tries to fetch `ContextKeyAppCancel` from the `context.Context` and uses it as a callback to stop the application.

Additionally, you can pass a custom callback function directly when manually creating `NewLoggerHookFatal`.

## NewLoggerHookFilter

`NewLoggerHookFilter` 基于 `FuncCreator` 动态规则创建修改或校验函数，实现日志的修改或过滤功能。
由于其复杂性，目前处于不稳定的情况，因此不做介绍。

## NewLoggerHookMeta

`NewLoggerHookMeta` implements functionality for tracking the number and size of log entries.
You can retrieve its statistics via the `Metadata` method on the `Logger`.

This hook can be enabled to collect logging data when using `middleware.NewMetadataFunc` or integrating with `Prometheus` monitoring.

> [!WARNING]
> If `NewLoggerWriterAsync` is enabled via `LoggerConfig`, it will not create `NewLoggerHookMeta` because `WriterAsync` includes the contents of `NewLoggerHookMeta`, avoiding redundancy.

```go
	if c.HookMeta && c.AsyncSize < 1 {
		hooks = append(hooks, NewLoggerHookMeta())
	}

func (h *loggerHookMeta) HandlerEntry(entry *LoggerEntry) {
	atomic.AddUint64(&h.Size, uint64(len(entry.Buffer))) // Add log size
	atomic.AddUint64(&h.Count[entry.Level], 1) // Add log count for each level
}

func (h *loggerHookMeta) Metadata() any {
	return MetadataLogger{
		Health:     true,
		Name:       "eudore.loggerStd",
		Count:      h.Count,
		Size:       h.Size,
		SizeFormat: formatSize(int64(h.Size)), // Format log size
	}
}
```

Example:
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

output:

```log
{"time":"2024-11-28 18:43:35.050","level":"INFO","name":"config","message":"config parse end"}
{"time":"2024-11-28 18:43:35.050","level":"INFO","meta":{"health":true,"name":"eudore.loggerStd","count":[0,1,0,0,0,0],"size":96,"sizeFormat":"96 B"}}
{"time":"2024-11-28 18:43:35.050","level":"INFO","message":"eudore app context canceled"}
```

## Writer

The `Writer` is responsible for log output, providing standard stream output (`Stdout`) and file output (`File`), but does not support remote logging.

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

When creating `LoggerHandler` in `LoggerConfig`, it first initializes standard stream and file writers. If asynchronous logging (`Async`) is enabled, both writers are placed inside `WriterAsync` to handle log output asynchronously.

## NewLoggerWriterAsync

TODO

`WriterAsync` implements asynchronous logging output. When asynchronous logging is enabled, logs are queued via `chan` and written by the specified `Writer`.

```go
func (w *loggerWriterAsync) HandlerEntry(entry *LoggerEntry) {
	buf := w.pool.Get().(*[]byte)
	log := &LoggerEntry{
		Level:  entry.Level,
		Buffer: append((*buf)[:0], entry.Buffer...),
	}

	// Try to write
	select {
	case w.async <- log:
		return
	default:
	}

	// If the queue is full, retry to write. If timeout, discard the log and count it.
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

During asynchronous logging, `LoggerEntry` is copied to ensure data is not reused or modified. The logs are first attempted to be written to the queue; if the queue is full, the log is retried. If the retry times out, the log is discarded and counted.

## NewLoggerWriterStdout

`WriterStdout` implements logging to the standard output stream (`os.Stdout`). If colored output is enabled, the log level will be displayed in color.

```go
func NewLoggerWriterStdout(color bool) LoggerHandler {
	if color {
		return &loggerWriterStdoutColor{}
	}
	return &loggerWriterStdout{}
}
```

The logging method is selected based on whether colored output is enabled. Typically, colored log output is enabled. `WriterStdout` is responsible for outputting logs to standard output, while `WriterStdoutColor` will add color to the log level when outputting logs.

```go
func (w *loggerWriterStdoutColor) HandlerEntry(entry *LoggerEntry) {
	// Find the position of the log level in the first 64 characters
	pos := bytes.Index(entry.Buffer[:64], loggerLevelDefaultBytes[entry.Level])
	w.Lock()
	if pos != -1 {
		// Output log: prefix + colored level + suffix
		_, _ = os.Stdout.Write(entry.Buffer[:pos])
		_, _ = os.Stdout.Write(loggerLevelColorBytes[entry.Level])
		_, _ = os.Stdout.Write(
			entry.Buffer[pos+loggerLevelDefaultLen[entry.Level]:],
		)
	} else {
		// If level info is not found, output the log directly
		os.Stdout.Write(entry.Buffer)
	}
	w.Unlock()
}
```

`WriterStdoutColor` inserts the corresponding color output based on the log level’s position. Since the `Formatter` and `Writer` are separated, the log content in the `Buffer` will not carry color. It can be directly written to files or other destinations.

In some cases, when the program runs in the background and the terminal does not support colored output, `Stdout` output will be disabled. For example, when using the `daemon` package and setting the `EnvEudoreDaemonEnable` environment variable, `LoggerConfig.getWriters` will disable the standard stream output.

If the terminal does not support colored output, `DefaultLoggerWriterStdoutColor` will be set to `false`. For example, Windows terminals do not support colored output, and this is checked using `DefaultLoggerWriterStdoutColor = os.Getenv("TERM") != ""`.

To enable colored output on Windows terminals, you can use the following code:

```golang
// https://github.com/fatih/color/blob/main/color_windows.go
package color

import (
	"os"

	"golang.org/x/sys/windows"
)

func init() {
	// Opt-in for ANSI color support for the current process.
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

Then set `DefaultLoggerWriterStdoutColor` to `true` to enable it.

## NewLoggerWriterFile / NewLoggerWriterRotate

`WriterFile` and `WriterRotate` are both used to write logs to files, with the difference being whether log rotation is enabled.

If the file size exceeds the limit, or if the file path contains date placeholders, the logs will automatically rotate. The date placeholders include: `"hh"`, `"dd"`, `"mm"`, `"yyyy"`, which are defined by the global variable `DefaultLoggerWriterRotateDataKeys`.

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

When log rotation occurs, the `hooks` parameter is supported, allowing specific operations to be performed during each rotation, such as creating symlinks, scanning, and cleaning up old log files, etc.
