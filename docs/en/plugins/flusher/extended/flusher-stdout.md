# Standard output or file

## Overview

`flusher_stdout` writes events to stdout, a specified file or the Go plugin log. Use it to inspect processed fields. The output can contain application data, so restrict file permissions and retention.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | Basic fields |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.3.0 or later.

## Configuration parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| Type | string | Yes | None | Set to `flusher_stdout`. |
| OnlyStdout | bool | No | false | When `true`, writes to stdout and takes precedence over `FileName`. |
| FileName | string | No | Empty | Writes to this file when `OnlyStdout` is `false`. Falls back to the Go plugin log if the file name is omitted. |
| MaxSize | int | No | 1048576 | File rotation threshold in bytes. Nonpositive values select 1 MiB. |
| MaxRolls | int | No | 1 | Number of rotated files to keep. Nonpositive values select 1. |
| Tags | bool | No | false | Prints an extra `[Event]` line before each group with the event count, group metadata and group tags. |

Event lines start with a timestamp. The output includes log fields alongside event attributes such as `eventType` and `timestamp`. The `tags` field holds event tags. `Tags` controls the extra group information line. You can remove the legacy `KeyValuePairs` option. It has no effect on the current event output format.

This plugin is for debugging. Raw log bodies may appear as `[]byte{0x48, ...}`, spans include only common fields and output lines may contain invalid JSON. To see readable log text, use the native regex processor to extract a string field first. For complete traces, use the [OTLP flusher](flusher-otlp.md).

## Examples

Collect all files under `/home/test-log/` whose names match `*.log`. Extract each line as a `message` field and print it to stdout.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(.*)$'
    Keys:
      - message
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```
