# Filter by field name

## Overview

`processor_filter_key_regex` filters logs by applying regular expressions to field names. A log must satisfy all `Include` conditions and none of the `Exclude` conditions. Regular expressions can match substrings by default. Use `^` to match from the beginning of a field name. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/filter/keyregex/processor_filter_key_regex.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Filters log events by field name. Drops nonmatching logs and passes metrics and spans through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ------- | ---------- | -------- | ------------------------------------------------------------------------------------------------ |
| Type | string | Yes | Set to `processor_filter_key_regex`. |
| Include | string array | No | Keep a log only if each regular expression in this list matches at least one field name. No restriction by default. |
| Exclude | string array | No | Drop a log if any field name matches any regular expression in this list. No exclusions by default. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read `test.log` from `/home/test-log/` and keep only logs with at least one field name starting with `key`.

* Input

```bash
echo '{"key1":"a","key2":"b"}' >> /home/test-log/test.log
echo '{"other":"c"}' >> /home/test-log/test.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: false
    ExpandDepth: 1
    ExpandConnector: ""
  - Type: processor_filter_key_regex
    Include:
      - "^key"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "key1": "a",
    "key2": "b"
}
```

> Only the first log, containing `key1` and `key2`, satisfies Include. The second log contains only `other` and is dropped.
