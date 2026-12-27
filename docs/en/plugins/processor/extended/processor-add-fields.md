# Add fields

## Overview

`processor_add_fields` adds fields to logs.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Adds fields to each log event and passes metrics and spans through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ------------- | ------- | -------- | -------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_add_fields`. |
| Fields | map[string]string | Yes | Specify at least one field. Use strings for both names and values, for example `status: "200"` or `active: "true"`. |
| IgnoreIfExist | bool | No | The default `false` overwrites existing fields of the same name. Set to `true` to keep existing values. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `test.log` from `/home/test-log/` and add `service: A` to identify the service that produced the log.

* Input

```bash
echo 'this is a test log' >> /home/test-log/test.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_add_fields
    Fields:
      service: A
    IgnoreIfExist: false
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "this is a test log",
    "service": "A"
}
```
