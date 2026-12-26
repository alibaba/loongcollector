# 模拟日志（调试）

## 简介

`service_mock` 按指定速率生成测试日志，用于验证处理和输出配置。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/input/mockd/input_mockd.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，无默认值（必填） | 插件类型，固定为 `service_mock` |
| Tags | map[string]string，`{}` | 日志事件标签，可在标准输出的 `tags` 对象中查看。 |
| Fields | map[string]string，`{}` | 每条日志包含的固定字段。请给数字和布尔值加引号。 |
| File | string，`""` | 初始化时读取整个文件。读到非空内容时用它设置或覆盖 `Fields.content`，文件为空或未读到内容时保留原字段。 |
| Index | int64，`0` | 每条日志的 `Index` 字段从初始值加 1 开始，按十进制字符串输出。 |
| LogsPerSecond | int，`0` | 每秒生成一批日志，批大小为此值。默认值 `0` 不产生任何日志，请设置正整数。 |
| MaxLogCount | int，`0` | 每批结束时检查累计数量。0 表示不限量。若上限不是批大小的整数倍，最后一批可能使总数超过上限。 |
| Block | bool，`false` | 测试用阻塞开关。设置为 `true` 会阻塞生成循环，并可能影响正常停止。 |

## 样例

* 采集配置

```yaml
enable: true
inputs:
  - Type: service_mock
    Index: 100
    Tags:
      tag1: tag1
      tag2: tag2
    Fields:
      field1: field1
      field2: field2
    LogsPerSecond: 1
    MaxLogCount: 3
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

共生成 3 条日志，`Index` 依次为 `"101"`、`"102"` 和 `"103"`。第一条的主要字段如下。

```json
{
    "eventType": "log",
    "tags": {"tag1": "tag1", "tag2": "tag2"},
    "field1": "field1",
    "field2": "field2",
    "Index": "101"
}
```
