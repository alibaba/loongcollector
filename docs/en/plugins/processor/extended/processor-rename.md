# Rename fields

## Overview

`processor_rename` renames log fields.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Event tags | Event tags |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ---------- | -------- | -------- | --------------------------------------------------------------------- |
| Type | string | Yes | Plugin type. |
| NoKeyError | bool | No | Report an error if the field is missing. Defaults to false. |
| SourceKeys | string[] | Yes | Original field names. |
| DestKeys | string[] | Yes | New field names. |

`SourceKeys` and `DestKeys` must be nonempty and have the same length. Entries match by index. The processor renames body fields for logs and event tags for other event types. Avoid using a destination key as the source of another rule.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `json.log` from `/home/test-log/`, parse the logs as JSON, and rename the resulting fields.

* Input

```bash
echo '{"key1": 123456, "key2": "abcd"}' >> /home/test-log/json.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/json.log
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: false
    ExpandDepth: 1
    ExpandConnector: ""
  - Type: processor_rename
    SourceKeys:
      - key1
    DestKeys:
      - new_key1
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "new_key1": "123456",
    "key2": "abcd"
}
```
