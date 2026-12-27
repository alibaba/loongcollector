# Extract millisecond timestamps and keep the original log

[Chinese version](high-resolution-time-raw-log.md)

## Description

This example parses the local time at the start of each line as UTC+8, sets the event time, and writes Unix time in milliseconds as a string to `precise_timestamp`. The `messages` field keeps the original text for comparison.

The [time parser](../../docs/en/plugins/processor/extended/processor-strptime.md) uses `%f` for fractional seconds. `UTCOffset` takes a value in seconds, so `28800` means UTC+8. `global.EnableTimestampNanosecond` determines whether the event time retains fractional seconds. `PreciseTimestampUnit` independently sets the unit of the additional field.

### Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/precise.log`. End the last line with a newline.

```text
2023-06-30 15:06:14.812 INFO [pool-1-thread-2] HttpServer:27 - Request 1 handled
```

### Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). The event `timestamp` is `1688108774812000000` in Unix nanoseconds.

```json
{
  "messages": "2023-06-30 15:06:14.812 INFO [pool-1-thread-2] HttpServer:27 - Request 1 handled",
  "time": "2023-06-30 15:06:14.812",
  "precise_timestamp": "1688108774812"
}
```

## Collection configuration

```yaml
enable: true
global:
  EnableTimestampNanosecond: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/precise.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3}) .*$'
    Keys: [time]
    KeepingSourceWhenParseFail: true
    KeepingSourceWhenParseSucceed: true
    RenamedSourceKey: messages
  - Type: processor_strptime
    SourceKey: time
    Format: "%Y-%m-%d %H:%M:%S.%f"
    AdjustUTCOffset: true
    UTCOffset: 28800
    EnablePreciseTimestamp: true
    PreciseTimestampUnit: ms
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

To send data to SLS, check the time range the destination accepts and configure the target resources in the [output plugin](../../docs/en/plugins/flusher/native/flusher-sls.md). Use the historical sample for local testing and logs with current timestamps to verify remote writes.
