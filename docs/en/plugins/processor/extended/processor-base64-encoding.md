# Encode Base64

## Overview

`processor_base64_encoding` Base64-encodes a specified field. When `NewKey` is set, the processor writes the result to a new field. Otherwise, it overwrites `SourceKey` in place. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/base64/encoding/processor_base64_encoding.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Base64-encodes a field in each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ---------- | ------ | -------- | --------------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_base64_encoding`. |
| SourceKey | string | Yes | Name of the field to encode. |
| NewKey | string | No | Name of the new field for the encoded value. If empty, the processor overwrites `SourceKey`. |
| NoKeyError | bool | No | Whether to warn if `SourceKey` is missing. Defaults to `false`. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `test.log` from `/home/test-log/` and Base64-encode `content` into `encoded`.

* Input

```bash
echo 'hello world' >> /home/test-log/test.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_base64_encoding
    SourceKey: content
    NewKey: encoded
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "hello world",
    "encoded": "aGVsbG8gd29ybGQ="
}
```
