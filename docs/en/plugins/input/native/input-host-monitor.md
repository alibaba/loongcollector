# Host metrics (native plugin)

## Overview

`input_host_monitor` periodically collects metrics for host CPU, memory, disks, network, system load, processes, and other resources.

See the [InputHostMonitor.cpp source code](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputHostMonitor.cpp).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.3.2 or later.

## Configuration parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `input_host_monitor`. |
| Interval | uint | No | 15 | Collection interval in seconds, with a minimum of 5. Smaller values are treated as 5. |
| EnableCPU | bool | No | true | Collect CPU metrics. |
| EnableSystem | bool | No | true | Collect system metrics such as load. |
| EnableMemory | bool | No | true | Collect memory metrics. |
| EnableDisk | bool | No | true | Collect disk metrics. |
| EnableProcess | bool | No | true | Collect process metrics. |
| EnableNet | bool | No | true | Collect network metrics. |
| EnableGPU | bool | No | true | Collect GPU metrics. Requires access to the device and a compatible driver. |

## Examples

Collect metrics every 10 seconds on a Linux host and write them to the working directory. This example disables process and GPU collection.

```yaml
inputs:
  - Type: input_host_monitor
    Interval: 10
    EnableCPU: true
    EnableSystem: true
    EnableMemory: true
    EnableDisk: true
    EnableProcess: false
    EnableNet: true
    EnableGPU: false
flushers:
  - Type: flusher_file
    FilePath: ./host_metrics.log
```
