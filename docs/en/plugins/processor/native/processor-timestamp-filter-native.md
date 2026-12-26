# Native timestamp filter

## Overview

`processor_timestamp_filter_native` filters logs by the event timestamp or a Unix timestamp in the specified field. It keeps events within the inclusive range. It also keeps events when the field is missing or its value cannot be parsed.

See the source in [ProcessorTimestampFilterNative.cpp](https://github.com/alibaba/loongcollector/blob/main/core/plugin/processor/ProcessorTimestampFilterNative.cpp).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.2.6 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `processor_timestamp_filter_native`. |
| SourceKey | string | No | `""` | Leave empty to use the event timestamp. Specify a field name to read an integer Unix timestamp from that field. |
| TimestampPrecision | string | No | `"second"` | Unit for the field value and both bounds. Use `second`, `millisecond`, or `nanosecond`. Invalid values fall back to seconds. |
| UpperBound | int64 | No | No upper bound | Inclusive upper bound. Omit it or use zero or a negative value to disable the upper limit. |
| LowerBound | int64 | No | 0 | Inclusive lower bound. Negative values are allowed. |

## Usage

1. **Timestamp source**. Leave `SourceKey` empty to read the event timestamp directly. Setting it explicitly to `__time__` looks for an ordinary log field named `__time__`. The filter leaves the timestamp unchanged.
2. **Precision**. Comparisons in seconds ignore fractional seconds. For milliseconds and nanoseconds, the filter converts the bounds and timestamp to nanoseconds before comparing them. Make sure the results fit in a signed 64-bit integer.
3. **Boundaries**. When `TimestampPrecision` is `millisecond`, `UpperBound: 1705287000000` includes an event exactly at the start of that millisecond. An event with a timestamp one nanosecond later is dropped. To include the entire last millisecond, use nanosecond precision and set the upper bound to `1705287000000999999`.
4. **Errors**. To drop logs with missing or malformed time fields, validate the fields before running this processor.

## Examples

### Example 1. Filter by event timestamp

This example uses fixed historical timestamps. Write all three input lines to `/home/test-log/app.log` before saving the configuration in `conf/onetime_pipeline_config/local/` so the age check for continuous collection does not discard the events before filtering. The parser uses UTC. The filter keeps both boundary events at 10:00:00 and 10:05:00.

* Input

```plain
2024-01-15 10:00:00 [INFO] Application started
2024-01-15 10:05:00 [INFO] Processing request
2024-01-15 10:10:00 [INFO] Request completed
```

* Collection configuration

```yaml
enable: true
global:
  ExcutionTimeout: 600
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /home/test-log/app.log
processors:
  - Type: processor_parse_timestamp_native
    SourceKey: content
    SourceFormat: '%Y-%m-%d %H:%M:%S'
    SourceTimezone: GMT+00:00
  - Type: processor_timestamp_filter_native
    LowerBound: 1705312800
    UpperBound: 1705313100
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

This excerpt shows the content bytes as text. The filter uses seconds and standard output shows event timestamps in nanoseconds.

```json
{"content":"2024-01-15 10:00:00 [INFO] Application started","timestamp":1705312800000000000}
{"content":"2024-01-15 10:05:00 [INFO] Processing request","timestamp":1705313100000000000}
```

### Example 2. Filter by a timestamp field

Collect logs and filter them by a timestamp field.

* Input

After loading the configuration, append the following data to `/home/test-log/events.log`, one JSON object per line (NDJSON).

```json
{"event_sec": "1705286400", "message": "Event 1", "severity": "INFO"}
{"event_sec": "1705287000", "message": "Event 2", "severity": "INFO"}
{"event_sec": "1705287600", "message": "Event 3", "severity": "INFO"}
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/events.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
  - Type: processor_timestamp_filter_native
    SourceKey: event_sec
    TimestampPrecision: second
    LowerBound: 1705286400
    UpperBound: 1705287000
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

Only the application fields from the two matching events are shown. The filter compares `event_sec` and preserves each event's own timestamp.

```json
{
    "event_sec": "1705286400",
    "message": "Event 1",
    "severity": "INFO"
}

{
    "event_sec": "1705287000",
    "message": "Event 2",
    "severity": "INFO"
}
```

### Example 3. Filter by a millisecond timestamp

After loading the configuration, append both lines to `/home/test-log/ms-events.log`. The two millisecond timestamps match the lower and upper bounds exactly.

* Input

```json
{"ts": "1705286400000", "message": "Event with millisecond timestamp"}
{"ts": "1705287000000", "message": "Event with millisecond timestamp 2"}
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/ms-events.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
  - Type: processor_timestamp_filter_native
    SourceKey: ts
    TimestampPrecision: millisecond
    LowerBound: 1705286400000
    UpperBound: 1705287000000
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "ts": "1705286400000",
    "message": "Event with millisecond timestamp"
}

{
    "ts": "1705287000000",
    "message": "Event with millisecond timestamp 2"
}
```
