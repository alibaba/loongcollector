# Native regular expression filter

## Overview

`processor_filter_regex_native` filters events by field content.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v2.0.4 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `processor_filter_regex_native`. |
| ConditionExp | object | No | None | Experimental condition expression supporting `and`, `or`, `not`, and `regex`. For example, use `{"operator":"and","operands":[{"key":"k1","type":"regex","exp":"v1"},{"key":"k2","type":"regex","exp":"v2"}]}`. |
| FilterKey | []string | Conditional | Empty | Specify the fields to filter when using paired lists. All field conditions must match. |
| FilterRegex | []string | Conditional | Empty | Specify together with `FilterKey`. Both lists must be nonempty, have equal length, and correspond by position. |
| Include | map[string]string | No | Empty | Map field names to regular expressions. All conditions must match. |
| DiscardingNonUTF8 | bool | No | false | Replace invalid UTF-8 bytes with spaces in both keys and values. |

Use only one set of filter rules at a time. The plugin first checks `ConditionExp`, then the paired `FilterKey` and `FilterRegex` lists, and finally `Include`. With no rules, all events pass. Boost regular expressions must match the full value. For example, use `.*error.*` to match a value containing `error`. The `DiscardingNonUTF8` setting acts independently on events that pass the filter.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read `/home/test-log/reg.log` and extract fields with a regular expression. Keep only records with method POST or PUT and status 200, then write the results to stdout.

* Input

```plain
127.0.0.1 - - [07/Jul/2022:10:43:30 +0800] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"
127.0.0.1 - - [07/Jul/2022:10:44:30 +0800] "Get /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"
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
  - Type: processor_filter_regex_native
    FilterKey:
      - method
      - status
    FilterRegex:
      - ^(POST|PUT)$
      - ^200$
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
