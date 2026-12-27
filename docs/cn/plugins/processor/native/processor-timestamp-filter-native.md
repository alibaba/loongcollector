# 时间戳过滤原生处理插件

## 简介

`processor_timestamp_filter_native` 按事件本身的时间戳或指定字段中的 Unix 时间戳过滤日志，保留闭区间内的事件。指定字段缺失或解析失败时，也会保留事件。

源代码：[ProcessorTimestampFilterNative.cpp](https://github.com/alibaba/loongcollector/blob/main/core/plugin/processor/ProcessorTimestampFilterNative.cpp)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.2.6 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型。固定为 `processor_timestamp_filter_native`。 |
| SourceKey | string | 否 | `""` | 留空时读取事件自带的时间戳。填写字段名时，插件从该字段读取整数形式的 Unix 时间戳。 |
| TimestampPrecision | string | 否 | `"second"` | 指定字段值和上下界的单位。支持 `second`（秒）、`millisecond`（毫秒）和 `nanosecond`（纳秒）。无效值回退到秒。 |
| UpperBound | int64 | 否 | 无上限 | 包含在内的上界。省略、设为 0 或负数时不限制上界。 |
| LowerBound | int64 | 否 | 0 | 包含在内的下界，可为负数。 |

## 使用说明

1. **时间戳来源**。留空 `SourceKey` 时，插件直接读取事件时间戳。若显式填写 `__time__`，插件会查找名为 `__time__` 的普通日志字段。过滤不会改写时间戳。
2. **时间戳精度**。按秒过滤时忽略秒以下的部分。按毫秒或纳秒过滤时，插件把上下界和时间戳统一换算为纳秒后比较。请确保换算结果在有符号 64 位整数范围内。
3. **边界处理**。当 `TimestampPrecision` 为 `millisecond` 时，`UpperBound: 1705287000000` 包含恰好处于该毫秒起点的事件。事件自身的时间戳若再晚 1 纳秒，就会被丢弃。要覆盖完整的最后一毫秒，可使用纳秒精度并将上界设为 `1705287000000999999`。
4. **错误处理**。如果需要丢弃缺少时间字段或时间格式错误的日志，请先检查字段，再使用此插件。

## 样例

### 样例 1：使用事件时间戳过滤

本例用固定的历史时间演示过滤。将三条输入先写入 `/home/test-log/app.log`，再将配置放入 `conf/onetime_pipeline_config/local/`，避免持续采集的过期日志保护在过滤前丢弃样例。使用 UTC 解析，保留 10:00:00 至 10:05:00 的两个边界事件。

* 输入

```plain
2024-01-15 10:00:00 [INFO] Application started
2024-01-15 10:05:00 [INFO] Processing request
2024-01-15 10:10:00 [INFO] Request completed
```

* 采集配置

```yaml
enable: true
global:
  ExcutionTimeout: 600
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /home/test-log/app.log
processors:
  - Type: processor_parse_timestamp_native
    SourceKey: content
    SourceFormat: '%Y-%m-%d %H:%M:%S'
    SourceTimezone: GMT+00:00
  - Type: processor_timestamp_filter_native
    LowerBound: 1705312800
    UpperBound: 1705313100
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

以下字段节选将字节正文还原为文本。过滤范围以秒为单位，标准输出的事件时间戳以纳秒为单位。

```json
{"content":"2024-01-15 10:00:00 [INFO] Application started","timestamp":1705312800000000000}
{"content":"2024-01-15 10:05:00 [INFO] Processing request","timestamp":1705313100000000000}
```

### 样例 2：使用字段时间戳过滤

采集包含时间戳字段的日志，根据时间戳字段进行过滤。

* 输入

加载配置后，向 `/home/test-log/events.log` 追加以下数据，每行写入一个 JSON 对象（NDJSON）。

```json
{"event_sec": "1705286400", "message": "Event 1", "severity": "INFO"}
{"event_sec": "1705287000", "message": "Event 2", "severity": "INFO"}
{"event_sec": "1705287600", "message": "Event 3", "severity": "INFO"}
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/events.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
  - Type: processor_timestamp_filter_native
    SourceKey: event_sec
    TimestampPrecision: second
    LowerBound: 1705286400
    UpperBound: 1705287000
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

以下仅列出匹配的两个事件的业务字段。该插件读取 `event_sec` 做比较，保留事件自身的时间戳。

```json
{
    "event_sec": "1705286400",
    "message": "Event 1",
    "severity": "INFO"
}

{
    "event_sec": "1705287000",
    "message": "Event 2",
    "severity": "INFO"
}
```

### 样例 3：使用毫秒级时间戳过滤

加载配置后，向 `/home/test-log/ms-events.log` 追加以下两行日志。两条记录的毫秒时间戳恰好等于下界和上界。

* 输入

```json
{"ts": "1705286400000", "message": "Event with millisecond timestamp"}
{"ts": "1705287000000", "message": "Event with millisecond timestamp 2"}
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/ms-events.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
  - Type: processor_timestamp_filter_native
    SourceKey: ts
    TimestampPrecision: millisecond
    LowerBound: 1705286400000
    UpperBound: 1705287000000
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "ts": "1705286400000",
    "message": "Event with millisecond timestamp"
}

{
    "ts": "1705287000000",
    "message": "Event with millisecond timestamp 2"
}
```
