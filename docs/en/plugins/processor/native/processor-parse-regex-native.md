# Native regular expression parser

## Overview

`processor_parse_regex_native` uses a regular expression to extract new fields from a field in an event.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v2.0.0 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `processor_parse_regex_native`. |
| SourceKey | string | Yes | / | Name of the source field. |
| Regex | string | Yes | None | A Boost regular expression that matches the entire field value. Put each value to extract in a capture group. |
| Keys | []string | Yes | None | Field names in capture group order. Parsing generally fails if the pattern has fewer capture groups than names. When the pattern is exactly `(.*)`, the parser captures the entire line. Specify only one field name. |
| KeepingSourceWhenParseFail | bool | No | false | Keep the source field if parsing fails. |
| KeepingSourceWhenParseSucceed | bool | No | false | Keep the source field if parsing succeeds. |
| RenamedSourceKey | string | No | Empty | Name to use for a retained source field. Defaults to the original name. |
| CopingRawLog | bool | No | false | For compatibility with older configurations. When parsing fails and the source field is retained, this option also copies the original to `__raw_log__`. Use `KeepingSourceWhenParseFail` in new configurations. |

The default for `KeepingSourceWhenParseFail` is `false`. A parsing failure removes the source field. If this was the only field, the whole event may be dropped. For troubleshooting, temporarily set `KeepingSourceWhenParseFail: true` and inspect the unparsed input before deciding what to retain. Protect any output that could contain sensitive raw data.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read `/home/test-log/reg.log`, extract fields with a regular expression, and write the results to standard output.

* Input

```plain
127.0.0.1 - - [07/Jul/2022:10:43:30 +0800] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/reg.log
processors:
  - Type: processor_parse_regex_native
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
    "time": "07/Jul/2022:10:43:30",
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
