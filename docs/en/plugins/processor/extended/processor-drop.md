# Drop fields

## Overview

`processor_drop` removes fields from logs.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Drops specified fields from each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| -------- | -------- | -------- | -------------------------------- |
| Type | string | Yes | Plugin type. |
| DropKeys | string[] | Yes | One or more fields to remove. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `json.log` from `/home/test-log/`, parse each log as JSON, and drop selected fields from the parsed result.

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
  - Type: processor_drop
    DropKeys:
      - key1
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "key2": "abcd"
}
```
