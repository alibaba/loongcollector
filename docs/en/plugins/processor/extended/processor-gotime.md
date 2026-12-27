# Gotime

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Parses a timestamp in each log event using a Go time layout. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.7.1 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| - | - | - | - |
| Type | string | Yes | Set to `processor_gotime`. |
| SourceKey | string | Yes | Source field name. |
| SourceFormat | string | Yes | Go time layout, or one of `seconds`, `milliseconds`, `microseconds`, and `nanoseconds` to parse a decimal integer timestamp in the corresponding unit. |
| SourceLocation | int | No | Source UTC offset in whole hours. Defaults to the process's local time zone. Use `0` for UTC. Ignored for integer timestamps. |
| DestKey | string | Yes | Field name for the formatted time. To preserve the original value, use a name different from `SourceKey`. |
| DestFormat | string | Yes | Go time layout for the formatted output. Input unit names such as `milliseconds` are unsuitable as output layouts. |
| DestLocation | int | No | Output UTC offset in whole hours. Defaults to the process's local time zone. For example, `8` means UTC+8. |
| SetTime | bool | No | The default `true` sets the event timestamp to the parsed time. Set to `false` to create only the destination field. |
| KeepSource | bool | No | Defaults to `true`, which retains the source field. |
| NoKeyError | bool | No | Warn if the source field is missing. Defaults to `true`. |
| AlarmIfFail | bool | No | Keep the default `true` to warn on parsing failures and stop time processing for the event. With `false`, processing continues after a parsing error and may set an incorrect timestamp, create the destination field, or delete the source field. |

`global.EnableTimestampNanosecond` controls whether the event timestamp retains subsecond precision. It defaults to `false`. See [collection configurations](../../../configuration/collection-config.md).

[Go time layouts](https://pkg.go.dev/time#Layout) use a reference time to specify date and time components, for example `2006-01-02 15:04:05`. The constants below illustrate layouts. Enter the quoted layout string in your configuration.

```go
const (
 ANSIC       = "Mon Jan _2 15:04:05 2006"
 UnixDate    = "Mon Jan _2 15:04:05 MST 2006"
 RubyDate    = "Mon Jan 02 15:04:05 -0700 2006"
 RFC822      = "02 Jan 06 15:04 MST"
 RFC822Z     = "02 Jan 06 15:04 -0700" // RFC822 with numeric zone
 RFC850      = "Monday, 02-Jan-06 15:04:05 MST"
 RFC1123     = "Mon, 02 Jan 2006 15:04:05 MST"
 RFC1123Z    = "Mon, 02 Jan 2006 15:04:05 -0700" // RFC1123 with numeric zone
 RFC3339     = "2006-01-02T15:04:05Z07:00"
 RFC3339Nano = "2006-01-02T15:04:05.999999999Z07:00"
 Kitchen     = "3:04PM"
 // Handy time stamps.
 Stamp      = "Jan _2 15:04:05"
 StampMilli = "Jan _2 15:04:05.000"
 StampMicro = "Jan _2 15:04:05.000000"
 StampNano  = "Jan _2 15:04:05.000000000"
 DateTime   = "2006-01-02 15:04:05"
 DateOnly   = "2006-01-02"
 TimeOnly   = "15:04:05"
)
```

## Examples

Collect `simple.log` from `/home/test-log/` and parse the timestamp according to the configured settings.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/simple.log
processors:
  - Type: processor_gotime
    SourceKey: "content"
    SourceFormat: "2006-01-02 15:04:05"
    SourceLocation: 8
    DestKey: "d_key"
    DestFormat: "2006/01/02 15:04:05"
    DestLocation: 9
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Input

```bash
echo "2006-01-02 15:04:05" >> /home/test-log/simple.log
```

* Output

```json
{
    "content":"2006-01-02 15:04:05",
    "d_key":"2006/01/02 16:04:05"
}
```
