# 日志字符串切分

## 简介

`processor_split_log_string` 按指定分隔符切分日志正文。正文为空时，使用 `SplitKey` 指定的事件标签。每个非空片段写入一条新日志的正文，其他日志内容随每条输出保留。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/split/logstring/split_log_string.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 该插件仅切分 Log 事件（从一条 Log 输出多条 Log）；Metric/Span 事件原样透传，不做处理。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --------------------- | ------ | -------- | ---- |
| Type | string | 是 | 插件类型，固定为 `processor_split_log_string`。 |
| SplitKey | string | 否 | 正文为空时，用作切分来源的事件标签名。 |
| SplitSep | string | 否 | 分隔符。默认使用换行符 `\n`，显式配置空字符串时使用 `\0`。 |
| PreserveOthers | bool | 否 | 是否保留未用作切分来源的事件标签。默认 `true`。正文和标签都无法提供待切分内容时，开启则保留日志，关闭则丢弃。 |
| NoKeyError | bool | 否 | 无待切分内容时是否告警。默认 `false`。 |

当前版本对每条输入从 0 开始计算输出片段的相对字节偏移量。每输出一个非空片段，偏移量增加该片段与一个分隔符的字节数。跳过空片段时不增加偏移量，因此不能将其作为原文件中的绝对位置。`EnableLogPositionMeta` 不改变此行为。

## 样例

`input_file` 默认逐行生成事件。为展示插件如何拆分一个事件，下面直接用 `service_mock` 生成一条含换行符的日志。

* 采集配置

```yaml
enable: true
inputs:
  - Type: service_mock
    LogsPerSecond: 1
    MaxLogCount: 1
    Fields:
      content: "line1\nline2\nline3"
processors:
  - Type: processor_split_log_string
    SplitSep: "\n"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

下列节选将字节正文还原为文本。`offset` 是相对字节偏移量，从 0 开始，累加非空片段及分隔符的长度。

```json
{"content":"line1","offset":0}
{"content":"line2","offset":6}
{"content":"line3","offset":12}
```
