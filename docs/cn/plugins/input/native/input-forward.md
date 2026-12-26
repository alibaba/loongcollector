# 转发输入插件

## 简介

`input_forward` 接收 LoongSuite 客户端转发的事件组，根据 gRPC 元数据中的配置名路由到对应的采集配置。[源代码](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputForward.h)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v2.0.0 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | String，无默认值（必填） | 插件类型，固定为 `input_forward`。 |
| Protocol | String，无默认值（必填） | 转发协议类型。目前支持：`LoongSuite`。 |
| Endpoint | string，无默认值（必填） | gRPC 监听地址，如 `127.0.0.1:7899`。使用 Unix 域套接字时填写 `unix:///绝对路径`。 |

当前插件在 Linux 上注册。该监听器使用明文 gRPC。请限制可访问范围。配置名用于路由，不提供身份验证。

## 转发规则

### LoongSuite

使用 [LoongSuiteForwardService](https://github.com/alibaba/loongcollector/blob/main/core/protobuf/forward/loongsuite.proto) 的 `Forward` 方法。请求中的 `data` 是可重复的字节字段，每一项为一个序列化的 [PipelineEventGroup](https://github.com/alibaba/loongcollector/blob/main/protobuf_public/models/pipeline_event_group.proto)。事件时间戳使用 Unix 纳秒。每个事件组包含日志、指标或 Span 中的一种。

当前[转发解析器](https://github.com/alibaba/loongcollector/blob/main/core/protobuf/models/ManualPBParser.cpp)只读取指标的 `UntypedSingleValue`。虽然协议定义了 `UntypedMultiDoubleValues`，此路径会跳过该字段，导致下游拿不到指标值。转发多项测量值时，请将每项拆成有独立名称的单值指标，并在输出端逐项核对。

#### GRPC

将 gRPC 元数据键 `x-loongsuite-apm-configname` 的值设为匹配的采集配置名，区分大小写。各状态码含义如下。

* `OK` 表示原始数据已进入处理队列，仍需核对 Protobuf 解析和最终输出。
* `NOT_FOUND` 表示没有匹配的采集配置，请检查元数据键和配置名。
* `INVALID_ARGUMENT` 表示请求无效，例如匹配到配置但 `data` 为空或全部是空字节串。
* `UNAVAILABLE` 表示入队失败，可稍后重试。

## 样例

### 接收 LoongSuite 协议数据

将以下配置保存为本地采集配置 `forward_demo.yaml`。启动后，确认运行日志出现 `InputForward started successfully`。

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_forward
    Protocol: LoongSuite
    Endpoint: 127.0.0.1:7899
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输入

在同一台机器的源码仓库根目录中生成 Python 客户端。使用带 `venv` 和 `pip` 的 Python 3。以下命令在临时虚拟环境中安装 `grpcio-tools`，结束后自动返回原目录。请确认临时目录路径，测试完成后可将其删除。

```bash
(
set -eu
client_dir="$(mktemp -d)"
printf 'Client directory: %s\n' "$client_dir"
python3 -m venv "$client_dir/venv"
client_python="$client_dir/venv/bin/python"
"$client_python" -m pip install grpcio-tools
"$client_python" -m grpc_tools.protoc \
  -I protobuf_public/models -I core/protobuf/forward \
  --python_out="$client_dir" --grpc_python_out="$client_dir" \
  protobuf_public/models/log_event.proto \
  protobuf_public/models/metric_event.proto \
  protobuf_public/models/span_event.proto \
  protobuf_public/models/pipeline_event_group.proto \
  core/protobuf/forward/loongsuite.proto
cd "$client_dir"
"$client_python" - <<'PY'
import time

import grpc
from loongsuite_pb2 import LoongSuiteForwardRequest
from loongsuite_pb2_grpc import LoongSuiteForwardServiceStub
from pipeline_event_group_pb2 import PipelineEventGroup

group = PipelineEventGroup()
event = group.Logs.Events.add(Timestamp=time.time_ns(), Level=b"INFO")
event.Contents.add(Key=b"message", Value=b"forwarded log")
request = LoongSuiteForwardRequest(data=[group.SerializeToString()])
with grpc.insecure_channel("127.0.0.1:7899") as channel:
    client = LoongSuiteForwardServiceStub(channel)
    client.Forward(
        request, metadata=(("x-loongsuite-apm-configname", "forward_demo"),), timeout=5
    )
PY
)
```

* 输出

在采集器的标准输出中查找以下业务字段。

```json
{
  "message": "forwarded log"
}
```
