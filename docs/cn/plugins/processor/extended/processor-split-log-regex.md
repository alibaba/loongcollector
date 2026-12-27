# 多行切分

## 简介

`processor_split_log_regex` 使用正则表达式将日志内容拆分成多条事件，适用于包含多行文本的日志。

备注：**推荐**在文件类等输入插件（如 [input_file](../../input/native/input-file.md)）的 `Multiline` 配置中完成多行聚合；该能力在读取路径上由主进程内置逻辑（含内部处理器）完成。

若仍需使用本扩展插件在 Processor 阶段做多行切分，与其他 Processor 串联时，须将其置于 `processors` 列表的**第一项**。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件做多行切分（单条 Log 可切为多条 Log），Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.7.1 及以上

## 配置参数

| 参数 | 类型 | 是否必填 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `processor_split_log_regex`。 |
| SplitKey | string | 否 | 待切分的日志字段。省略时选取一个字段，建议显式指定。 |
| SplitRegex | string | 否 | 与一整行匹配的行首正则表达式。默认 `.*`，即每行都开始一个新片段。 |
| PreserveOthers | bool | 否 | 默认 `false`，只保留切分字段。设为 `true` 时保留其他字段，找不到切分字段时保留原日志。 |
| NoKeyError | bool | 否 | 找不到切分字段时是否告警，默认 `false`。 |
| EnableLogPositionMeta | bool | 否 | 原日志含有偏移量或原始长度信息时，是否按片段的起始字节位置更新偏移量，默认 `false`。 |

## 样例

插件按单个事件内的换行符查找分隔位置，不能把已分开的事件重新合并。这里用 `service_mock` 生成一条含多行正文的日志。直接从文本文件合并堆栈时，请使用 [`input_file.Multiline`](../../input/native/input-file.md#配置参数)。

* 输入

```text
[2022-03-03 18:00:00] xxx1
yyyyy
zzzzzz
[2022-03-03 18:00:01] xxx2
yyyyy
zzzzzz
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: service_mock
    LogsPerSecond: 1
    MaxLogCount: 1
    Fields:
      content: |-
        [2022-03-03 18:00:00] xxx1
        yyyyy
        zzzzzz
        [2022-03-03 18:00:01] xxx2
        yyyyy
        zzzzzz
processors:
  - Type: processor_split_log_regex
    SplitRegex: '\[\d+-\d+-\d+\s\d+:\d+:\d+\]\s.*'
    SplitKey: content
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{"content":"[2022-03-03 18:00:00] xxx1\nyyyyy\nzzzzzz"}
{"content":"[2022-03-03 18:00:01] xxx2\nyyyyy\nzzzzzz"}
```
