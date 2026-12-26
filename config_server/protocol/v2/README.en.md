# Unified management protocol

[Chinese version](README.md)

This page describes ConfigServer V2 messages and interactions and identifies the features supported by the current [LoongCollector client](../../../core/config/common_provider/CommonConfigProvider.cpp). Generate message types from [agentV2.proto](agentV2.proto). Before deployment, verify the [instance configuration](../../../docs/en/config-server/usage-instructions.md) and [protocol version](../../../docs/en/config-server/communication-protocol.md).

## Management protocol

The client sends HTTP POST requests with binary Protocol Buffers bodies and `Content-Type` set to `application/x-protobuf`. Paths are case-sensitive. V2 carries the instance ID in the message body.

| Path | Request | Response | How the current client uses it |
| --- | --- | --- | --- |
| `/Agent/Heartbeat` | `HeartbeatRequest` | `HeartbeatResponse` | Report status and retrieve updates. |
| `/Agent/FetchPipelineConfig` | `FetchConfigRequest` | `FetchConfigResponse` | Fetch continuous pipeline configurations separately. |
| `/Agent/FetchInstanceConfig` | `FetchConfigRequest` | `FetchConfigResponse` | Fetch instance configurations separately. |

The protocol comments use `/Agent/FetchConfig` as a generic endpoint name. Implement both fetch paths in the table for the current client. Echo the corresponding `request_id` in every response. In the tables below, `[]` denotes a Protobuf `repeated` field.

### HeartbeatRequest message

| Field | Type | Description |
| --- | --- | --- |
| request_id | bytes | Identifier for this request. |
| sequence_num | uint64 | The current client starts at 0 and increments the counter after processing a heartbeat response. A transport failure can cause the next request to reuse the same number. |
| capabilities | uint64 | Bitmask of `AgentCapabilities`. |
| instance_id | bytes | Instance identifier that remains constant for the lifetime of the process. |
| agent_type | string | The current client sends `LoongCollector`. |
| attributes | AgentAttributes | The `version`, `ip`, `hostname`, and `hostid` fields are byte strings. The type of `extras` is `map<string, bytes>`. Some fields can be empty. |
| tags | AgentGroupTag[] | Tags for grouping instances. Each tag contains two strings, `name` and `value`. |
| running_status | string | Runtime status, such as `running`. |
| startup_time | int64 | Process start time in Unix seconds. |
| continuous_pipeline_configs | ConfigInfo[] | Current continuous pipeline configurations and their status. |
| instance_configs | ConfigInfo[] | Current instance configurations and their status. |
| onetime_pipeline_configs | ConfigInfo[] | Status history for one-time pipeline configurations. |
| flags | uint64 | Bitmask of `RequestFlags`. |
| opaque | bytes | Extension data agreed upon by both parties. |

