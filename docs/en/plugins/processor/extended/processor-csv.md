# CSV

## Overview

`processor_csv` parses a specified field as CSV and writes each column into the log under the configured key. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/csv/processor_csv.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Parses SourceKey into multiple CSV fields for each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.1.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ---------------- | -------- | -------- | ------------------------------------------------------------------------------------------------------ |
| Type | string | Yes | Set to `processor_csv`. |
| SourceKey | string | Yes | Name of the source field containing the CSV record. |
| SplitKeys | []string | Yes | Nonempty list of field names in CSV column order. Use unique names distinct from `SourceKey` to avoid overwriting or deleting the results. |
| SplitSep | string | No | Single-character CSV delimiter. Defaults to `,`. |
| NoKeyError | bool | No | Whether to warn if `SourceKey` is missing. Defaults to `false`. |
| TrimLeadingSpace | bool | No | Ignore leading whitespace in each CSV field. Defaults to `false`. |
| PreserveOthers | bool | No | Keep columns beyond the number of entries in SplitKeys. Defaults to `false`. |
| ExpandOthers | bool | No | When `PreserveOthers=true`, expand extra columns into separate fields. The default `false` stores them together in `_decode_preserve_`. |
| ExpandKeyPrefix | string | No | Prefix for the names of expanded extra fields. Defaults to an empty string. Set it explicitly. For example, `expand_` produces `expand_1` and `expand_2`. |
| KeepSource | bool | No | Defaults to `false`, which deletes the source field on success. The processor preserves the source field for malformed CSV. |

Only the first CSV record in an event is read. Split events containing multiple records before this processor. If the column count differs from the length of `SplitKeys`, the processor warns, writes matching columns in order, and handles extra columns according to `PreserveOthers`. This still counts as a successful parse. Set `KeepSource: true` to retain the original for troubleshooting. Warnings about syntax or column counts may include parts of the source text.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `test.log` from `/home/test-log/` and split `content` at commas into `time`, `level`, and `msg`.

* Input

```bash
echo '2022-07-09,error,hello world' >> /home/test-log/test.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_csv
    SourceKey: content
    SplitSep: ","
    SplitKeys:
      - time
      - level
      - msg
    KeepSource: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "2022-07-09,error,hello world",
    "time": "2022-07-09",
    "level": "error",
    "msg": "hello world"
}
```
