# Parse OTLP traces

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| To spans | Pass through | Pass through |

> Parses OTLP data in a log field and emits spans grouped by Scope within each Resource. Existing metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.7.1 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `processor_otel_trace`. |
| SourceKey | string | Yes | Log field containing OTLP data as a string or a byte sequence. |
| Format | string | Yes | Input encoding and structure. Use `json` for a complete OTLP JSON object with a `resourceSpans` array, `protobuf` for a full binary export request, or `protojson` for one `ResourceSpans` JSON object. Values are case-insensitive. Omit leading and trailing whitespace. |
| NoKeyError | bool | No | Warn if the source field is missing. Defaults to `false`. |

An empty `Format` causes initialization to fail. Unlisted formats may pass initialization but yield no converted events. Logs with a missing source field, an incompatible type, or undecodable content produce no output. Use hexadecimal IDs as specified by OTLP JSON. The `protojson` decoder tries OTLP JSON first, then Protobuf JSON if that fails. The legacy `TraceIDNeedDecode`, `SpanIDNeedDecode`, and `ParentSpanIDNeedDecode` settings no longer control decoding.

Each new group uses Resource attributes as metadata and Scope information for group tags. Conversion does not merge in the original log's group information. Check the resulting tags if downstream filtering relies on them.

## Examples

Create `/home/test-log` and load the configuration below. Write one `ResourceSpans` object per line.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/otel-trace.log
processors:
  - Type: processor_otel_trace
    SourceKey: content
    Format: protojson
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

Write a test record.

```bash
printf '%s\n' '{"resource":{},"scopeSpans":[{"scope":{"name":"demo"},"spans":[{"traceId":"0123456789abcdef0123456789abcdef","spanId":"0123456789abcdef","name":"GET /items","kind":2,"startTimeUnixNano":"1689831889338531120","endTimeUnixNano":"1689831889348531120","attributes":[{"key":"http.request.method","value":{"stringValue":"GET"}}]}]}]}' >> /home/test-log/otel-trace.log
```

The console prints a span. Only selected fields are shown. The `flusher_stdout` plugin is for debugging and displays a subset of the span data.

```json
{"eventType":"span","name":"GET /items","timestamp":1689831889338531120,"tags":{"http.request.method":"GET"}}
```
