# 数据模型（Golang）

Go 插件以事件组为单位交换日志、指标和链路数据。模型定义在 [pkg/models](https://github.com/alibaba/loongcollector/tree/main/pkg/models)，构造函数集中在 [factory.go](https://github.com/alibaba/loongcollector/blob/main/pkg/models/factory.go)。

## SLS Log Protocol

采集插件通过 `PipelineContext.Collector()` 提交事件。使用 `flusher_sls` 时，Go 侧将事件组编码为 [PipelineEventGroup](https://github.com/alibaba/loongcollector/blob/main/protobuf_public/models/pipeline_event_group.proto) 并传回 C++。C++ 侧在 SLS 日志出口序列化为 [LogGroup](log-protocol/protocol-spec/sls.md)。开发 Go 处理插件时，直接操作事件即可。

`flusher_grpc` 使用独立的[流式上报协议](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/proto/pipeline_event_group_transfer.proto)。客户端按输入顺序将连续的同类事件放入 `PipelineEventGroupReport`，并携带组标签、元数据和可选的 `destination_logstore`。日志属性、指标属性和观测时间按事件下标对应，原始字节保存在 `raw_events`。接收端实现 `logtail.report.PipelineEventGroupReportService/Collect`，读取完请求流后返回 `PipelineEventGroupReportResponse`，拒收时返回非 OK 的 gRPC 状态。

## Pipeline Event

[PipelineEvent](https://github.com/alibaba/loongcollector/blob/main/pkg/models/pipeline.go) 表示一条事件。`GetTimestamp` 返回事件时间，`GetObservedTimestamp` 返回观察到该事件的时间。时间戳使用 Unix 纳秒。未记录观测时间时通常为 0。

```go
type PipelineEvent interface {
    GetName() string

    SetName(string)

    GetTags() Tags

    GetType() EventType

    GetTimestamp() uint64

    GetObservedTimestamp() uint64

    SetObservedTimestamp(uint64)

    GetSize() int64

    Clone() PipelineEvent
}

type GroupInfo struct {
    Metadata Metadata
    Tags     Tags
    DestinationLogstore string
}

type PipelineGroupEvents struct {
    Group  *GroupInfo
    Events []PipelineEvent
}
```

`GroupInfo.Metadata` 供采集和处理阶段使用，`GroupInfo.Tags` 是整组共享的标签。事件自己的 `Tags` 可独立设置。输出协议决定哪些字段会写入下游。`DestinationLogstore` 用于指定目标存储。

处理器应遍历整个 `Events` 切片，按 `GetType()` 或 Go 类型选择处理方式，并将需要保留的事件传给下游。`models.ByteArray` 也实现了事件接口，时间戳固定为 0，`Clone` 返回的切片仍共享原始字节。需要修改独立副本时，请显式复制字节。

### Metric 模型

[models.Metric](https://github.com/alibaba/loongcollector/blob/main/pkg/models/metrics.go) 包含名称、单位、说明、时间、标签、指标类型和取值。`MetricType` 描述指标语义，例如 `MetricTypeCounter` 和 `MetricTypeGauge`。`Value` 描述数值的存储形式。请通过 `IsSingleValue` 或 `IsMultiValues` 检查后再读取。布尔、字符串等额外字段可通过 `TypedValue` 保存。

以下各段可依次放在同一函数中，导入 `time` 和 `github.com/alibaba/ilogtail/pkg/models`。

```go
now := time.Now().UnixNano()
counter := models.NewSingleValueMetric("requests", models.MetricTypeCounter,
    models.NewTagsWithKeyValues("service", "orders"), now, 7)
values := models.NewMetricMultiValue()
values.Add("used", 20.5)
values.Add("free", 79.5)
memory := models.NewMultiValuesMetric("memory", models.MetricTypeUntyped,
    models.NewTags(), now, values.GetMultiValues())
```

`counter.GetValue().GetSingleValue()` 返回 7。`memory.GetValue().GetMultiValues().Iterator()` 可遍历 `used` 和 `free` 两个数值。不同输出协议支持的指标类型可能不同，请查阅相应发送插件的说明。

### Trace 模型

[models.Span](https://github.com/alibaba/loongcollector/blob/main/pkg/models/span.go) 描述一次操作，包括 `TraceID`、`SpanID`、`ParentSpanID`、起止时间、类型、状态、标签、内嵌事件和关联链接。`GetTimestamp()` 返回开始时间。下面创建一个耗时 2 毫秒的内部操作。

```go
start := uint64(now)
span := models.NewSpan("load-order",
    "0123456789abcdef0123456789abcdef", "0123456789abcdef",
    models.SpanKindInternal, start, start+uint64(2*time.Millisecond),
    models.NewTags(), nil, nil)
```

### Log 模型

[models.Log](https://github.com/alibaba/loongcollector/blob/main/pkg/models/logs.go) 将正文保存在 `Contents` 的 `content` 字段中，`GetBody()` 可以读取字节或字符串形式的正文。通过 `GetIndices()` 访问和修改结构化字段。级别、文件偏移、原始大小和链路标识另有专用访问方法。

```go
log := models.NewSimpleLog([]byte("order accepted"), models.NewTags(), start)
log.GetIndices().Add("order_id", "A17")
log.SetTraceID(span.GetTraceID())
log.SetSpanID(span.GetSpanID())
group := models.NewGroup(models.NewMetadata(), models.NewTagsWithKeyValues("env", "test"))
batch := &models.PipelineGroupEvents{
    Group: group,
    Events: []models.PipelineEvent{counter, memory, span, log},
}
```

在输入插件的采集方法中，可调用 `ctx.Collector().CollectList(batch)` 提交这一组事件。提交后请避免继续修改事件及其底层缓冲区。只处理日志的插件可以使用 [pipeline.ProcessLogEventsOnly](plugin-development/extended-plugins/how-to-write-processor-plugins.md) 透传其他类型。
