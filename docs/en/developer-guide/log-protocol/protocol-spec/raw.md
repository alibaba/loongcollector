# Raw protocol

The [raw converter](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter_raw.go) uses `custom` encoding. It emits raw bytes without wrapping the body in JSON or automatically attaching metadata.

## ByteArray & GroupInfo

`models.ByteArray` is a byte slice that implements `PipelineEvent`. `GroupInfo` stores event group context.

```go
type ByteArray []byte

type GroupInfo struct {
    Metadata Metadata
    Tags Tags
    DestinationLogstore string
}
```

In addition to `ByteArray`, the converter accepts `*models.Log`. It prefers the `content` field. If `content` is absent and the body has exactly one field, it uses that value. The value must be a string or `[]byte`. Unsupported events or field types return an error.

## PipelineGroupEvents

```go
type PipelineGroupEvents struct {
    Group *GroupInfo
    Events []PipelineEvent
}
```

Without a separator, each element of the `[][]byte` result represents one event. A nonempty separator combines each group into a single element with separators between adjacent events only. For example, joining `alpha` and `beta` with a newline yields `alpha\nbeta`.

Use `metadata.db` and `tag.env` to extract group metadata and tags for choosing a destination address or request headers. Missing values return empty strings. See the [HTTP output](../../../plugins/flusher/extended/flusher-http.md) for an example.
