# Internal metrics

## Overview

`input_internal_metrics` collects LoongCollector's runtime metrics and exposes them as [multi-value MetricEvent](../../../developer-guide/data-model-cpp.md) records.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

Only one pipeline per process can use `input_internal_metrics`, and it must be the only input in that pipeline. Specify the desired metric levels and intervals explicitly. The default values for `Enable` and `Interval` apply to configured rule objects. Intervals are in minutes.

See [internal metrics](../../../developer-guide/self-monitor/metrics/internal-metrics-description.md) for details.

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `input_internal_metrics`. |
| Agent | InternalMetricRule | No | See below | Basic process information and resource usage. |
| Runner | InternalMetricRule | No | See below | Status of the collector's internal runtime modules. |
| Pipeline | InternalMetricRule | No | See below | Status of an individual collection pipeline. |
| PluginSource | InternalMetricRule | No | See below | Status of each source, such as a file being collected. |
| Plugin | InternalMetricRule | No | See below | Status and throughput of an individual plugin. |
| Component | InternalMetricRule | No | See below | Status of internal components such as queues. |

The following table describes InternalMetricRule.

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Enable | bool | No | true | Enable collection. Enabled by default. |
| Interval | int | No | 10 | Reporting interval in minutes for this metric type. |

## Export to an external system

See [Collect internal metrics](../../../developer-guide/self-monitor/metrics/how-to-collect-internal-metrics.md) for collection, local storage, and export to external systems such as Prometheus. The example below covers **local file output only**.

## Examples

Collect metrics at all levels and write them to a local file. `Agent`, `Runner`, and `Pipeline` report once per minute. The other three levels report every 10 minutes. Look for `agent` first, then wait for `component` as shown below.

```yaml
enable: true
inputs:
  - Type: input_internal_metrics
    Agent:
      Enable: true
      Interval: 1
    Runner:
      Enable: true
      Interval: 1
    Pipeline:
      Enable: true
      Interval: 1
    Plugin:
      Enable: true
      Interval: 10
    Component:
      Enable: true
      Interval: 10
    PluginSource:
      Enable: true
      Interval: 10
flushers:
  - Type: flusher_file
    FilePath: self_monitor/self_metrics.log
```

LoongCollector writes one JSON metric per line to `self_monitor/self_metrics.log`. The following example expands one line for readability.

```json
{
    "__labels__":{
        "component_name":"process_queue",
        "pipeline_name":"pipeline-demo",
        "project":"",
        "queue_type":"bounded"
    },
    "__name__":"component",
    "__time__":1735127390,
    "__value__":{
        "fetch_times_total":6000.0,
        "in_items_total":0.0,
        "in_size_bytes":0.0,
        "out_items_total":0.0,
        "queue_size":0.0,
        "queue_size_bytes":0.0,
        "total_delay_ms":0.0,
        "valid_fetch_times_total":0.0,
        "valid_to_push_status":1.0
    }
}
```
