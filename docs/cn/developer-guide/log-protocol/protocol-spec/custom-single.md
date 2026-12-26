# 单条协议

`custom_single` 将每条输出记录编码为一个 JSON 对象。在 [Go 转换器](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/converter_events.go) 中，该对象用 `map[string]interface{}` 表示。

| 字段 | Go 类型 | 含义 |
| --- | --- | --- |
| time | uint32 | Unix 时间戳，单位为秒。转换时舍去秒以下的部分。 |
| contents | map[string]string | 转换后的正文，字段值为字符串。 |
| tags | map[string]string | 标签集合。对于日志，先写入事件标签，再写入事件组标签。 |

例如，一条日志在转换后可以得到以下结果。

```json
{"time":1780272000,"contents":{"message":"order accepted","count":"2"},"tags":{"service":"orders"}}
```

`custom_single_flatten` 将正文字段、标签和时间依次写入顶层，后写入的同名字段会覆盖已有值。上面的记录将变为以下形式。

```json
{"message":"order accepted","count":"2","service":"orders","time":1780272000}
```

支持 `OnlyContents` 的输出插件启用该选项后，平铺结果省略标签，仍保留时间。可通过 `ProtocolFieldsRename` 重命名时间键。`jsonline` 用换行符连接多条平铺记录，最后一条之后不追加换行符。

[事件记录转换](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/event_records.go)也可以把指标和 Span 转为日志记录。多值指标的不同取值可以生成多条记录。若下游需要保留原始指标或链路语义，请选择支持对应事件类型的编码。
