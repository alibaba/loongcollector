# Single-record protocol

`custom_single` encodes each output record as a JSON object. The [Go converter](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter_events.go) represents it as a `map[string]interface{}`.

| Field | Go type | Meaning |
| --- | --- | --- |
| time | uint32 | Unix timestamp in seconds. Conversion discards fractional seconds. |
| contents | map[string]string | Converted body with string field values. |
| tags | map[string]string | Tags. For logs, event tags are written first, followed by group tags. |

For example, a converted log can look like this.

```json
{"time":1780272000,"contents":{"message":"order accepted","count":"2"},"tags":{"service":"orders"}}
```

`custom_single_flatten` writes body fields, tags, and time to the top level in that order. Later fields overwrite earlier fields with the same name. The previous record becomes the following object.

```json
{"message":"order accepted","count":"2","service":"orders","time":1780272000}
```

When enabled on a supporting output, `OnlyContents` omits tags from flattened records but keeps the timestamp. Rename the time key through `ProtocolFieldsRename`. `jsonline` joins flattened records with newlines and omits the trailing newline after the last record.

[Event conversion](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/event_records.go) can also turn metrics and spans into log records. Different values in a multivalue metric can generate separate records. To preserve metric or trace semantics downstream, choose an encoding that supports the original event type.
