# Forwarded events

## Overview

`input_forward` receives event groups forwarded by LoongSuite clients and routes them to a pipeline by the configuration name in the gRPC metadata. [Source code](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputForward.h)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v2.0.0 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required, no default | Set to `input_forward`. |
| Protocol | string, required, no default | Forwarding protocol. Currently supports `LoongSuite`. |
| Endpoint | string, required, no default | gRPC listen address, such as `127.0.0.1:7899`. For a Unix domain socket, use `unix:///absolute/path`. |

The plugin is currently registered on Linux. The listener uses plaintext gRPC. Restrict access to trusted clients. The configuration name selects the route and provides no authentication.

## Forwarding rules

### LoongSuite

Call the `Forward` method of [LoongSuiteForwardService](https://github.com/alibaba/loongcollector/blob/main/core/protobuf/forward/loongsuite.proto). The request has a repeated bytes field named `data`. Each entry holds one serialized [PipelineEventGroup](https://github.com/alibaba/loongcollector/blob/main/protobuf_public/models/pipeline_event_group.proto). Use Unix nanoseconds for event timestamps. Each group contains one type of event, either logs, metrics, or spans.

The current [forwarding parser](https://github.com/alibaba/loongcollector/blob/main/core/protobuf/models/ManualPBParser.cpp) reads only `UntypedSingleValue` for metrics. The protocol defines `UntypedMultiDoubleValues`, but the parser skips this field, leaving downstream plugins without metric values. Send each measurement as a separate, uniquely named single-value metric and verify each value at the destination.

#### GRPC

Set the gRPC metadata key `x-loongsuite-apm-configname` to the exact collection configuration name. The name is case-sensitive. Check the returned status code.

* `OK` means that the raw data entered the processing queue. Verify Protobuf parsing and the final output as well.
* `NOT_FOUND` means that no collection configuration matched. Check the metadata key and configuration name.
* `INVALID_ARGUMENT` indicates an invalid request, such as a matching configuration with an empty `data` field or only empty byte strings.
* `UNAVAILABLE` indicates a queue insertion failure. Retry later.

## Examples

### Receive LoongSuite data

Save the following local collection configuration as `forward_demo.yaml`. After startup, look for `InputForward started successfully` in the runtime log.

* Collection configuration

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

* Input

Generate the Python client from the repository root on the same machine. Use Python 3 with `venv` and `pip`. The commands below install `grpcio-tools` in a temporary virtual environment and return to your original directory when finished. Note the printed temporary directory and remove it after testing.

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

* Output

Look for the following application fields in the collector's stdout.

```json
{
  "message": "forwarded log"
}
```
