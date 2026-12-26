# Remove a field conditionally

## Overview

`processor_drop_last_key` removes the `DropKey` field from a log if any field in `Include` is present. Use it to clean up temporary fields after processing. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/droplastkey/processor_drop_last_key.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Applies the same field removal rule to each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ------- | -------- | -------- | -------------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_drop_last_key`. |
| Include | string[] | Yes | List of trigger fields. The processor removes the target field only if at least one of these fields exists in the log. |
| DropKey | string | Yes | Name of the field to remove when the condition is met. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read `test.log` from `/home/test-log/` and drop `b` if the log contains `a`.

* Input

```bash
echo 'a=1 b=2' >> /home/test-log/test.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_split_key_value
    SourceKey: content
    KeepSource: false
    Delimiter: " "
    Separator: "="
  - Type: processor_drop_last_key
    Include:
      - a
    DropKey: b
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "a": "1"
}
```
