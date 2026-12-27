# Split multiline logs

## Overview

`processor_split_log_regex` uses a regular expression to split the contents of a log into multiple events. Use it for logs that already contain multiple lines.

For files, **prefer** the `Multiline` setting of the input plugin, such as [input_file](../../input/native/input-file.md), to combine lines during reading. The main process handles this through its built-in processing logic.

If you need this Go plugin to split lines during processing, put it **first** in `processors` when using it with other processors.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Splits one multiline log event into multiple log events. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.7.1 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `processor_split_log_regex`. |
| SplitKey | string | No | Field to split. If omitted, the processor chooses a field. Specify the field explicitly. |
| SplitRegex | string | No | Regular expression that matches an entire line marking the start of a new fragment. The default `.*` starts a new fragment on every line. |
| PreserveOthers | bool | No | The default `false` keeps only the field being split. Set to `true` to retain other fields and keep the original log if the field to split is missing. |
| NoKeyError | bool | No | Warn if the field to split is missing. Defaults to `false`. |
| EnableLogPositionMeta | bool | No | If the original log contains an offset or original length, update the offset to each fragment's starting byte position. Defaults to `false`. |

## Examples

The plugin looks for line breaks within a single event. It cannot merge separate events. This example uses `service_mock` to generate one log with a multiline body. Use [`input_file.Multiline`](../../input/native/input-file.md#configuration-parameters) to combine stack traces directly from text files.

* Input

```text
[2022-03-03 18:00:00] xxx1
yyyyy
zzzzzz
[2022-03-03 18:00:01] xxx2
yyyyy
zzzzzz
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: service_mock
    LogsPerSecond: 1
    MaxLogCount: 1
    Fields:
      content: |-
        [2022-03-03 18:00:00] xxx1
        yyyyy
        zzzzzz
        [2022-03-03 18:00:01] xxx2
        yyyyy
        zzzzzz
processors:
  - Type: processor_split_log_regex
    SplitRegex: '\[\d+-\d+-\d+\s\d+:\d+:\d+\]\s.*'
    SplitKey: content
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{"content":"[2022-03-03 18:00:00] xxx1\nyyyyy\nzzzzzz"}
{"content":"[2022-03-03 18:00:01] xxx2\nyyyyy\nzzzzzz"}
```
