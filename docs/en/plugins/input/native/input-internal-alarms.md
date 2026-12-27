# Internal alarms

## Overview

`input_internal_alarms` collects LoongCollector's runtime alarms and exposes them as [LogEvent](../../../developer-guide/data-model-cpp.md) records.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

See [internal alarms](../../../developer-guide/self-monitor/alarms/internal-alarms-description.md) for details.

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `input_internal_alarms`. |

## Examples

Use a separate continuous collection configuration to write internal alarms to a local file. Enable only one `input_internal_alarms` input per LoongCollector instance.

```yaml
enable: true
inputs:
  - Type: input_internal_alarms
flushers:
  - Type: flusher_file
    FilePath: self_monitor/self_alarms.log
```

LoongCollector writes one aggregated JSON alarm per line to `self_monitor/self_alarms.log`. The file may be empty if there are no new alarms.
