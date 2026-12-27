# Go data model

Go plugins exchange logs, metrics, and spans in event groups. See [pkg/models](https://github.com/alibaba/loongcollector/tree/main/pkg/models) for the model definitions and [factory.go](https://github.com/alibaba/loongcollector/blob/main/pkg/models/factory.go) for constructors.

## SLS Log Protocol

Inputs submit events through `PipelineContext.Collector()`. With `flusher_sls`, Go encodes groups as [PipelineEventGroup](https://github.com/alibaba/loongcollector/blob/main/protobuf_public/models/pipeline_event_group.proto) and sends them back to C++. The C++ side serializes them as [LogGroup](log-protocol/protocol-spec/sls.md) for the SLS log output. Go processors work directly with events.

`flusher_grpc` uses a separate [streaming protocol](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/proto/pipeline_event_group_transfer.proto). The client places consecutive events of the same type in a `PipelineEventGroupReport` in input order, with group tags, metadata, and an optional `destination_logstore`. Log attributes, metric attributes, and observation times correspond by event index. Raw bytes go in `raw_events`. The receiver implements `logtail.report.PipelineEventGroupReportService/Collect` and returns a `PipelineEventGroupReportResponse` after consuming the request stream. Signal rejection with a non-OK gRPC status.

## Pipeline Event

A [PipelineEvent](https://github.com/alibaba/loongcollector/blob/main/pkg/models/pipeline.go) represents one event. `GetTimestamp` returns the event time and `GetObservedTimestamp` returns the time when the event was observed. Both use Unix nanoseconds. An unrecorded observation time is usually 0.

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

`GroupInfo.Metadata` provides context for collection and processing. `GroupInfo.Tags` contains tags shared by the group. Each event can also have its own `Tags`. The output protocol determines which fields reach the destination. `DestinationLogstore` selects the target Logstore.

Processors should traverse the entire `Events` slice, dispatch by `GetType()` or Go type, and forward all events to keep. `models.ByteArray` also implements the event interface. Its timestamp is always 0, and the slice returned by `Clone` shares the original bytes. Copy the bytes explicitly before modifying an independent copy.

### Metric model

[models.Metric](https://github.com/alibaba/loongcollector/blob/main/pkg/models/metrics.go) includes a name, unit, description, timestamp, tags, metric type, and value. `MetricType` describes semantics such as `MetricTypeCounter` or `MetricTypeGauge`. `Value` describes how values are stored. Check `IsSingleValue` or `IsMultiValues` before reading. Use `TypedValue` for extra fields such as booleans and strings.

Place the following snippets in order in a single function and import `time` and `github.com/alibaba/ilogtail/pkg/models`.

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

`counter.GetValue().GetSingleValue()` returns 7. Iterate over the `used` and `free` values with `memory.GetValue().GetMultiValues().Iterator()`. Output protocols differ in the metric types they support. Check the relevant flusher documentation.

### Trace model

[models.Span](https://github.com/alibaba/loongcollector/blob/main/pkg/models/span.go) describes an operation with `TraceID`, `SpanID`, `ParentSpanID`, start and end times, kind, status, tags, events, and links. `GetTimestamp()` returns the start time. This example creates an internal operation lasting two milliseconds.

```go
start := uint64(now)
span := models.NewSpan("load-order",
    "0123456789abcdef0123456789abcdef", "0123456789abcdef",
    models.SpanKindInternal, start, start+uint64(2*time.Millisecond),
    models.NewTags(), nil, nil)
```

### Log model

[models.Log](https://github.com/alibaba/loongcollector/blob/main/pkg/models/logs.go) stores the body in the `content` field of `Contents`. Use `GetBody()` to read the body as bytes or a string and `GetIndices()` to access and modify structured fields. Dedicated methods handle severity, file offset, original size, and trace identifiers.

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

Call `ctx.Collector().CollectList(batch)` in the input plugin's collection method to submit this event group. After submission, avoid modifying the events or their underlying buffers. Log-only processors can use [pipeline.ProcessLogEventsOnly](plugin-development/extended-plugins/how-to-write-processor-plugins.md) to forward other event types unchanged.
