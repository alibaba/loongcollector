# Anchor parsing

## Overview

`processor_anchor` extracts text between start and end anchors in a source field and writes the result to a new log field. It can also expand a JSON substring into multiple fields. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/anchor/anchor.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Extracts fields from SourceKey in each log event using start and end anchors. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --------------- | ---------------- | -------- | ---------------------------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_anchor`. |
| SourceKey | string | Yes | Name of the source field. Must be a nonempty string. |
| Anchors | Array of objects | Yes | Array of anchor configurations, each defining one extraction rule. See the table below. |
| NoKeyError | bool | No | Whether to warn if `SourceKey` is missing. Defaults to `false`. |
| NoAnchorError | bool | No | Warn when the start or end anchor is missing. The default `false` suppresses these warnings. |
| KeepSource | bool | No | Defaults to `false`. After reading the source field, the processor deletes it before attempting extraction. It does not restore the original if no anchor matches or JSON parsing fails. Set to `true` to keep the field. |

Each object in the `Anchors` array supports the following fields.

| Parameter | Type | Required | Description |
| --------------- | ------ | -------- | -------------------------------------------------------------------------------------------------------------------------- |
| Start | string | No | Start after this anchor. If omitted or empty, start at the beginning of the field. |
| Stop | string | No | Stop before this anchor. If omitted or empty, read to the end of the field. |
| FieldName | string | Yes | Destination field name. Used as a prefix for expanded fields when `FieldType` is `json`. |
| FieldType | string | No | Type of the extracted value, either `string` or `json`. Defaults to `string`. |
| ExpondJSON | bool | No | Expand objects recursively when `FieldType: json`. The default `false` still extracts top-level keys and stores nested objects as strings. |
| IgnoreJSONError | bool | No | Suppress JSON parsing warnings. Defaults to `false`. |
| ExpondConnecter | string | No | Separator between the prefix and child keys during JSON expansion. Defaults to `_`. |
| MaxExpondDepth | int | No | Maximum expansion depth. The default `0` corresponds to 100 levels internally. Set to `1` to extract only the first level, even with `ExpondJSON` set to `true`. |

The plugin uses the exact spellings `Expond` and `Connecter`. For example, with `FieldName: payload` and the default separator, `{"user":{"id":1}}` produces `payload_user` by default. Enable recursive expansion and allow at least two levels to extract `payload_user_id`.

Warnings about missing anchors or JSON parsing errors may include the original message. Restrict access to runtime logs and redact them before sharing.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `test.log` from `/home/test-log/` and use anchors in `content` to extract `time` and `level`.

* Input

```bash
echo 'time:2022-07-09 level:error msg:hello' >> /home/test-log/test.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_anchor
    SourceKey: content
    KeepSource: true
    Anchors:
      - Start: "time:"
        Stop: " level:"
        FieldName: time
        FieldType: string
      - Start: "level:"
        Stop: " msg:"
        FieldName: level
        FieldType: string
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "time:2022-07-09 level:error msg:hello",
    "time": "2022-07-09",
    "level": "error"
}
```
