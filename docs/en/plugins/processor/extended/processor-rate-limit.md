# Rate limit logs

## Overview

`processor_rate_limit` limits logs with a token bucket. Each bucket starts full. Each accepted log consumes a token, and tokens are replenished continuously at the configured rate. Incoming logs are dropped when insufficient tokens are available.

With `Fields: [ip]` and `Limit: "10/s"`, requests from the same IP share a bucket. After an idle period, the bucket can allow a burst of up to ten logs, followed by additional logs as tokens refill. More than ten logs can pass in a given second.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Limits log events per key and drops logs that exceed the limit. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v2.0.4 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| ---------------------- | ------- | ------------------------------------------------- |
| Type | string, required | Set to `processor_rate_limit`. |
| Fields | []string, `[]` | Field names are sorted lexicographically. The field values are then joined with `_` to form the bucket key. Missing fields contribute empty strings. If values contain `_`, different combinations may share a bucket. Omit this setting to share one bucket across all logs. |
| Limit | string, required | Use `count/unit` with `s`, `m`, or `h` for seconds, minutes, or hours respectively. The count sets the bucket capacity and must be at least 1. For one log per minute, use `1/m`. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

* Input

Write these three logs in succession. If all three arrive before a token is replenished, only the first passes. Longer write or processing intervals may allow more logs through.

```bash
echo '{"ip": "10.**.**.**", "method": "POST", "browser": "aliyun-sdk-java"}' >> /home/test-log/processor-rate-limit.log
echo '{"ip": "10.**.**.**", "method": "POST", "browser": "aliyun-sdk-java"}' >> /home/test-log/processor-rate-limit.log
echo '{"ip": "10.**.**.**", "method": "POST", "browser": "aliyun-sdk-java"}' >> /home/test-log/processor-rate-limit.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-rate-limit.log
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: false
    ExpandDepth: 1
    ExpandConnector: ""
  - Type: processor_rate_limit
    Fields:
      - "ip"
    Limit: "1/s"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
  "browser": "aliyun-sdk-java",
  "ip": "10.**.**.**",
  "method": "POST"
}
```
