# Local files

## Overview

`flusher_file` writes to local rotating files using [spdlog](https://github.com/gabime/spdlog). It works only in all-native pipelines. To write a local file from a Go pipeline, configure `FileName` on [`flusher_stdout`](../extended/flusher-stdout.md).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `flusher_file`. |
| FilePath | string | Yes | / | Output file path. Relative paths resolve from the process working directory. Use an absolute path to a writable location outside the collection scope. |
| MaxFileSize | uint | No | 10485760 | Maximum file size in bytes before rotation. Defaults to 10 MiB. |
| MaxFiles | uint | No | 10 | Maximum number of rotated files, excluding the active file. The oldest file is removed when the limit is exceeded. |
| Match | object | No | None | Select a destination by event type or group tag. Follow the [routing rules](router.md) for multiple outputs. |

## Examples

This example writes LoongCollector's internal metrics to a local file. A process can enable only one [`input_internal_metrics`](../../input/native/input-internal-metrics.md) configuration. If you have one already, update it in place.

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

Check `self_monitor/self_metrics.log` in the process working directory. At these intervals, `agent` metrics appear about one minute after startup and `component` metrics about ten minutes after startup. For a shorter test, set `Component.Interval` to `1`. The following is a formatted `component` record.

```json
{
    "__labels__": {
        "component_name": "process_queue",
        "pipeline_name": "pipeline-demo",
        "project": "",
        "queue_type": "bounded"
    },
    "__name__": "component",
    "__time__": 1735127390,
    "__value__": {
        "fetch_times_total": 6000.0,
        "in_items_total": 0.0,
        "in_size_bytes": 0.0,
        "out_items_total": 0.0,
        "queue_size": 0.0,
        "queue_size_bytes": 0.0,
        "total_delay_ms": 0.0,
        "valid_fetch_times_total": 0.0,
        "valid_to_push_status": 1.0
    }
}
```
