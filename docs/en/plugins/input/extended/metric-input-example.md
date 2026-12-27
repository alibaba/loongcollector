# MetricInput example plugin

## Overview

`metric_input_example` demonstrates how to implement `MetricInput`. Each collection increments a counter and generates a random value from 0 to 99. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/input/example/metric_example.go)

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
| Type | string, required, no default | Set to `metric_input_example`. |
| IntervalMs | int, inherited from `global.InputIntervalMs` | Collection interval in milliseconds. |

## Examples

* Collection configuration

```yaml
enable: true
inputs:
  - Type: metric_input_example
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

On the first collection, `example_counter` is 101 and `example_gauge` varies with each sample. Only selected fields are shown below.

```json
{"eventType":"metric","name":"example_counter","value":101}
{"eventType":"metric","name":"example_gauge","value":77}
```
