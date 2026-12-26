# Native delimiter parser

## Overview

`processor_parse_delimiter_native` extracts fields from delimited text in an event.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `processor_parse_delimiter_native`. |
| SourceKey | string | Yes | / | Name of the source field. |
| Separator | string | Yes | / | Nonempty delimiter string of up to 4 bytes. Use `\t` for a tab. |
| Quote | string | No | `"` | Quoting requires a single-byte delimiter. The default is a double quote. Specify a single byte to override it. If the quote equals the delimiter, quote parsing is disabled. |
| Keys | []string | Yes | / | Nonempty list of field names in column order. In `discard` mode, use `_` to skip the corresponding column. |
| AllowingShortenedFields | bool | No | true | Allow fewer columns than entries in Keys. If disabled, too few columns cause parsing to fail. |
| OverflowedFieldsTreatment | string | No | extend | How to handle extra columns. The `extend` mode creates a separate field for each extra column, `keep` combines them into one field, and `discard` drops them. Generated names use the original zero-based column index, as shown below. |
| KeepingSourceWhenParseFail | bool | No | false | Keep the source field if parsing fails. |
| KeepingSourceWhenParseSucceed | bool | No | false | Keep the source field if parsing succeeds. |
| RenamedSourceKey | string | No | Empty | Name to use for a retained source field. Defaults to the original name. |
| CopingRawLog | bool | No | false | For compatibility with older configurations. When parsing fails and the source field is retained, this option also copies the original to `__raw_log__`. Use `KeepingSourceWhenParseFail` in new configurations. |

For example, with `Keys: [first, second]` and `Separator: ","`, the first two columns of `a,b,c,d` go into `first` and `second`. With `extend`, the plugin also creates `__column2__` and `__column3__` with values `c` and `d` respectively. With `keep`, it creates only one additional field, `__column2__`, containing `,c,d` including the leading delimiter. With `discard`, only the first two columns remain.

The default for `KeepingSourceWhenParseFail` is `false`. A parsing failure removes the source field. If this was the only field, the whole event may be dropped. For troubleshooting, temporarily set `KeepingSourceWhenParseFail: true` and inspect the unparsed input before deciding what to retain. Protect any output that could contain sensitive raw data.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read the delimited file `/home/test-log/delimiter.log`, extract the fields, and write the results to stdout.

* Input

```plain
127.0.0.1,07/Jul/2022:10:43:30 +0800,POST,PutData?Category=YunOsAccountOpLog,0.024,18204,200,37,-,aliyun-sdk-java
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/delimiter.log
processors:
  - Type: processor_parse_delimiter_native
    SourceKey: content
    Separator: ','
    Quote: '"'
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
    "time": "07/Jul/2022:10:43:30 +0800",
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
