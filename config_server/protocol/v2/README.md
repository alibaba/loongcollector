# 统一管控协议

[English version](README.en.md)

本文说明 ConfigServer V2 的消息和交互规则，并标明 [LoongCollector 客户端](../../../core/config/common_provider/CommonConfigProvider.cpp)当前实现的功能。请使用 [agentV2.proto](agentV2.proto) 生成消息类型。部署前先核对[实例配置](../../../docs/cn/config-server/usage-instructions.md)和[协议版本](../../../docs/cn/config-server/communication-protocol.md)。

## 管控协议

客户端向服务端发送 HTTP POST 请求，正文为二进制 Protocol Buffers，`Content-Type` 为 `application/x-protobuf`。路径区分大小写。V2 的实例标识放在消息体中。

| 路径 | 请求 | 响应 | 当前客户端的用途 |
| --- | --- | --- | --- |
| `/Agent/Heartbeat` | `HeartbeatRequest` | `HeartbeatResponse` | 上报状态，获取更新。 |
| `/Agent/FetchPipelineConfig` | `FetchConfigRequest` | `FetchConfigResponse` | 分离拉取持续采集配置。 |
| `/Agent/FetchInstanceConfig` | `FetchConfigRequest` | `FetchConfigResponse` | 分离拉取实例配置。 |

协议注释中的 `/Agent/FetchConfig` 是通用接口名。对接当前客户端时，请实现表中的两条实际拉取路径。所有响应都应回填对应请求的 `request_id`。以下各表中的 `[]` 表示 Protobuf 的 `repeated` 字段。

### HeartbeatRequest 消息

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| request_id | bytes | 本次请求的标识。 |
| sequence_num | uint64 | 当前客户端从 0 开始，处理完一次心跳响应后递增。传输失败时下一次请求可能复用该序号。 |
| capabilities | uint64 | `AgentCapabilities` 的位掩码。 |
| instance_id | bytes | 进程生命周期内保持一致的实例标识。 |
| agent_type | string | 当前客户端填写 `LoongCollector`。 |
| attributes | AgentAttributes | `version`、`ip`、`hostname` 和 `hostid` 为字节串。`extras` 为 `map<string, bytes>`。允许部分字段为空。 |
| tags | AgentGroupTag[] | 用于分组的标签，每项包含字符串 `name` 和 `value`。 |
| running_status | string | 运行状态，例如 `running`。 |
| startup_time | int64 | 进程启动时间，以 Unix 秒表示。 |
| continuous_pipeline_configs | ConfigInfo[] | 当前持续采集配置及状态。 |
| instance_configs | ConfigInfo[] | 当前实例配置及状态。 |
| onetime_pipeline_configs | ConfigInfo[] | 一次性采集配置的历史状态。 |
| flags | uint64 | `RequestFlags` 的位掩码。 |
| opaque | bytes | 双方约定的扩展数据。 |

