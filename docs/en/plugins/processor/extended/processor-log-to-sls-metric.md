# Convert logs to SLS metrics

## Overview

`processor_log_to_sls_metric` extracts metric names, labels, values, and timestamps from log fields to create gauges.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| To metrics | Pass through | Pass through |

> Converts log events to metric events by parsing name, label, value, and time fields into models.Metric. Logs with validation errors or no metric fields are dropped. Existing metrics and spans pass through unchanged.

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use iLogtail v1.7.1 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `processor_log_to_sls_metric`. |
| MetricTimeKey | string | No | Name of the timestamp field. Defaults to the event time. Use a 10-, 13-, 16-, or 19-digit Unix timestamp for seconds, milliseconds, microseconds, or nanoseconds respectively. |
| MetricLabelKeys | string array | Conditional | Log fields to use as labels. They must exist, have names matching `^[a-zA-Z_][a-zA-Z0-9_]*$`, and cannot be named `__labels__`. The processor also parses existing labels in `__labels__`. |
| MetricValues | `map[string]string` | Yes | Each entry gives two **field names**. The key identifies the field holding the metric name, and the value identifies the numeric field. Metric names must match `^[a-zA-Z_:][a-zA-Z0-9_:]*$`. Values must parse as floating-point numbers. |
| CustomMetricLabels | `map[string]string` | Conditional | Static labels to append. Keys follow the same rules as `MetricLabelKeys`. Values must be strings, for example `status: "200"`. |
| IgnoreError | bool | No | Suppress conversion warnings. Defaults to `false`. Invalid logs are still dropped. |

The plugin validates `MetricValues` for the whole log. If any pair is incomplete, any metric name is invalid, or any value fails to parse, the log produces no metrics.

Specify at least one of `MetricLabelKeys` and `CustomMetricLabels`. Label values cannot contain a pipe character or `#$#`. Use separate fields for timestamps, labels, metric names, and values. Avoid request IDs and full URLs as labels.

## Examples

Extract the response size from each request log and use the HTTP method and status code as labels. Create the directory first.

* Input

```bash
printf '%s\n' 'http_response_bytes GET 404 153' >> /home/test-log/nginx.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/nginx.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\w+) (\w+) (\d{3}) (\d+)$'
    Keys: [metric_name, method, status, bytes]
  - Type: processor_log_to_sls_metric
    MetricLabelKeys: [method, status]
    MetricValues:
      metric_name: bytes
    CustomMetricLabels:
      source: nginx
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output excerpt

```json
{
  "eventType": "metric",
  "name": "http_response_bytes",
  "metricType": "Gauge",
  "tags": {"method":"GET","status":"404","source":"nginx"},
  "value": 153
}
```
