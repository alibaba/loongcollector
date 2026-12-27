# MetricInput 示例插件

## 简介

`metric_input_example` 演示如何实现 `MetricInput`。每次采集都会递增计数器，同时生成一个 0～99 的随机值。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/input/example/metric_example.go)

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
| Type | string，无默认值（必填） | 插件类型，固定为 `metric_input_example`。 |
| IntervalMs | int，继承 `global.InputIntervalMs` | 采集间隔，单位为毫秒。 |

## 样例

* 采集配置

```yaml
enable: true
inputs:
  - Type: metric_input_example
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

首次采集时 `example_counter` 为 101，`example_gauge` 的值随采样变化。以下仅列出部分字段。

```json
{"eventType":"metric","name":"example_counter","value":101}
{"eventType":"metric","name":"example_gauge","value":77}
```
