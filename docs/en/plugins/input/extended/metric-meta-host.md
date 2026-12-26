# Host metadata

## Overview

`metric_meta_host` emits host and process metadata as log events. Host events include selected categories such as CPU and memory. Process events include the process ID, command line and executable path.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.1.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `metric_meta_host`. |
| CPU | bool | No | Collect CPU information. Defaults to `true`. |
| Memory | bool | No | Collect memory information. Defaults to `true`. |
| Net | bool | No | Collect network information. Defaults to `false`. |
| Disk | bool | No | Collect disk information. Defaults to `false`. |
| Process | bool | No | Collect process information. Defaults to `false`. Check whether command-line arguments contain sensitive data before enabling this option. |
| ProcessNamesRegex | string array | No | Regular expressions for filtering processes. On Linux, a match against the command line or executable path selects the process. With no valid expressions, the plugin does not filter by name. |
| Labels | map[string]string | No | Custom labels to add to host and process metadata. |
| ProcessIntervalRound | int64 | No | Process collection interval in collection cycles. Must be a positive integer. Defaults to 5. Collection starts on the first cycle when enabled. |
| IntervalMs | int | No | Time between collection cycles in milliseconds. Inherits `global.InputIntervalMs` by default. |

## Examples

Collect host information every 10 seconds and information for processes matching `loongcollector` every six cycles.

### Collection configuration

```yaml
enable: true
inputs:
  - Type: metric_meta_host
    CPU: true
    Memory: true
    Net: true
    Disk: true
    Process: true
    IntervalMs: 10000
    ProcessIntervalRound: 6
    ProcessNamesRegex:
      - loongcollector
    Labels:
      cluster: loongcollector-test-cluster
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

#### Output

The examples show selected fields from two log records. `attributes` and `labels` are JSON objects encoded as strings. `parents` is a JSON array encoded as a string. Identifiers and values depend on the host and process.

* Host metadata

```json
{
  "type": "HOST",
  "labels": "{\"cluster\":\"loongcollector-test-cluster\",\"hostname\":\"demo\",\"os\":\"linux\"}",
  "attributes": "{\"MEM\":{\"mem_total\":8589934592}}",
  "parents": "[]"
}
```

* Process metadata

```json
{
  "type": "PROCESS",
  "labels": "{\"cluster\":\"loongcollector-test-cluster\",\"hostname\":\"demo\",\"ip\":\"192.0.2.10\"}",
  "attributes": "{\"command\":\"./loongcollector\",\"name\":\"loongcollector\",\"pid\":1234}"
}
```