`ConfigInfo` contains the configuration name `name` (string), version `version` (int64), application status `status` (ConfigStatus), optional description `message` (string), and additional data `extra` (`map<string, bytes>`). See [Reporting configuration status](#reporting-configuration-status) for status values.

### HeartbeatResponse message

| Field | Type | Description |
| --- | --- | --- |
| request_id | bytes | Identifier of the corresponding request. |
| common_response | CommonResponse | The type of `status` is int32 and the type of `errorMessage` is bytes. |
| capabilities | uint64 | Bitmask of `ServerCapabilities`. |
| continuous_pipeline_config_updates | ConfigDetail[] | Continuous pipeline configurations to update or remove. |
| instance_config_updates | ConfigDetail[] | Instance configurations to update or remove. |
| onetime_pipeline_config_updates | CommandDetail[] | One-time tasks. Only clients that advertise the corresponding capability can receive them. |
| flags | uint64 | Bitmask of `ResponseFlags` that determines whether to fetch configurations separately. |
| opaque | bytes | Extension data agreed upon by both parties. |

In `ConfigDetail`, `name` (string) identifies the configuration, `version` (int64) identifies the version, `detail` (bytes) contains the configuration body, and `extra` has type `map<string, bytes>`. For an update other than deletion, the final `detail` sent to the current client should contain the UTF-8 bytes of a JSON object. Give each configuration a distinct name. Use a simple file name without path separators or the `.json` extension.

`CommandDetail` contains the task name `name` (string), body `detail` (bytes), expiration time `expire_time` (int64), and additional data `extra` (`map<string, bytes>`). It is a different message type from `ConfigDetail` and the two cannot be used interchangeably.

### [Optional] FetchConfigRequest message

The client sends a new `request_id` (bytes) and the original `instance_id` (bytes). The fields `continuous_pipeline_configs`, `instance_configs`, and `onetime_pipeline_configs` all have type `ConfigInfo[]`. For the corresponding path, the current client fills the list with the names and versions received in the heartbeat. The server should accept empty lists.

### [Optional] FetchConfigResponse message

Return `request_id`, `common_response`, and the relevant update lists. The fields `continuous_pipeline_config_updates`, `instance_config_updates`, and `onetime_pipeline_config_updates` have the same types as in the heartbeat response. Return an empty list if there are no changes for that type. To remove a configuration, return an explicit deletion entry.

### [Optional] ReportStatusRequest message

The protocol reserves `/Agent/ReportStatus` for separate status reporting. The request contains `request_id` and `instance_id` (both bytes) and three lists of type `ConfigInfo[]` named `continuous_pipeline_configs`, `instance_configs`, and `onetime_pipeline_configs`. The current client reports configuration status in heartbeats. The server need not wait for a separate status request.

### [Optional] ReportStatusResponse message

The separate status endpoint returns only `request_id` (bytes) and `common_response` (CommonResponse). It has no configuration update lists.

## Protocol behavior

First test an update and a deletion using direct delivery. Then enable separate fetches if your server deployment requires them. The following sections describe optional protocol capabilities and indicate which ones the current client implements.

### Advertising capabilities

The client and server each advertise supported features in `capabilities`. Test each bit individually. Comparing the entire mask with a single enum value can miss enabled features.

| AgentCapabilities | Bit value | Advertised by the current client |
| --- | --- | --- |
| AcceptsContinuousPipelineConfig | 0x01 | Yes |
| AcceptsInstanceConfig | 0x02 | Yes |
| AcceptsOnetimePipelineConfig | 0x04 | No |

In `ServerCapabilities`, `RembersAttribute` (0x01) indicates that the server can remember instance attributes. The bits `RembersContinuousPipelineConfigStatus` (0x02), `RembersInstanceConfigStatus` (0x04), and `RembersOnetimePipelineConfigStatus` (0x08) indicate that it can remember the status of each of the three configuration types. The names retain the spelling in the protocol. A cleared bit means the server has not advertised that capability.

### Registration

The current client's first request is a heartbeat. The server can use `instance_id`, `startup_time`, and `sequence_num` together to distinguish a new process from a retry and use tags to select configurations. When a new instance sends an empty inventory, return the configurations it should have. Reuse the version for an unchanged configuration body on heartbeat retries.

```mermaid
sequenceDiagram
    participant A as LoongCollector
    participant S as ConfigServer
    A->>S: First heartbeat with ID, capabilities, and configuration inventory
    S-->>A: Return configurations to synchronize
    A->>A: Write and load configurations
    A->>S: Report versions and status in subsequent heartbeats
    S-->>A: Return empty update lists when nothing has changed
```

### Heartbeats and compression

Peers that can cache state may omit repeated fields. `FullState` indicates a complete state report in the current request. `ReportFullState` asks the client to send its full state next time. The current client builds each heartbeat from its local configuration inventory and does not negotiate incremental reporting through these flags. Omitted fields and empty update lists do not request deletion.

### Process configuration

Instance configurations control the collector process. The client reports status in `instance_configs`, receives updates in `instance_config_updates`, and writes files to `conf/instance_config/common_v2/`. Replace `conf/` if you use a custom configuration root. Avoid assigning conflicting values to the same setting in different files. The [instance configuration manager](../../../core/config/InstanceConfigManager.cpp) acknowledges receipt before invoking the loader. Only settings with registered update callbacks support dynamic changes through this path. Verify the client logs and runtime behavior. For settings that require a restart, check again after restarting.

### Collection configuration

The client reports status in `continuous_pipeline_configs`, receives changes in `continuous_pipeline_config_updates`, and writes files to `conf/continuous_pipeline_config/common_v2/`. It adds the version to the `version` field in the JSON object, writes a temporary file, then replaces the destination file.

1. To add or modify a configuration, specify its name, version, and valid body. Use positive integer versions and change the version when the content changes. The protocol reserves version 0.
2. When nothing has changed, omit configurations whose version is unchanged.
3. To delete a configuration, return an update with the same name and set `version` to `-1`. For separate fetches, include this entry in the fetch response as well. If the heartbeat contains a deletion but the subsequent fetch returns an empty list, the local file remains in place.

### Reporting configuration status

| ConfigStatus | Value | Meaning |
| --- | --- | --- |
| UNSET | 0 | No result yet. |
| APPLYING | 1 | The client is applying the new configuration. |
| APPLIED | 2 | The client has applied the pipeline configuration or the configuration manager has received the instance configuration. |
| FAILED | 3 | The operation failed. Check `ConfigInfo.message` and the client logs. |

Correlate results by instance, configuration type, name, and version. After receiving `APPLIED` for a continuous pipeline, write a test record to its input and verify the output. For an instance configuration, check the effective value of each setting.

### Choosing between heartbeats and separate endpoints

For direct delivery, return updates with full configuration bodies in the heartbeat and leave `flags` at 0. For separate fetches, return a list of changes in the heartbeat and supply the bodies or deletion entries in the fetch responses. In both modes, the client reports status in subsequent heartbeats.

The protocol defines two fetch flags. In the current client, both `FetchPipelineConfig` and `FetchInstanceConfig` check `FetchContinuousPipelineConfigDetail` (0x02). When setting this bit, implement both fetch paths. Setting only `FetchInstanceConfigDetail` (0x04) does not trigger a separate instance configuration fetch.

```mermaid
sequenceDiagram
    participant A as LoongCollector
    participant S as ConfigServer
    A->>S: POST /Agent/Heartbeat
    S-->>A: Change list with bit 0x02 in flags
    A->>S: POST /Agent/FetchPipelineConfig
    S-->>A: Continuous pipeline configuration updates
    A->>S: POST /Agent/FetchInstanceConfig
    S-->>A: Instance configuration updates
    A->>S: Report status in the next heartbeat
```

### Predefined commands

`RequestFlags.FullState` and `ResponseFlags.ReportFullState` both have the value 0x01 but apply in opposite directions. The two flags for separate fetches apply only to responses. Combine flags with bitwise operations on the generated enums.

### Custom commands

The protocol uses `CommandDetail` for one-time tasks. Implementations should deduplicate tasks by name and retain their reportable execution status until expiration. The current client does not advertise `AcceptsOnetimePipelineConfig`. Do not send these tasks to it in a heartbeat.

### Error handling

Set `common_response.status` to 0 on success. On failure, set a nonzero status, include a diagnostic message without credentials in `common_response.errorMessage`, and clear all update lists, including deletion entries. Echo `request_id` in both heartbeat and separate fetch responses.

If the HTTP transfer succeeds, the current client may process updates even in non-2xx responses. It does not check the response `request_id`, `common_response.status`, or the return value of `ParseFromString` before processing updates. Validate messages on the server before sending them and keep all configuration instructions out of error responses. When troubleshooting, check the HTTP status, Protobuf decoding, application status, JSON parsing, and configuration loading separately.

### Additional data

Use `AgentAttributes.extras` to extend instance attributes. The fields `ConfigInfo.extra`, `ConfigDetail.extra`, and `CommandDetail.extra` carry additional information. The heartbeat field `opaque` is reserved for extensions agreed upon by both parties. Do not assume that the current client persists these fields, echoes them, or uses them to change configuration handling.
