# 模拟指标（调试）

## 简介

`metric_mock` 按固定周期生成模拟指标，便于验证处理、聚合和输出配置。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/input/mock/input_mock.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，无默认值（必填） | 插件类型，固定为 `metric_mock`。 |
| GroupMeta | map[string]string，`{}` | 设置事件组元数据，供后续聚合或筛选使用。 |
| GroupTags | map[string]string，`{}` | 设置事件组标签。 |
| IntervalMs | int，继承全局设置 | 生成指标的周期，单位为毫秒。 |
| Tags | map[string]string，`{}` | 为每个指标设置事件标签。 |
| Fields | map[string]any， `{}` | 自定义多值指标字段，支持数值、布尔值和字符串。 |
| Index | int64，`0` | 计数器初始值，第一次输出为 `Index + 1`。 |

## 样例

每次采集产生单值计数器 `single_metrics_mock` 和包含 `Index` 及配置字段的多值指标 `multi_values_metrics_mock`。下面配置从 `Index: 100` 开始递增，并将事件打印到标准输出。模拟日志时请用 [`service_mock`](service-mock.md)。

```yaml
enable: true
inputs:
  - Type: metric_mock
    Index: 100
    Tags:
      service: example
    Fields:
      temperature: 20.5
      healthy: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

首次采集时的输出如下，仅列出相关字段。每次采集后计数增加 1，重建插件实例时从配置的初始值重新开始。

```json
{"name":"single_metrics_mock","tags":{"service":"example"},"metricType":"Counter","value":101}

{"name":"multi_values_metrics_mock","tags":{"service":"example"},"metricType":"Untyped","values":{"temperature":20.5,"Index":101,"healthy":true}}
```
