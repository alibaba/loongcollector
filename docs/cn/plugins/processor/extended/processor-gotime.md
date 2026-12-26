# Gotime

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件以 Go 时间格式解析时间字段，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.7.1 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| - | - | - | - |
| Type | string | 是 | 固定为 `processor_gotime`。 |
| SourceKey | string | 是 | 原始字段名。 |
| SourceFormat | string | 是 | Go 时间布局，或用 `seconds`、`milliseconds`、`microseconds` 和 `nanoseconds` 之一分别解析秒、毫秒、微秒和纳秒的十进制整数时间戳。 |
| SourceLocation | int | 否 | 源时区相对 UTC 的整数小时偏移。省略时使用进程本地时区，`0` 表示 UTC。解析整数时间戳时忽略此参数。 |
| DestKey | string | 是 | 输出时间字符串的字段名。要保留原值时请使用与 `SourceKey` 不同的名称。 |
| DestFormat | string | 是 | 格式化输出使用的 Go 时间布局。请勿把输入的 `milliseconds` 等单位名称用作输出布局。 |
| DestLocation | int | 否 | 输出时区相对 UTC 的整数小时偏移。省略时使用进程本地时区。例如 `8` 表示 UTC+8。 |
| SetTime | bool | 否 | 默认 `true`，将解析结果设为事件时间。设为 `false` 时只生成目标字段。 |
| KeepSource | bool | 否 | 默认 `true`，保留源字段。 |
| NoKeyError | bool | 否 | 找不到源字段时是否告警，默认 `true`。 |
| AlarmIfFail | bool | 否 | 建议保留默认值 `true`，解析失败时告警并停止处理该事件的时间。设为 `false` 时解析错误不会中止后续操作，可能写入错误时间、生成目标字段或删除源字段。 |

`global.EnableTimestampNanosecond` 控制事件时间是否保留亚秒部分，默认 `false`。配置方法见[采集配置](../../../configuration/collection-config.md)。

[Go 时间布局](https://pkg.go.dev/time#Layout)用参考时间表示日期和时间各部分，例如 `2006-01-02 15:04:05`。下方代码中的常量展示不同布局，配置时填写引号内的布局字符串。

```go
const (
 ANSIC       = "Mon Jan _2 15:04:05 2006"
 UnixDate    = "Mon Jan _2 15:04:05 MST 2006"
 RubyDate    = "Mon Jan 02 15:04:05 -0700 2006"
 RFC822      = "02 Jan 06 15:04 MST"
 RFC822Z     = "02 Jan 06 15:04 -0700" // RFC822 with numeric zone
 RFC850      = "Monday, 02-Jan-06 15:04:05 MST"
 RFC1123     = "Mon, 02 Jan 2006 15:04:05 MST"
 RFC1123Z    = "Mon, 02 Jan 2006 15:04:05 -0700" // RFC1123 with numeric zone
 RFC3339     = "2006-01-02T15:04:05Z07:00"
 RFC3339Nano = "2006-01-02T15:04:05.999999999Z07:00"
 Kitchen     = "3:04PM"
 // Handy time stamps.
 Stamp      = "Jan _2 15:04:05"
 StampMilli = "Jan _2 15:04:05.000"
 StampMicro = "Jan _2 15:04:05.000000"
 StampNano  = "Jan _2 15:04:05.000000000"
 DateTime   = "2006-01-02 15:04:05"
 DateOnly   = "2006-01-02"
 TimeOnly   = "15:04:05"
)
```

## 样例

采集 `/home/test-log/` 目录下的 `simple.log` 文件，根据指定的配置选项提取日志信息。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/simple.log
processors:
  - Type: processor_gotime
    SourceKey: "content"
    SourceFormat: "2006-01-02 15:04:05"
    SourceLocation: 8
    DestKey: "d_key"
    DestFormat: "2006/01/02 15:04:05"
    DestLocation: 9
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输入

```bash
echo "2006-01-02 15:04:05" >> /home/test-log/simple.log
```

* 输出

```json
{
    "content":"2006-01-02 15:04:05",
    "d_key":"2006/01/02 16:04:05"
}
```
