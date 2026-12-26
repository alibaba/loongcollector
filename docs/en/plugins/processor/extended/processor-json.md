# Json

## Overview

`processor_json` parses JSON logs and adds the extracted fields to the log event.

If this is the first parser and you want native processing, consider the [native JSON parser](../native/processor-parse-json-native.md).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.8.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ---------------------- | ------- | ---- | ------------------------------------------------- |
| Type | string | Yes | Set to `processor_json`. |
| SourceKey | string | Yes | Source field name |
| NoKeyError | bool | No | Report an error if the field is missing. Defaults to true. |
| ExpandDepth | int | No | JSON expansion depth. The default 0 imposes no limit. A value of 1 expands only the current level. |
| ExpandConnector | string | No | Separator for expanded keys. May be empty. Defaults to an underscore (\_). |
| Prefix | string | No | Prefix added to expanded field names. Defaults to an empty string. |
| KeepSource | bool | No | The default `true` preserves the source field. Set to `false` to remove it on success. If an extracted field has the same name as the source, it overwrites the original value. |
| UseSourceKeyAsPrefix | bool | No | Prefix all expanded JSON field names with the source field name. Defaults to false. |
| KeepSourceIfParseError | bool | No | Applies only when `KeepSource` is `false`. Keep the source field on parsing errors. Defaults to `true`. |
| IgnoreFirstConnector | bool | No | Omit the separator before the first field name. Defaults to `false`. For example, with `ExpandConnector` set to `.` and no prefix, `{"a":{"b":1}}` produces `.a.b` by default. Set this option to `true` to produce `a.b`. |
| ExpandArray | bool | No | Defaults to `false`. Set to `true` to expand arrays inside objects into indexed keys such as `items[0]`. Use a JSON object at the root. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Collect `json.log` from `/home/test-log/` and parse it as JSON.

* Input

```bash
echo '{"key1": 123456, "key2": "abcd"}' >> /home/test-log/json.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/json.log
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: false
    ExpandDepth: 1
    ExpandConnector: ""
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "key1": "123456",
    "key2": "abcd"
}
```
