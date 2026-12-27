# 黑洞

## 简介

原生发送插件 `flusher_blackhole` 丢弃收到的全部事件，适合仅测试采集和处理阶段的性能。请使用独立的测试数据，避免丢失需要投递的日志。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型。固定为 `flusher_blackhole`。 |

## 样例

加载配置后，在 `/tmp/loongcollector-blackhole.log` 中追加测试行。该插件不会输出日志内容，可通过[自监控指标](../../../developer-guide/self-monitor/metrics/how-to-collect-internal-metrics.md)检查采集量。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-blackhole.log
flushers:
  - Type: flusher_blackhole
```
