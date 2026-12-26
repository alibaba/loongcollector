# Split log strings

## Overview

`processor_split_log_string` splits the log body on the specified delimiter. If the body is empty, it uses the event tag specified by `SplitKey`. Each nonempty fragment becomes the body of a new log. Other log content is retained in each result. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/split/logstring/split_log_string.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Splits a single log into multiple log events. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --------------------- | ------ | -------- | ---- |
| Type | string | Yes | Set to `processor_split_log_string`. |
| SplitKey | string | No | Name of the event tag to split when the body is empty. |
| SplitSep | string | No | Delimiter. Defaults to a newline (`\n`). Setting an explicit empty string selects `\0`. |
| PreserveOthers | bool | No | Keep event tags other than the one used for splitting. Defaults to `true`. If neither the body nor the tags supply content, enabling this setting retains the log and disabling it drops the log. |
| NoKeyError | bool | No | Warn when no content is available to split. Defaults to `false`. |

The plugin starts the relative byte offset at 0 for each input event. Each nonempty fragment advances the offset by the combined byte length of the fragment and one separator. Skipped empty fragments do not advance it, so the offset cannot identify an absolute position in the source file. `EnableLogPositionMeta` has no effect on this behavior.

## Examples

By default, `input_file` creates a separate event for each line. To demonstrate splitting a single event, this example uses `service_mock` to generate a log with embedded line breaks.

* Collection configuration

```yaml
enable: true
inputs:
  - Type: service_mock
    LogsPerSecond: 1
    MaxLogCount: 1
    Fields:
      content: "line1\nline2\nline3"
processors:
  - Type: processor_split_log_string
    SplitSep: "\n"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

The excerpt displays body bytes as text. The `offset` value is a relative byte offset. It starts at 0 and advances by the lengths of nonempty fragments and their delimiters.

```json
{"content":"line1","offset":0}
{"content":"line2","offset":6}
{"content":"line3","offset":12}
```
