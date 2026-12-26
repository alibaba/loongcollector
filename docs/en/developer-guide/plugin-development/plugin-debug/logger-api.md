# Logger interface

Go plugins use [`pkg/logger`](https://github.com/alibaba/loongcollector/blob/main/pkg/logger/logger.go) for diagnostics. `Debug` and `Info` accept key-value pairs. Methods ending in `f` take a format string and arguments. `Warning` and `Error` also require an alarm type implementing `selfmonitor.TypedAlarmType`. Use one of the [defined constants](https://github.com/alibaba/loongcollector/blob/main/pkg/selfmonitor/alarm_type.go).

```go
func Debug(ctx context.Context, kvPairs ...interface{})
func Debugf(ctx context.Context, format string, params ...interface{})
func Info(ctx context.Context, kvPairs ...interface{})
func Infof(ctx context.Context, format string, params ...interface{})
func Warning(ctx context.Context, alarmType selfmonitor.TypedAlarmType, kvPairs ...interface{})
func Warningf(ctx context.Context, alarmType selfmonitor.TypedAlarmType, format string, params ...interface{})
func Error(ctx context.Context, alarmType selfmonitor.TypedAlarmType, kvPairs ...interface{})
func Errorf(ctx context.Context, alarmType selfmonitor.TypedAlarmType, format string, params ...interface{})
```

## Log collection configuration metadata

Save the `pipeline.Context` in the plugin's `Init` method. Pass its `GetRuntimeContext()` when logging to identify the pipeline. `Warning` and `Error` also record internal alarms. Avoid logging passwords, keys, complete request headers, or raw logs containing sensitive data.

```go
package example

import (
    "github.com/alibaba/ilogtail/pkg/logger"
    "github.com/alibaba/ilogtail/pkg/pipeline"
    "github.com/alibaba/ilogtail/pkg/selfmonitor"
)

func report(ctx pipeline.Context, count int) {
    runtimeCtx := ctx.GetRuntimeContext()
    logger.Debug(runtimeCtx, "count", count)
    if count == 0 {
        logger.Warningf(runtimeCtx, selfmonitor.InputCollectAlarm, "received %d records", count)
    }
}
```

## Use the logger in tests

### Basic usage

Call `logger.InitTestLogger()` in an isolated test process. By default, test logging is synchronous at Info level with console output. Initialization runs once. Later calls in the same process leave earlier options in place.

### Customize the logger

Pass [configuration options](https://github.com/alibaba/loongcollector/blob/main/pkg/logger/option.go) on the first call to `InitTestLogger`. For example, `logger.InitTestLogger(logger.OptionDebugLevel, logger.OptionOffConsole)` enables Debug logging and disables console output. For asynchronous logging, call `logger.Flush()` before making assertions.

### Read log records

With the in-memory receiver enabled, `ReadMemoryLog` numbers lines starting at 1 and returns the log content and read result. The receiver keeps the most recent 1,000 entries and is shared across the process. Avoid parallel tests that clear each other's logs. This example uses a separate test package and generates a test logging configuration in a temporary directory.

```go
package example

import (
    "context"
    "strings"
    "testing"

    "github.com/alibaba/ilogtail/pkg/logger"
)

func TestMemoryLog(t *testing.T) {
    t.Chdir(t.TempDir())
    logger.InitTestLogger(logger.OptionOpenMemoryReceiver, logger.OptionSyncLogger)
    logger.ClearMemoryLog()
    logger.Info(context.Background(), "source", "demo")
    line, ok := logger.ReadMemoryLog(1)
    if !ok || !strings.Contains(line, "source:demo") {
        t.Fatalf("unexpected log entry: %q", line)
    }
}
```

## Control logging at startup

### Adjust the log level

In a full collector deployment, Go plugins load logging settings from `conf/plugin_logger.xml` by default. For temporary diagnostics, set `LOGTAIL_LOG_LEVEL` before startup. The Go logger replaces the `minlevel` value while reading its configuration.

```bash
LOGTAIL_LOG_LEVEL=debug ./loongcollector
```

This command sets the variable for a single run. After debugging, stop the test process and restart it as usual. The Go test flags `logger-level`, `logger-console`, and `logger-retain` are unavailable as main executable startup options.

### Enable console output

Production settings disable Go diagnostic output on the console by default. To inspect it temporarily, back up `conf/plugin_logger.xml`, add `<console/>` inside the existing `<outputs>`, and keep the other outputs and formatting settings. Restart the test instance, then restore the backup when finished. To print collected events, use [`flusher_stdout`](../../../plugins/flusher/extended/flusher-stdout.md).
