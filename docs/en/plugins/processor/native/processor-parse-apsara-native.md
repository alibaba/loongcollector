# Native Apsara parser

## Overview

`processor_parse_apsara_native` parses Apsara log lines. It extracts the timestamp, level, thread, file, and line number and writes the remaining `key:value` fields to the event.

See the [ProcessorParseApsaraNative.cpp source code](https://github.com/alibaba/loongcollector/blob/main/core/plugin/processor/ProcessorParseApsaraNative.cpp).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.1.4 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `processor_parse_apsara_native`. |
| SourceKey | string | Yes | / | Name of the source field containing one complete Apsara log line. |
| Timezone | string | No | Empty | Log time zone in `GMT+HH:MM` or `GMT-HH:MM` format. |
| KeepingSourceWhenParseFail | bool | No | false | Keep the source field if parsing fails. |
| KeepingSourceWhenParseSucceed | bool | No | false | Keep the source field if parsing succeeds. |
| RenamedSourceKey | string | No | `SourceKey` | Name to use when retaining the source field. Defaults to SourceKey. |
| CopingRawLog | bool | No | false | For compatibility with older configurations. When parsing fails and the source field is retained, this option also copies the original to `__raw_log__`. Use `KeepingSourceWhenParseFail` in new configurations. |

## Output fields

The plugin sets the event time from the beginning of the line and writes `microtime` as a Unix timestamp in microseconds. The header level, thread, file name, and line number map to `__LEVEL__`, `__THREAD__`, `__FILE__`, and `__LINE__` respectively. Tabs separate the remaining fields, and a colon separates each key and value.

By default, the plugin removes the source field on failure. If no other usable fields remain, the entire event is dropped. Enable `KeepingSourceWhenParseFail` to diagnose formatting issues.

## Example

Load the following configuration before running the example command. The `printf` command writes actual tabs and the current UTC time so that a fixed historical date does not trigger old-log filtering.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-apsara.log
processors:
  - Type: processor_parse_apsara_native
    SourceKey: content
    Timezone: GMT+00:00
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

```bash
printf '[%s.123456]\t[INFO]\t[17283]\t[main.cpp:123]\tkey1:val1\tkey2:val2\n' "$(date -u '+%Y-%m-%d %H:%M:%S')" >> /tmp/loongcollector-apsara.log
```

Check stdout for the following fields. The `microtime` value varies with the input time. Its last six digits are `123456` in this example.

```json
{
  "__LEVEL__": "INFO",
  "__THREAD__": "17283",
  "__FILE__": "main.cpp",
  "__LINE__": "123",
  "key1": "val1",
  "key2": "val2"
}
```
