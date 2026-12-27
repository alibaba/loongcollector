# 日志协议

LoongCollector 在流水线内部传递[事件组](../data-model-golang.md)，输出插件按目标服务选择数据格式和编码。不同插件支持的组合不同，配置时请先查阅对应的[输出插件](../../plugins/flusher/flushers.md)。

| 协议类型 | 协议名称 | 编码及用途 |
| --- | --- | --- |
| SLS 日志 | [LogGroup](protocol-spec/sls.md) | 原生 SLS 输出插件使用 Protobuf 编码。 |
| 单条记录 | [custom_single](protocol-spec/custom-single.md) | `json`，保留时间、内容和标签的层级。 |
| 平铺记录 | [custom_single_flatten](protocol-spec/custom-single.md) | `json`，将每条记录的字段合并到同一层。 |
| 多行 JSON | `jsonline` | `json`，用换行符连接平铺后的记录。 |
| 指标 | [influxdb](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/influxdb_metric.go) | `custom`，输出 InfluxDB 行协议。 |
| 原始字节 | [raw](protocol-spec/raw.md) | `custom`，保留原始字节或日志正文。 |
| OpenTelemetry | [otlp_v1](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/otlp.go) | `none`，转换成 OTLP 资源后由发送插件封装。 |

Go 插件使用的[协议转换器](converter.md)没有名为 `sls` 的通用转换选项。需要写入日志服务时，请使用 [flusher_sls](../../plugins/flusher/native/flusher-sls.md)。
