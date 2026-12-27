# Default encoder extension

## Overview

[ext_default_encoder](https://github.com/alibaba/loongcollector/blob/main/plugins/extension/default_encoder/default_encoder.go)
implements the [Encoder](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/encoder.go) interface. Plugins such as
`flusher_http` use it to serialize events. `Encode` accepts a single `*models.PipelineGroupEvents` and `EncodeBatch` accepts a batch of event groups. Both methods return the encoded `[][]byte` and an `error`.

## Event support

See [Event support](../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## Stability

[Alpha](../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set the extension type to `ext_default_encoder`. Append `/<name>` to distinguish instances. |
| Format | string | Yes | Currently supports `prometheus`. Encodes metrics as Prometheus Remote Write Protobuf messages and skips other event types. |
| SeriesLimit | int | No | Maximum number of time series per request. Defaults to 1000 if omitted or nonpositive. |

## Examples

Start a local Remote Write receiver. This configuration generates mock metrics every five seconds and uses `Encoder.Type` to reference the matching extension below. The encoder handles serialization. The HTTP flusher handles Snappy compression and request headers. Look for `single_metrics_mock` on the receiver.

```yaml
enable: true
inputs:
  - Type: metric_mock
    IntervalMs: 5000
    Tags:
      service: example
flushers:
  - Type: flusher_http
    RemoteURL: http://127.0.0.1:9090/api/v1/write
    Headers:
      Content-Type: application/x-protobuf
      X-Prometheus-Remote-Write-Version: "0.1.0"
    Compression: snappy
    Encoder:
      Type: ext_default_encoder/prometheus
extensions:
  - Type: ext_default_encoder/prometheus
    Format: prometheus
    SeriesLimit: 1024
```

You can also pass parameters directly through `Encoder.Options`. See the [HTTP flusher example](../flusher/extended/flusher-http.md#examples).
