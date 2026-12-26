# Black hole

## Overview

The native `flusher_blackhole` flusher discards every event it receives. Use it to benchmark collection and processing in isolation. Use separate test data to avoid losing logs that need delivery.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Plugin type. Set to `flusher_blackhole`. |

## Examples

After loading the configuration, append test lines to `/tmp/loongcollector-blackhole.log`. The plugin produces no log output. Check [self-monitoring metrics](../../../developer-guide/self-monitor/metrics/how-to-collect-internal-metrics.md) to verify the collected volume.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-blackhole.log
flushers:
  - Type: flusher_blackhole
```
