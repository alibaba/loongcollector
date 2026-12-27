# SLS 协议

SLS 日志出口使用 Protobuf。以下为 [sls_logs.proto](https://github.com/alibaba/loongcollector/blob/main/core/protobuf/sls/sls_logs.proto) 中日志相关消息的定义。事件在流水线内仍按[事件模型](../../data-model-cpp.md)传递。

## Content & LogTag

`Log.Content` 是嵌套在 `Log` 中的字段，表示一条日志的键值对。`LogTag` 是独立消息，表示整组共享的标签。

```protobuf
message LogTag {
  required string Key = 1;
  required string Value = 2;
}
```

## Log

`Time` 为 Unix 时间戳，单位为秒。可选字段 `Time_ns` 存储秒内的纳秒部分。`Contents` 可以包含多个键值对。`values` 是协议中另一个重复字符串字段。

```protobuf
message Log {
  required uint32 Time = 1;
  message Content {
    required string Key = 1;
    required string Value = 2;
  }
  repeated Content Contents = 2;
  repeated string values = 3;
  optional fixed32 Time_ns = 4;
}
```

## LogGroup

`Logs` 包含日志列表，`LogTags` 保存共享标签。`Category` 和 `Topic` 是可选的分类及主题字段，`Source` 和 `MachineUUID` 用于标识来源。目标 Project 和 Logstore 由[输出配置](../../../plugins/flusher/native/flusher-sls.md)及路由决定。

```protobuf
message LogGroup {
  repeated Log Logs = 1;
  optional string Category = 2;
  optional string Topic = 3;
  optional string Source = 4;
  optional string MachineUUID = 5;
  repeated LogTag LogTags = 6;
}
```

上面的片段可按顺序放入使用 `proto2` 语法的同一个文件。对接实际请求时还需根据请求头处理压缩与批次封装，参见 [SLS 序列化实现](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/serializer/SLSSerializer.cpp)。
