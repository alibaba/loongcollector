# GPU metrics

## Overview

`service_gpu_metric` reads GPU data through the NVIDIA Management Library (NVML) on Linux. Verify that the driver and NVML are available and that the collector account can access the devices. Each GPU produces one log event.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| Type | string, required | Set to `service_gpu_metric`. |
| CollectIntervalMs | int, 1000 | Collection interval in milliseconds. Nonpositive values select 1000. |

## Examples

* Collection configuration

```yaml
enable: true
inputs:
  - Type: service_gpu_metric
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Sample device fields

```json
{
    "metric_type":"gpu",
    "device":"0",
    "gpu_power_usage":"7",
    "gpu_temperature":"36",
    "gpu_util":"0",
    "gpu_total_memory":"7611",
    "gpu_free_memory":"7611",
    "gpu_memory_util":"0",
    "gpu_used_memory":"0"
}
```

## Metric definitions

| Name | Description |
| --- | --- |
| metric_type | Set to `gpu`. |
| device | Zero-based device number. |
| gpu_power_usage | Power in watts. The plugin divides milliwatts by 1000 and truncates the result to an integer. |
| gpu_temperature | GPU temperature in degrees Celsius. |
| gpu_util | Percentage of the sample period during which the GPU was executing a kernel. |
| gpu_memory_util | Percentage of the sample period during which GPU memory was being read or written. See the [NVML utilization definition](https://docs.nvidia.com/deploy/nvml-api/latest/api/structnvmlUtilization__t.html). |
| gpu_used_memory | Used GPU memory in MiB. |
| gpu_total_memory | Total GPU memory in MiB. |
| gpu_free_memory | Free GPU memory in MiB. |
