# Logger 接口

Go 插件使用 [`pkg/logger`](https://github.com/alibaba/loongcollector/blob/main/pkg/logger/logger.go) 记录诊断日志。`Debug` 和 `Info` 接收键值对，带 `f` 后缀的方法接收格式串和参数。`Warning` 和 `Error` 还需要实现 `selfmonitor.TypedAlarmType` 的告警类型，可使用[已定义的常量](https://github.com/alibaba/loongcollector/blob/main/pkg/selfmonitor/alarm_type.go)。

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

## 打印采集配置元信息

在插件 `Init` 中保存 `pipeline.Context`。记录日志时传入它的 `GetRuntimeContext()`，便于定位采集配置。`Warning` 和 `Error` 还会记录对应的自监控告警。避免打印口令、密钥、完整请求头或原始敏感日志。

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

## 测试中使用 Logger

### 一般用法

在独立的测试进程中调用 `logger.InitTestLogger()`。测试默认使用同步写入、Info 级别和控制台输出。初始化只执行一次，同一进程内多次调用不会重置之前的选项。

### 高级用法：自定义 Logger

在第一次调用 `InitTestLogger` 时传入[配置选项](https://github.com/alibaba/loongcollector/blob/main/pkg/logger/option.go)。例如，`logger.InitTestLogger(logger.OptionDebugLevel, logger.OptionOffConsole)` 会启用 Debug 级别并关闭控制台输出。使用异步输出时，在断言之前调用 `logger.Flush()`。

### 高级用法：读取日志内容

启用内存接收器后，`ReadMemoryLog` 从第 1 行开始编号，返回日志内容和读取结果。接收器只保留最近 1000 条记录。它由进程共享，避免并行测试相互清空日志。以下示例使用独立测试包，在临时目录中生成测试日志配置。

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

## 启动时控制日志行为

### 调整日志级别

使用完整采集器时，Go 插件默认从 `conf/plugin_logger.xml` 加载日志配置。临时调试可在启动前设置 `LOGTAIL_LOG_LEVEL`。Go 日志模块读取配置时会替换其中的 `minlevel` 值。

```bash
LOGTAIL_LOG_LEVEL=debug ./loongcollector
```

此命令只为本次运行设置环境变量。调试完成后停止测试进程，以原方式启动。不要把 Go 测试程序的 `logger-level`、`logger-console` 和 `logger-retain` 当作主程序的启动选项。

### 是否开启控制台打印

生产配置默认关闭 Go 诊断日志的控制台输出。需要临时查看时，备份 `conf/plugin_logger.xml`，在已有的 `<outputs>` 内添加 `<console/>`，保留其他输出和格式配置，重启测试实例。验证后恢复备份。采集事件的控制台输出使用 [`flusher_stdout`](../../../plugins/flusher/extended/flusher-stdout.md)。
