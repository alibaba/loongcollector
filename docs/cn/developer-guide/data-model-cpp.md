# 数据模型（C++）

LoongCollector 的原生插件以 `PipelineEventGroup` 为单位处理数据。组内的每条记录派生自 `PipelineEvent`。模型定义位于 [core/models](https://github.com/alibaba/loongcollector/tree/main/core/models)，使用 `logtail` 命名空间。

## PipelineEventGroup（事件组）

[PipelineEventGroup](https://github.com/alibaba/loongcollector/blob/main/core/models/PipelineEventGroup.h) 持有事件列表、组标签、元数据和字符串缓冲区。通过 `GetEvents()` 读取事件，通过 `MutableEvents()` 修改列表。

* `AddLogEvent`、`AddMetricEvent`、`AddSpanEvent` 和 `AddRawEvent` 创建事件并将其放入组内。对应的 `Create*Event` 返回独立的 `std::unique_ptr`，不会自动加入列表。
* `SetTag` 设置随组传递的标签，例如 `__path__`。`SetMetadata` 的键为 `EventGroupMetaKey`，用于保留路径、容器信息等处理上下文。若希望下游收到元数据，需要由插件或编码器显式转换。
* `SetExactlyOnceCheckpoint` 可为事件组关联 `RangeCheckpoint`。

事件组可移动，不能直接拷贝。显式调用 [Copy()](https://github.com/alibaba/loongcollector/blob/main/core/models/PipelineEventGroup.cpp) 会复制组和各事件，仍共享 `SourceBuffer`、额外缓冲区和检查点。不要将共享的底层数据当作可独立改写的副本。

## PipelineEvent（基类）

[PipelineEvent](https://github.com/alibaba/loongcollector/blob/main/core/models/PipelineEvent.h) 用 `GetType()` 区分以下类型。

| 枚举值 | 含义 | C++ 类型 |
| --- | --- | --- |
| LOG | 日志 | `LogEvent` |
| METRIC | 指标 | `MetricEvent` |
| SPAN | 链路中的一次操作 | `SpanEvent` |
| RAW | 原始字节 | `RawEvent` |

`GetTimestamp()` 返回以秒为单位的 `time_t`，`GetTimestampNanosecond()` 返回可选的秒内纳秒部分。调用 `SetTimestamp(seconds, nanoseconds)` 时，请将完整 Unix 纳秒时间戳拆分后再传入。事件通过所属组访问 `SourceBuffer`，名称及标签由具体类型提供。

## PipelineEventPtr 与对象池

[PipelineEventPtr](https://github.com/alibaba/loongcollector/blob/main/core/models/PipelineEventPtr.h) 包装 `std::unique_ptr<PipelineEvent>`，只允许移动。使用 `Is<T>()` 检查类型后再调用 `Cast<T>()`，或用 `Get<T>()` 并检查返回指针。事件来自对象池时，包装对象负责在析构时归还事件。不要在组释放后继续持有事件指针。

## LogEvent

[LogEvent](https://github.com/alibaba/loongcollector/blob/main/core/models/LogEvent.h) 用 `SetContent`、`GetContent` 和 `DelContent` 管理字符串键值字段，用 `SetLevel` 设置级别。`SetPosition(offset, size)` 记录文件偏移量和原始长度。可通过 `GetPosition()` 取回这对值。需要在日志中保留链路标识时，可将其写入正文字段并核对输出协议的映射。

## MetricEvent

[MetricEvent](https://github.com/alibaba/loongcollector/blob/main/core/models/MetricEvent.h) 提供名称、标签、元数据和指标值。`SetName` 设置名称，`SetTag` 设置指标标签，`SetMetadata` 设置供序列化或后续处理使用的元数据。

[MetricValue](https://github.com/alibaba/loongcollector/blob/main/core/models/MetricValue.h) 使用 `std::variant` 保存空状态 `std::monostate`、单值 `UntypedSingleValue` 或多值 `UntypedMultiDoubleValues`。先用 `Is<T>()` 确认当前类型，再用 `GetValue<T>()` 或 `MutableValue<T>()` 访问。

### 多值 MetricEvent（UntypedMultiDoubleValues）

每个字段都有独立名称、数值和类型。`UntypedMultiDoubleValue::Value` 保存 `double`，`MetricType` 区分 `MetricTypeCounter` 与 `MetricTypeGauge`。通过 `SetValue`、`GetValue` 和迭代器操作各字段。示例见[自监控指标输入](../plugins/input/native/input-internal-metrics.md)。

## SpanEvent

[SpanEvent](https://github.com/alibaba/loongcollector/blob/main/core/models/SpanEvent.h) 保存链路标识、父子关系、操作名、状态、标签和时间。`GetStartTimeNs()` 和 `GetEndTimeNs()` 返回起止时间的完整纳秒值，与基类的秒和纳秒部分分开保存。转换时应明确填充目标协议需要的时间字段。

Span 属性使用字符串键值对。`InnerEvent` 记录操作内部发生的事件，`SpanLink` 关联其他 Span。资源属性可保存在组标签中，作用域信息使用 Scope 标签。

## RawEvent

[RawEvent](https://github.com/alibaba/loongcollector/blob/main/core/models/RawEvent.h) 保存尚未解析的字节。通过 `GetContent` 读取 `StringView`，通过 `SetContent` 或 `SetContentNoCopy` 写入。使用前请确认后续插件能够处理原始事件。

## StringView、SourceBuffer 与 NoCopy API

`StringView` 只引用已有内存。普通写入接口会按具体重载处理字符串的存储。调用 `SetContentNoCopy`、`SetTagNoCopy` 等接口时，调用方必须保证键和值在整个使用期内有效。可在事件组的 `SourceBuffer` 中分配数据。避免直接引用即将离开作用域的局部字符串或下一轮采集会复用的缓冲区。

## 与 Protobuf / 跨语言

跨语言事件组的协议定义见 [pipeline_event_group.proto](https://github.com/alibaba/loongcollector/blob/main/protobuf_public/models/pipeline_event_group.proto)。C++ 侧的转换逻辑位于 [ProtocolConversion.cpp](https://github.com/alibaba/loongcollector/blob/main/core/protobuf/models/ProtocolConversion.cpp)。开发新字段时请同时检查 C++ 和 Go 两端的类型、时间单位、标签与缺省值。

## 延伸阅读

* [数据模型（Golang）](data-model-golang.md)
* [插件系统](../principle/plugin-system.md)
* [原生输入插件开发](plugin-development/native-plugins/how-to-write-native-input-plugins.md)
