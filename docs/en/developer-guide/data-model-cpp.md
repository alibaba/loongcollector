# C++ data model

Native LoongCollector plugins process one `PipelineEventGroup` at a time. Each record in the group derives from `PipelineEvent`. The models are defined in [core/models](https://github.com/alibaba/loongcollector/tree/main/core/models) in the `logtail` namespace.

## PipelineEventGroup

[PipelineEventGroup](https://github.com/alibaba/loongcollector/blob/main/core/models/PipelineEventGroup.h) owns the event list, group tags, metadata, and string buffers. Use `GetEvents()` to read the list and `MutableEvents()` to modify it.

* `AddLogEvent`, `AddMetricEvent`, `AddSpanEvent`, and `AddRawEvent` create events and append them to the group. The corresponding `Create*Event` methods return a standalone `std::unique_ptr` without adding it to the list.
* `SetTag` sets a tag that travels with the group, such as `__path__`. `SetMetadata` takes an `EventGroupMetaKey` key to store processing context such as paths and container details. A plugin or encoder must explicitly convert metadata for downstream delivery.
* Use `SetExactlyOnceCheckpoint` to associate a `RangeCheckpoint` with the event group.

Event groups are move-only. An explicit [Copy()](https://github.com/alibaba/loongcollector/blob/main/core/models/PipelineEventGroup.cpp) duplicates the group and individual events but shares the `SourceBuffer`, additional buffers, and checkpoint. Avoid independent writes to shared storage.

## PipelineEvent base class

[PipelineEvent](https://github.com/alibaba/loongcollector/blob/main/core/models/PipelineEvent.h) uses `GetType()` to distinguish the following types.

| Enum value | Meaning | C++ type |
| --- | --- | --- |
| LOG | Logs | `LogEvent` |
| METRIC | Metrics | `MetricEvent` |
| SPAN | One operation in a trace | `SpanEvent` |
| RAW | Raw bytes | `RawEvent` |

`GetTimestamp()` returns a `time_t` in seconds. `GetTimestampNanosecond()` returns the optional nanosecond part within that second. Split a Unix nanosecond timestamp into both parts before calling `SetTimestamp(seconds, nanoseconds)`. Events access the `SourceBuffer` through their group. Concrete event types supply names and tags.

## PipelineEventPtr and the object pool

[PipelineEventPtr](https://github.com/alibaba/loongcollector/blob/main/core/models/PipelineEventPtr.h) is a move-only wrapper around `std::unique_ptr<PipelineEvent>`. Check the type with `Is<T>()` before calling `Cast<T>()`, or use `Get<T>()` and check the returned pointer. For pooled events, the wrapper returns the event to the pool on destruction. Do not retain event pointers beyond the lifetime of their group.

## LogEvent

[LogEvent](https://github.com/alibaba/loongcollector/blob/main/core/models/LogEvent.h) manages string fields with `SetContent`, `GetContent`, and `DelContent`. Set severity with `SetLevel`. Use `SetPosition(offset, size)` to store the file offset and original length and `GetPosition()` to retrieve them. To preserve trace identifiers in a log, write them to body fields and verify the output protocol's mapping.

## MetricEvent

[MetricEvent](https://github.com/alibaba/loongcollector/blob/main/core/models/MetricEvent.h) holds a name, tags, metadata, and a metric value. `SetName` sets the name, `SetTag` sets metric tags, and `SetMetadata` stores metadata for serialization or subsequent processing.

[MetricValue](https://github.com/alibaba/loongcollector/blob/main/core/models/MetricValue.h) uses `std::variant` to hold an empty `std::monostate`, a single `UntypedSingleValue`, or multiple values in `UntypedMultiDoubleValues`. Check the active type with `Is<T>()` before accessing it through `GetValue<T>()` or `MutableValue<T>()`.

### Multivalue MetricEvent (UntypedMultiDoubleValues)

Each field has its own name, value, and type. `UntypedMultiDoubleValue::Value` stores a `double`. `MetricType` distinguishes `MetricTypeCounter` from `MetricTypeGauge`. Use `SetValue`, `GetValue`, and iterators to work with fields. See the [internal metrics input](../plugins/input/native/input-internal-metrics.md) for an example.

## SpanEvent

[SpanEvent](https://github.com/alibaba/loongcollector/blob/main/core/models/SpanEvent.h) stores trace identifiers, parent relationships, the operation name, status, tags, and timing. `GetStartTimeNs()` and `GetEndTimeNs()` return full start and end timestamps in nanoseconds. These are separate from the base class's seconds and nanoseconds fields. When converting a span, populate the time fields required by the target protocol.

Span attributes are string key-value pairs. An `InnerEvent` records an event within the operation and a `SpanLink` links to another span. Resource attributes can be stored as group tags. Scope tags hold instrumentation scope details.

## RawEvent

[RawEvent](https://github.com/alibaba/loongcollector/blob/main/core/models/RawEvent.h) holds unparsed bytes. Read a `StringView` with `GetContent` and write data with `SetContent` or `SetContentNoCopy`. Check that downstream plugins accept raw events.

## StringView, SourceBuffer, and the NoCopy API

`StringView` refers to existing memory. Storage behavior for regular writes depends on the overload. With `SetContentNoCopy`, `SetTagNoCopy`, and similar methods, callers must keep keys and values valid for the entire period of use. Allocate data in the event group's `SourceBuffer` if needed. Avoid references to local strings about to go out of scope or buffers that the next collection cycle will reuse.

## Protobuf and cross-language conversion

See [pipeline_event_group.proto](https://github.com/alibaba/loongcollector/blob/main/protobuf_public/models/pipeline_event_group.proto) for the cross-language event group protocol and [ProtocolConversion.cpp](https://github.com/alibaba/loongcollector/blob/main/core/protobuf/models/ProtocolConversion.cpp) for the C++ conversion logic. When adding fields, check types, time units, tags, and defaults on both the C++ and Go sides.

## Further reading

* [Go data model](data-model-golang.md)
* [Plugin system](../principle/plugin-system.md)
* [Develop a native input](plugin-development/native-plugins/how-to-write-native-input-plugins.md)
