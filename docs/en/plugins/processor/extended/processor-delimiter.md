# Delimiter

## Overview

`processor_split_char` splits logs on a single byte. With quoting enabled, quoted fields may contain the delimiter.

`processor_split_string` splits logs on a string. It supports multibyte delimiters such as Chinese punctuation and does not interpret quotes.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Both processor_split_char and processor_split_string split fields within each log event and emit log events. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

### `processor_split_char` settings

| Parameter | Type | Required | Description |
| ------------ | -------- | ---- | ---------------------------------------- |
| Type | string | Yes | Set to `processor_split_char`. |
| SourceKey | string | No | Name of the source field. If omitted, the processor reads the first content field. Specify a name for logs with several fields to avoid relying on field order. |
| SplitSep | string | No | Single-byte delimiter. Defaults to the newline character `\n`. An example in YAML is `"\u0001"`. |
| SplitKeys | []string | Yes | Field names in split order, for example `["ip", "time", "method"]`. |
| QuoteFlag | bool | No | Recognize quoted fields. Defaults to `false`. |
| Quote | string | Conditional | When `QuoteFlag` is enabled, specify the quote character explicitly, for example `Quote: '"'`. The processor uses only the first byte. It does not assume a double quote if omitted. |
| PreserveOthers | bool | No | Write the remaining content to `_split_preserve_`. Defaults to `true`. |
| NoKeyError | bool | No | Warn if the source field is missing. Defaults to `false`. |
| NoMatchError | bool | No | Warn if there are fewer fields than entries in `SplitKeys`. Defaults to `false`. |
| KeepSource | bool | No | Keep the source field. Defaults to `false`. |
| KeepSourceIfParseError | bool | No | Defaults to `true`, which keeps the source field on parsing errors. A split with too few fields still counts as successful, so this setting does not preserve the source in that case. |

### `processor_split_string` settings

| Parameter | Type | Required | Description |
| --------------- | -------- | ---- | ----------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_split_string`. |
| SourceKey | string | No | Name of the source field. If omitted, the processor reads the first content field. Specify a name for logs with several fields to avoid relying on field order. |
| SplitSep | string | No | Delimiter string. Defaults to the newline character `\n`. Supports multibyte characters and strings, for example `"\u0001\u0002"`. |
| SplitKeys | []string | Yes | Field names in split order, for example `["ip", "time", "method"]`. |
| PreserveOthers | bool | No | Keep content beyond the number of entries in `SplitKeys`. Defaults to `true`. The remaining content is written to `_split_preserve_` by default. |
| ExpandOthers | bool | No | Defaults to `false`. Enable to create separate fields for extra values. This requires `PreserveOthers` to be `true`. |
| ExpandKeyPrefix | string | No | Prefix for expanded field names, followed by an index starting at 1. For example, `expand_` produces `expand_1` and `expand_2`. |
| NoKeyError | bool | No | Warn if the source field is missing. Defaults to `false`. |
| NoMatchError | bool | No | Warn if there are fewer fields than entries in `SplitKeys`. Defaults to `false`. |
| KeepSource | bool | No | Keep the source field. Defaults to `false`. |

If there are too few fields, both plugins still write the fields they found and delete the source field by default. Set `KeepSource: true` to inspect the original log. Use `PreserveOthers` to control how extra content is handled. If warnings are enabled, runtime logs may contain original field values.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read `delimiter.log` from `/home/test-log/` and extract fields using the pipe character `|` as the delimiter.

* Input

```bash
echo "127.0.0.1|10/Aug/2017:14:57:51 +0800|POST|PutData?Category=YunOsAccountOpLog|0.024|18204|200|37|-|aliyun-sdk-java" >> /home/test-log/delimiter.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/delimiter.log
processors:
  - Type: processor_split_char
    SourceKey: content
    SplitSep: "|"
    SplitKeys:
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
    "time": "10/Aug/2017:14:57:51 +0800",
    "method": "POST",
    "url": "PutData?Category=YunOsAccountOpLog",
    "request_time": "0.024",
    "request_length": "18204",
    "status": "200",
    "length": "37",
    "ref_url": "-",
    "browser": "aliyun-sdk-java"
}
```
