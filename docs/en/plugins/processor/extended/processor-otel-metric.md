# Parse OTLP metrics

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| To metrics | Pass through | Pass through |

> Parses OTLP data in a log field and emits metric events grouped by Scope within each Resource. Existing metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.8.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `processor_otel_metric`. |
| SourceKey | string | Yes | Log field containing OTLP data as a string or a byte sequence. |
| Format | string | Yes | Input encoding and structure. Use `json` for a complete OTLP JSON object with a `resourceMetrics` array, `protobuf` for a full binary export request, or `protojson` for one `ResourceMetrics` JSON object. Values are case-insensitive. Omit leading and trailing whitespace. |
| NoKeyError | bool | No | Warn if the source field is missing. Defaults to `false`. |

An empty `Format` causes initialization to fail. Unlisted formats may pass initialization but yield no converted events. Logs with a missing source field, an incompatible type, or undecodable content produce no output. File inputs split on line breaks, so use one JSON object per line.

Each new group uses Resource attributes as metadata and Scope information for group tags. Conversion does not merge in the original log's group information. Check the resulting tags if downstream filtering relies on them.

## Examples

Create `/home/test-log` and load the configuration below. Write one `ResourceMetrics` object per line.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/otel-metric.log
processors:
  - Type: processor_otel_metric
    SourceKey: content
    Format: protojson
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

Write a test record.

```bash
printf '%s\n' '{"resource":{},"scopeMetrics":[{"scope":{"name":"demo"},"metrics":[{"name":"demo.queue.length","gauge":{"dataPoints":[{"timeUnixNano":"1694766431663946000","asInt":"7"}]}},{"name":"demo.request.duration","histogram":{"aggregationTemporality":1,"dataPoints":[{"timeUnixNano":"1694766431663946000","count":"3","sum":14,"explicitBounds":[5],"bucketCounts":["2","1"],"min":2,"max":8}]}}]}]}' >> /home/test-log/otel-metric.log
```

The console prints two metrics. Only selected fields are shown.

```json
{"eventType":"metric","name":"demo.queue.length","metricType":"Gauge","value":7}
{"eventType":"metric","name":"demo.request.duration","metricType":"Histogram","values":{"count":3,"sum":14,"min":2,"max":8}}
```
