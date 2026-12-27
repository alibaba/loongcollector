# Log protocols

LoongCollector passes [event groups](../data-model-golang.md) through a pipeline. Output plugins choose the data format and encoding for the destination. Check the relevant [output plugin](../../plugins/flusher/flushers.md) for supported combinations.

| Protocol type | Protocol name | Encoding and purpose |
| --- | --- | --- |
| SLS logs | [LogGroup](protocol-spec/sls.md) | The native SLS output uses Protobuf. |
| Single record | [custom_single](protocol-spec/custom-single.md) | `json` preserves the structure of time, contents, and tags. |
| Flattened record | [custom_single_flatten](protocol-spec/custom-single.md) | `json` puts all fields of each record at the same level. |
| Newline-delimited JSON | `jsonline` | `json` joins flattened records with newlines. |
| Metrics | [influxdb](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/influxdb_metric.go) | `custom` emits InfluxDB line protocol. |
| Raw bytes | [raw](protocol-spec/raw.md) | `custom` preserves raw bytes or the log body. |
| OpenTelemetry | [otlp_v1](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/otlp.go) | `none` produces OTLP resources that the flusher wraps in requests. |

The Go [protocol converter](converter.md) has no generic `sls` option. To write to Simple Log Service, use [flusher_sls](../../plugins/flusher/native/flusher-sls.md).
