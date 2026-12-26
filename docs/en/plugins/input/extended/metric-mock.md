# Mock metrics for debugging

## Overview

`metric_mock` generates mock metrics at regular intervals to test processing, aggregation, and output settings. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/input/mock/input_mock.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required, no default | Set to `metric_mock`. |
| GroupMeta | map[string]string, `{}` | Set event group metadata for subsequent aggregation or filtering. |
| GroupTags | map[string]string, `{}` | Set event group tags. |
| IntervalMs | int, inherited from global settings | Metric generation interval in milliseconds. |
| Tags | map[string]string, `{}` | Set event tags on each metric. |
| Fields | map[string]any, `{}` | Custom multivalue metric fields. Supports numbers, booleans and strings. |
| Index | int64, `0` | Initial counter value. The first output is `Index + 1`. |

## Examples

Each collection emits a single-value counter `single_metrics_mock` and a multivalue metric `multi_values_metrics_mock` containing `Index` and the configured fields. The following configuration increments from `Index: 100` and prints events to stdout. To simulate logs, use [`service_mock`](service-mock.md).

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

The first collection produces the output below. Only relevant fields are shown. The counter increases by 1 after each collection and starts from the configured value when the plugin instance is recreated.

```json
{"name":"single_metrics_mock","tags":{"service":"example"},"metricType":"Counter","value":101}

{"name":"multi_values_metrics_mock","tags":{"service":"example"},"metricType":"Untyped","values":{"temperature":20.5,"Index":101,"healthy":true}}
```
