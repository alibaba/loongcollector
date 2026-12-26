# MD5

## Overview

`processor_md5` computes the MD5 digest of a specified field and writes the result to a new field. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/md5/processor_md5.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Computes a field's MD5 digest for each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ---------- | ------ | -------- | --------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_md5`. |
| SourceKey | string | Yes | Name of the field to hash with MD5. |
| MD5Key | string | Yes | Name of the new field for the MD5 digest. |
| NoKeyError | bool | No | Whether to warn if `SourceKey` is missing. Defaults to `false`. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read `test.log` from `/home/test-log/`, compute the MD5 digest of `content`, and store it in `content_md5`.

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
  - Type: processor_md5
    SourceKey: content
    MD5Key: content_md5
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "hello world",
    "content_md5": "5eb63bbbe01eeed093cb22bb8f5acdc3"
}
```
