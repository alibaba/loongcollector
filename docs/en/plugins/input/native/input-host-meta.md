# Host metadata

## Overview

`input_host_meta` is a global singleton input on Linux. It periodically generates logs describing process entities and their relationships on the host. For hardware metadata such as CPU, memory, and disk details, see [`metric_meta_host`](../extended/metric-meta-host.md).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.2.6 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required, no default | Set to `input_host_meta`. |
| Interval | uint, 15 | Collection interval in seconds. Values below 5 are treated as 5. |

## Examples

* Collection configuration

The first sample establishes a CPU usage baseline. Wait at least two collection intervals before checking stdout. Only processes with both a previous and a current sample are eligible. Each round emits entity and relationship data for up to 20 processes.

```yaml
enable: true
inputs:
  - Type: input_host_meta
    Interval: 5
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

The example shows selected fields from a process entity log. The value of `__keep_alive_seconds__` is twice the reporting interval, or 10 seconds in this example. The plugin also emits logs linking processes to their host.

```json
{
  "__domain__":"infra",
  "__entity_type__":"acs.ecs.process",
  "__entity_id__":"8a1aee58dcdea68434e058e48e39f965",
  "__first_observed_time__":"1735348941",
  "__last_observed_time__":"1736163039",
  "__keep_alive_seconds__":"10",
  "pid":"84450",
  "ppid":"0",
  "comm":"sh",
  "ktime":"1735348941"
}
```
