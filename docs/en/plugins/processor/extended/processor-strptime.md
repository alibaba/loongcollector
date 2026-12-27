# Parse log timestamps with strptime

## Overview

`processor_strptime` extracts the log timestamp from a specified field using [Linux strptime](https://man7.org/linux/man-pages/man3/strptime.3.html) syntax.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Parses the timestamp in each log event with strptime. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.7.0 or later.

## Configuration parameters

| Parameter | Type | Required | Parameter reference |
| ---------------------- | ------ | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_strptime`. |
| SourceKey | string | No | Field containing the timestamp. An omitted or empty value selects `time`. |
| Format | string | Yes | Format to use when parsing the specified field. |
| AdjustUTCOffset | bool | No | Defaults to `false`. When the input has no time zone and the format is not `%s`, the plugin uses the local UTC offset at process initialization. Set to `true` and configure `UTCOffset` to specify a fixed offset. |
| UTCOffset | int | No | Offset from UTC in seconds, from -43200 to 50400. For example, `28800` means UTC+8. |
| AlarmIfFail | bool | No | Warn on parsing failure. Defaults to true. |
| KeepSource | bool | No | Keep the source fields. Defaults to true. |
| EnablePreciseTimestamp | bool | No | Defaults to `false`. Enable to also write the parsed Unix timestamp as a decimal string in the field specified by `PreciseTimestampKey`. |
| PreciseTimestampKey | string | No | Field for the high-precision timestamp. Defaults to precise_timestamp. |
| PreciseTimestampUnit | string | No | Unit of the extra field. Choose `ms` (milliseconds), `us` (microseconds), or `ns` (nanoseconds). An omitted or unrecognized value selects `ms`. |

* When parsing a timestamp containing `%z` or a Unix timestamp with `%s`, omit the extra fixed offset to avoid adjusting the time twice.
* `Format: "%s"` uses only the first 10 bytes. Verify that the input is a 10-digit timestamp in seconds. Shorter input may fail, and longer input loses trailing digits. Use [`processor_gotime`](processor-gotime.md) with the appropriate unit for integer timestamps in milliseconds, microseconds, or nanoseconds.
* [`global.EnableTimestampNanosecond`](../../../configuration/collection-config.md) controls subsecond precision in the event timestamp. It is off by default and independent of the extra high-precision timestamp field.

## Example

### Example 1

Parse `log_time` as the log timestamp with `%Y/%m/%d %H:%M:%S`. This example assumes that the machine's local time zone is UTC+8.

The configuration and resulting fields are shown below.

* Input

```json
{"log_time": "2016/01/02 12:59:59"}
```

* Configuration

```yaml
processors:
  - Type: processor_strptime
    SourceKey: log_time
    Format: "%Y/%m/%d %H:%M:%S"
```

* Expected output

```json
{
    "log_time": "2016/01/02 12:59:59",
    "Log.Time": 1451710799
}
```

The example uses `Log.Time` to represent the parsed event timestamp.

### Example 2

Use the format from Example 1 and set the log time zone to UTC+7 in the configuration.

The configuration and resulting fields are shown below.

* Input

```json
{"log_time": "2016/01/02 12:59:59"}
```

* Configuration

```yaml
processors:
  - Type: processor_strptime
    SourceKey: log_time
    Format: "%Y/%m/%d %H:%M:%S"
    AdjustUTCOffset: true
    UTCOffset: 25200
```

* Expected output

```json
{
    "log_time": "2016/01/02 12:59:59",
    "Log.Time": 1451714399
}
```

The example uses `Log.Time` to represent the timestamp adjusted for UTC+7.
