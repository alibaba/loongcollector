# raw 协议

[raw 转换器](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter_raw.go) 使用 `custom` 编码。它将事件转换为原始字节，不会为正文增加 JSON 包装或自动附加元数据。

## ByteArray & GroupInfo

`models.ByteArray` 是实现 `PipelineEvent` 的字节切片。`GroupInfo` 保存事件组上下文。

```go
type ByteArray []byte

type GroupInfo struct {
    Metadata Metadata
    Tags Tags
    DestinationLogstore string
}
```

除 `ByteArray` 外，转换器还接受 `*models.Log`。优先使用 `content` 字段。缺少 `content` 且只有一个正文字段时，使用该字段的值。值必须是字符串或 `[]byte`。若遇到不支持的事件或字段类型，转换返回错误。

## PipelineGroupEvents

```go
type PipelineGroupEvents struct {
    Group *GroupInfo
    Events []PipelineEvent
}
```

未设置分隔符时，`[][]byte` 中每个元素对应一条事件。设置了非空分隔符时，同一组事件合并为一个元素，分隔符只出现在相邻事件之间。例如，`alpha` 和 `beta` 用换行符连接后得到 `alpha\nbeta`。

可用 `metadata.db` 和 `tag.env` 从事件组提取元数据和标签，供调用方选择目标地址或请求头。缺失值返回空字符串。示例见 [HTTP 输出](../../../plugins/flusher/extended/flusher-http.md)。
