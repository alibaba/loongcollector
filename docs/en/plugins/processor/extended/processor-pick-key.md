# Keep or remove fields

## Overview

`processor_pick_key` keeps (Include) or removes (Exclude) log fields by name. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/pickkey/processor_pick_key.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Keeps or removes fields in a log event by name. A log event with no remaining fields is dropped. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ------- | ---------- | -------- | ---------------------------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_pick_key`. |
| Include | string array | No | Field names to keep. If set, the processor keeps only the listed fields. |
| Exclude | string array | No | Field names to remove. If set, the processor removes the listed fields. |

> You can configure both `Include` and `Exclude`. The processor applies `Include` first, then `Exclude`. At least one list must be configured for filtering to take effect.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `test.log` from `/home/test-log/` and keep only `time` and `level`.

* Input

```bash
echo '{"time":"2022-07-09","level":"error","msg":"hello"}' >> /home/test-log/test.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: false
    ExpandDepth: 1
    ExpandConnector: ""
  - Type: processor_pick_key
    Include:
      - time
      - level
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "time": "2022-07-09",
    "level": "error"
}
```
