# 标准输出/文件

## 简介

`flusher_stdout` 将事件写入标准输出、指定文件或 Go 插件日志。它适合检查处理后的字段，输出可能包含业务数据，请限制文件权限和保留时间。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | 基本字段 |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.3.0 及以上

## 配置参数

| 参数 | 类型 | 是否必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| Type | string | 是 | 无 | 固定为 `flusher_stdout`。 |
| OnlyStdout | bool | 否 | false | 为 `true` 时写入标准输出，优先于 `FileName`。 |
| FileName | string | 否 | 空 | `OnlyStdout` 为 `false` 时写入该文件。若未指定，使用 Go 插件日志。 |
| MaxSize | int | 否 | 1048576 | 文件轮转阈值，单位为字节。非正值使用 1 MiB。 |
| MaxRolls | int | 否 | 1 | 保留的轮转文件数。非正值使用 1。 |
| Tags | bool | 否 | false | 每组事件前额外输出一行 `[Event]`，包括事件数、组元数据和组标签。 |

事件行带有时间前缀。日志字段与 `eventType`、`timestamp` 等事件属性一起输出，事件标签在 `tags` 中。`Tags` 控制额外的组信息行。旧配置项 `KeyValuePairs` 不影响当前事件输出格式，可移除。

此插件用于调试。原始日志正文可能以 `[]byte{0x48, ...}` 显示，Span 仅显示公共字段，输出行不保证是合法 JSON。需要可读的日志文本时，可先用原生正则处理插件提取字符串字段。需要投递完整链路时，请使用 [OTLP 输出](flusher-otlp.md)。

## 样例

采集 `/home/test-log/` 路径下的所有文件名匹配 `*.log` 规则的文件，将每行内容提取为 `message` 字段并打印到标准输出。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(.*)$'
    Keys:
      - message
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```
