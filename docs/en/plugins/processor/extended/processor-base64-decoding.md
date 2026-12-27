# Decode Base64

## Overview

`processor_base64_decoding` decodes a Base64 value from the specified field and writes the result to a new field. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/base64/decoding/processor_base64_decoding.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Decodes a Base64 field in each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ----------- | ------ | -------- | -------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_base64_decoding`. |
| SourceKey | string | Yes | Name of the field to decode. |
| NewKey | string | Yes | Name of the new field for the decoded value. |
| NoKeyError | bool | No | Whether to warn if `SourceKey` is missing. Defaults to `false`. |
| DecodeError | bool | No | Warn on Base64 decoding failures. The default `false` suppresses these warnings. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `test.log` from `/home/test-log/` and decode the Base64 value of `content` into `decoded`.

* Input

```bash
echo 'aGVsbG8gd29ybGQ=' >> /home/test-log/test.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_base64_decoding
    SourceKey: content
    NewKey: decoded
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "aGVsbG8gd29ybGQ=",
    "decoded": "hello world"
}
```
