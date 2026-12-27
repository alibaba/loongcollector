# SLS protocol

SLS log delivery uses Protobuf. The following message definitions come from [sls_logs.proto](https://github.com/alibaba/loongcollector/blob/main/core/protobuf/sls/sls_logs.proto). Pipelines continue to exchange data using the [event model](../../data-model-cpp.md).

## Content & LogTag

`Log.Content` is nested inside `Log` and represents a key-value pair in one log. `LogTag` is a separate message for a tag shared by the group.

```protobuf
message LogTag {
  required string Key = 1;
  required string Value = 2;
}
```

## Log

`Time` is a Unix timestamp in seconds. The optional `Time_ns` holds the nanosecond fraction within that second. `Contents` can contain multiple key-value pairs. `values` is a separate repeated string field in the protocol.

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

`Logs` contains the log list and `LogTags` holds shared tags. `Category` and `Topic` specify an optional category and topic. `Source` and `MachineUUID` identify the source. The [output configuration](../../../plugins/flusher/native/flusher-sls.md) and routing determine the target Project and Logstore.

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

Place the snippets above in order in a single file using `proto2` syntax. When handling requests, also process compression and batch framing according to the headers. See the [SLS serialization code](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/serializer/SLSSerializer.cpp).
