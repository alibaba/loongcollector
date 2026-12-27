# Regular expression

## Overview

`processor_regex` extracts fields from text logs with a regular expression.

If this is the first parsing step in your pipeline, consider the [native regular expression parser](../native/processor-parse-regex-native.md).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Extracts fields from each log event using a regular expression. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ------------ | -------- | ---- | ------------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_regex`. |
| SourceKey | string | No | Name of the source field. If omitted, the processor reads the first content field. Specify a name for logs with several fields to avoid relying on field order. |
| Regex | string | Yes | Use parentheses to mark the capture groups to extract. |
| Keys | []string | Yes | Field names in capture group order, for example `["ip", "time", "method"]`. Parsing fails if there are fewer groups than names. |
| NoKeyError | bool | No | Warn if the source field is missing. Defaults to `false`. |
| NoMatchError | bool | No | Warn if the expression does not match or has too few capture groups. Defaults to `true`. |
| KeepSource | bool | No | Defaults to `false`, which removes the source field after a match. Even with `true`, avoid assigning the source field's name to an extracted field because that would overwrite the original value. |
| FullMatch | bool | No | The default `false` allows partial matches. Set to `true` to require a match covering the entire source value. |
| KeepSourceIfParseError | bool | No | With `KeepSource` set to `false`, keep the source on parsing errors. Defaults to `true`. |

An optional capture group that does not participate in a match produces no field. The overall match can still succeed and the processor handles the source according to `KeepSource`. Warnings about failed matches can include excerpts of the source. Restrict access to runtime logs.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `reg.log` from `/home/test-log/` and extract fields using a regular expression.

* Input

```bash
echo '127.0.0.1 - - [10/Aug/2017:14:57:51 +0800] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"' >> /home/test-log/reg.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/reg.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: ([\d\.]+) \S+ \S+ \[(\S+) \S+\] \"(\w+) ([^\\"]*)\" ([\d\.]+) (\d+) (\d+) (\d+|-) \"([^\\"]*)\" \"([^\\"]*)\"
    Keys:
      - ip
      - time
      - method
      - url
      - request_time
      - request_length
      - status
      - length
      - ref_url
      - browser
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "ip": "127.0.0.1",
    "time": "10/Aug/2017:14:57:51",
    "method": "POST",
    "url": "/PutData?Category=YunOsAccountOpLog",
    "request_time": "0.024",
    "request_length": "18204",
    "status": "200",
    "length": "37",
    "ref_url": "-",
    "browser": "aliyun-sdk-java"
}
```