`ConfigInfo` 包含配置名 `name`（string）、版本 `version`（int64）、应用状态 `status`（ConfigStatus）、可选说明 `message`（string）和附加信息 `extra`（`map<string, bytes>`）。状态值见[配置状态上报](#配置状态上报)。

### HeartbeatResponse 消息

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| request_id | bytes | 对应的请求标识。 |
| common_response | CommonResponse | `status` 为 int32，`errorMessage` 为 bytes。 |
| capabilities | uint64 | `ServerCapabilities` 的位掩码。 |
| continuous_pipeline_config_updates | ConfigDetail[] | 要更新或撤销的持续采集配置。 |
| instance_config_updates | ConfigDetail[] | 要更新或撤销的实例配置。 |
| onetime_pipeline_config_updates | CommandDetail[] | 一次性任务。只有声明相应能力的客户端才能接收。 |
| flags | uint64 | `ResponseFlags` 的位掩码，决定是否分离拉取。 |
| opaque | bytes | 双方约定的扩展数据。 |

`ConfigDetail` 的 `name`（string）标识配置，`version`（int64）标识版本，`detail`（bytes）携带配置正文，`extra` 为 `map<string, bytes>`。向当前客户端下发非删除更新时，最终返回的 `detail` 应为 JSON 对象的 UTF-8 字节。不同配置应使用不同名称，名称请使用不含路径分隔符的简单文件名，不加 `.json` 后缀。

`CommandDetail` 包含任务名 `name`（string）、正文 `detail`（bytes）、过期时间 `expire_time`（int64）和附加信息 `extra`（`map<string, bytes>`）。它与 `ConfigDetail` 是两种消息，不能互换。

### [Optional] FetchConfigRequest 消息

客户端用新的 `request_id`（bytes）和原 `instance_id`（bytes）发起请求。`continuous_pipeline_configs`、`instance_configs` 和 `onetime_pipeline_configs` 的类型均为 `ConfigInfo[]`。当前客户端在对应路径的列表中填写心跳返回的名称和版本。服务端应能接受空列表。

### [Optional] FetchConfigResponse 消息

返回 `request_id`、`common_response` 和相应的更新列表。`continuous_pipeline_config_updates`、`instance_config_updates` 和 `onetime_pipeline_config_updates` 的类型与心跳响应相同。没有对应的变更时返回空列表。撤销配置时必须返回明确的删除项。

### [Optional] ReportStatusRequest 消息

协议为独立上报预留了 `/Agent/ReportStatus`。请求包含 `request_id`、`instance_id`（均为 bytes）和三组 `ConfigInfo[]`，即 `continuous_pipeline_configs`、`instance_configs`、`onetime_pipeline_configs`。当前客户端通过心跳上报配置状态，服务端无需等待单独的状态请求。

### [Optional] ReportStatusResponse 消息

独立上报接口只返回 `request_id`（bytes）和 `common_response`（CommonResponse），没有配置更新列表。

## 行为规范

先以直接下发方式完成一次更新和撤销，再根据服务端部署方式启用分离拉取。下面区分协议定义的可选能力与当前客户端实际执行的动作。

### 能力报告

客户端和服务端分别用 `capabilities` 表示自身支持的能力。按位检查，不能用单个枚举值与整个掩码比较。

| AgentCapabilities | 位值 | 当前客户端是否声明 |
| --- | --- | --- |
| AcceptsContinuousPipelineConfig | 0x01 | 是 |
| AcceptsInstanceConfig | 0x02 | 是 |
| AcceptsOnetimePipelineConfig | 0x04 | 否 |

`ServerCapabilities` 的 `RembersAttribute`（0x01）、`RembersContinuousPipelineConfigStatus`（0x02）、`RembersInstanceConfigStatus`（0x04）和 `RembersOnetimePipelineConfigStatus`（0x08）分别表示服务端可以记住实例属性及三类配置的状态。枚举名沿用协议中的拼写。零值表示未声明相应能力。

### 注册

当前客户端的第一条请求就是心跳。服务端可结合 `instance_id`、`startup_time` 和 `sequence_num` 区分新进程与重复请求，并依据标签选择配置。收到新实例的空配置清单时，返回它应持有的配置。心跳重试时不要为同一份正文生成新的版本号。

```mermaid
sequenceDiagram
    participant A as LoongCollector
    participant S as ConfigServer
    A->>S: 首次心跳，携带标识、能力和配置清单
    S-->>A: 返回需同步的配置
    A->>A: 写入配置并加载
    A->>S: 后续心跳，报告版本和应用状态
    S-->>A: 无变化时返回空更新列表
```

### 心跳（心跳压缩）

协议允许具备状态缓存能力的双方减少重复字段。`FullState` 表示本次请求包含完整状态，`ReportFullState` 表示服务端希望下次收到完整状态。当前客户端会遍历本地配置清单生成心跳，未通过这两个标志协商增量上报。不要把省略字段或空的更新列表当作删除指令。

### 进程配置

实例配置控制采集进程。通过 `instance_configs` 上报状态，通过 `instance_config_updates` 接收更新。当前客户端将文件写入 `conf/instance_config/common_v2/`。自定义配置根目录时，请替换路径中的 `conf/`。避免在多份实例配置中为同一参数设置不同值。[实例配置管理器](../../../core/config/InstanceConfigManager.cpp)先反馈接收状态，再调用加载逻辑。只有注册了更新回调的参数才能通过该路径动态更新。请检查客户端日志和实际运行行为，需重启的参数还要在重启后确认。

### 采集配置

通过 `continuous_pipeline_configs` 上报状态，通过 `continuous_pipeline_config_updates` 返回变更。当前客户端将文件写入 `conf/continuous_pipeline_config/common_v2/`。客户端将版本写入 JSON 对象的 `version` 字段，先写临时文件，再替换正式文件。

1. 新增或修改时，指定配置名称、版本和有效正文。建议使用正整数版本，内容变化时更换版本。协议保留版本 0。
2. 无变更时，不重复返回相同版本的配置。
3. 删除时，返回同名且 `version` 为 `-1` 的更新项。若分离拉取，拉取响应也必须返回该项。仅在心跳里返回删除项、随后返回空的拉取列表会保留本地文件。

### 配置状态上报

| ConfigStatus | 数值 | 含义 |
| --- | --- | --- |
| UNSET | 0 | 尚无应用结果。 |
| APPLYING | 1 | 正在应用新配置。 |
| APPLIED | 2 | 采集配置已应用，或实例配置已被配置管理器接收。 |
| FAILED | 3 | 应用失败，检查 `ConfigInfo.message` 和客户端日志。 |

服务端应按实例、配置类型、名称和版本关联结果。对持续采集配置，收到 `APPLIED` 后应向测试输入写入一条数据并核对输出。对实例配置，还应按参数逐项检查实际值。

### 心跳配置拉取/上报与额外接口拉取/上报选择

直接下发时，心跳返回包含完整正文的更新项，`flags` 保持为 0。分离拉取时，心跳只需返回变更清单，拉取响应提供正文或删除项。两种模式的配置状态均通过后续心跳上报。

协议定义了两个拉取标志。当前客户端的 `FetchPipelineConfig` 和 `FetchInstanceConfig` 都检查 `FetchContinuousPipelineConfigDetail`（0x02）。因此设置该位后应同时提供两条拉取路径。仅设置 `FetchInstanceConfigDetail`（0x04）不会触发独立的实例配置拉取。

```mermaid
sequenceDiagram
    participant A as LoongCollector
    participant S as ConfigServer
    A->>S: POST /Agent/Heartbeat
    S-->>A: 变更清单，flags 包含 0x02
    A->>S: POST /Agent/FetchPipelineConfig
    S-->>A: 持续采集配置更新列表
    A->>S: POST /Agent/FetchInstanceConfig
    S-->>A: 实例配置更新列表
    A->>S: 下一次心跳上报状态
```

### 预定义命令

`RequestFlags.FullState` 和 `ResponseFlags.ReportFullState` 的位值均为 0x01，方向不同。两个分离拉取标志只用于响应。请使用生成的枚举和按位运算组合标志。

### 自定义命令

协议使用 `CommandDetail` 传递一次性任务。实现该能力时，应以任务名去重，在过期前保留可上报的执行状态。当前客户端没有声明 `AcceptsOnetimePipelineConfig`，请勿通过心跳向它下发此类任务。

### 异常处理

成功时设置 `common_response.status` 为 0。失败时使用非零状态，在 `common_response.errorMessage` 中写入可诊断且不含凭证的说明，并清空所有更新列表，包括删除项。心跳和分离拉取响应都必须原样返回 `request_id`。

当前客户端在 HTTP 传输成功后仍可能处理非 2xx 响应中的更新。处理前不会核对响应的 `request_id`、`common_response.status` 或 `ParseFromString` 的返回值。服务端应在发送前验证消息完整性，避免在错误响应中携带任何配置指令。排查时分别确认 HTTP 状态、消息解码、业务状态、JSON 解析和配置加载结果。

### 辅助信息

`AgentAttributes.extras` 用于扩展实例属性。`ConfigInfo.extra`、`ConfigDetail.extra` 和 `CommandDetail.extra` 用于附加信息。心跳中的 `opaque` 用于双方协商的扩展。不要假设当前客户端会持久化、回传这些字段，或依据它们改变配置处理方式。
