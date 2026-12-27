# Native JSON parser

## Overview

`processor_parse_json_native` extracts log fields from a JSON object in the specified field. It stores nested objects and arrays as JSON strings.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.1.5 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `processor_parse_json_native`. |
| SourceKey | string | Yes | / | Name of the source field. |
| KeepingSourceWhenParseFail | bool | No | false | Keep the source field if parsing fails. |
| KeepingSourceWhenParseSucceed | bool | No | false | Keep the source field if parsing succeeds. |
| RenamedSourceKey | string | No | Empty | Name to use for a retained source field. Defaults to the original name. |
| CopingRawLog | bool | No | false | For compatibility with older configurations. When parsing fails and the source field is retained, this option also copies the original to `__raw_log__`. Use `KeepingSourceWhenParseFail` in new configurations. |

The default for `KeepingSourceWhenParseFail` is `false`. A parsing failure removes the source field. If this was the only field, the whole event may be dropped. For troubleshooting, temporarily set `KeepingSourceWhenParseFail: true` and inspect the unparsed input before deciding what to retain. Protect any output that could contain sensitive raw data.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read the JSON file `/home/test-log/json.log`, extract fields from each record, and write the results to standard output.

* Input

```json
{"url": "POST /PutData?Category=YunOsAccountOpLog HTTP/1.1", "ip": "10.200.98.220", "user-agent": "aliyun-sdk-java", "request": {"status": "200", "latency": "18204"}, "time": "07/Jul/2022:10:30:28"}
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/json.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "url": "POST /PutData?Category=YunOsAccountOpLog HTTP/1.1",
    "ip": "10.200.98.220",
    "user-agent": "aliyun-sdk-java",
    "request": "{\"status\":\"200\",\"latency\":\"18204\"}",
    "time": "07/Jul/2022:10:30:28"
}
```
