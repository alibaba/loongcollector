# 通信协议

由 LoongCollector 社区联合哔哩哔哩共同建设。

本页区分社区 ConfigServer 的 V1 接口和 LoongCollector 支持的 V2 Agent 协议。开始接入前请先核对[实例配置](usage-instructions.md)。

## 通用参数

`ip:port` 是服务端监听地址。下文的 V1 路由和请求方法以[社区服务端实现](https://github.com/iLogtail/ConfigServer/blob/fd64f6c98c137ac1e57391788bc423f53c32804a/router/router.go)为准。路径区分大小写，不带末尾斜杠。客户端使用 HTTP，正文为二进制 Protocol Buffers，请求头为 `Content-Type: application/x-protobuf`。

## API 响应规范

使用 [V1 Agent 消息](https://github.com/alibaba/loongcollector/blob/main/config_server/protocol/v1/agent.proto)和 [V1 用户消息](https://github.com/alibaba/loongcollector/blob/main/config_server/protocol/v1/user.proto)生成客户端。每个请求包含 `request_id`。自行实现客户端时，请先检查 HTTP 状态，再解码对应的 Protobuf 消息，核对请求标识和业务状态。用户 API 在 `response_id` 中返回请求标识，Agent API 使用 `request_id`。以下参数和返回值列表省略公共字段。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| response_id 或 request_id | string | 应与请求标识一致。 |
| code | RespCode | 业务状态，`ACCEPT` 表示成功。 |
| message | string | 服务端提供的结果说明。 |

V2 使用[独立的消息定义](https://github.com/alibaba/loongcollector/blob/main/config_server/protocol/v2/agentV2.proto)。响应包含字节类型的 `request_id` 和 `common_response`，后者包含 `status` 和 `errorMessage`。V2 与 V1 的消息不能混用。完整字段及交互流程见 [V2 管控协议](https://github.com/alibaba/loongcollector/blob/main/config_server/protocol/v2/README.md)。

对接现有采集器时，请注意以下限制。

- 当前 Agent 的 HTTP 传输成功后，即使状态码不在 2xx 范围内，客户端仍可能处理响应正文。V1 会比较 `request_id`，但不会依据 `code` 过滤变更。V2 不会核对响应的 `request_id` 或 `common_response.status`。两个版本都没有检查 `ParseFromString` 的返回值。
- 服务端应原样回填各次请求的标识。心跳失败时清空所有变更列表，包含删除项。V2 拉取失败时同样不得携带更新。V1 仅在完整配置可供拉取后才应在心跳中通知新增或修改。V1 拉取失败时的处理见下文 `/Agent/FetchPipelineConfig`。

## 通信时常见数据类型说明

以下各表描述 V1 消息。V2 的差异在对应的 Agent API 中说明。

### Agent

通信传输中的采集 Agent 信息。

| 参数 | 类型 | 说明 |
| - | - | - |
| agent_type | string | Agent 的类型 |
| agent_id | string | Agent 的唯一标识 |
| attributes | AgentAttributes | Agent 的运行信息 |
| tags | string[] | Agent 的标签 |
| running_status | string | Agent 的运行状态 |
| startup_time | int64 | Agent 的启动时间 |
| interval | int32 | Agent 的心跳间隔 |

### AgentAttributes

| 参数 | 类型 | 说明 |
| - | - | - |
| version | string | Agent 的版本 |
| category | string | Agent 的类型（用于拉取 `AGENT_CONFIG`） |
| ip | string | Agent 的 IP |
| hostname | string | Agent 的主机名 |
| region | string | Agent 的地域 |
| zone | string | Agent 的可用区 |
| extras | `map<string,string>` | Agent 的其他信息 |

### AgentGroup

通信传输中的 Agent 组信息。

| 参数 | 类型 | 说明 |
| - | - | - |
| group_name | string | AgentGroup 的唯一标识 |
| description | string | AgentGroup 的备注说明 |
| tags | AgentGroupTag[] | AgentGroup 的标签数组 |

### AgentGroupTag

通信传输中的 AgentGroup 的 Tag 信息。

| 参数 | 类型 | 说明 |
| - | - | - |
| name | string | AgentGroupTag 的标签名 |
| value | string | AgentGroupTag 的标签值 |

### CheckStatus（枚举类型）

拉取配置文件更新时返回的更新状态。

| 值 | 说明 |
| - | - |
| NEW | 新增的配置文件 |
| DELETED | 删除的配置文件 |
| MODIFIED | 有改动的配置文件 |

### Command

Agent 从 ConfigServer 接收到的指令。

| 参数 | 类型 | 说明 |
| - | - | - |
| type | string | 指令的类型 |
| name | string | 指令名 |
| id | string | 指令的编号 |
| args | `map<string,string>` | 指令的参数 |

### ConfigCheckResult

ConfigServer 返回给 Agent 的配置文件更新信息。

| 参数 | 类型 | 说明 |
| - | - | - |
| type | ConfigType | 配置的类型 |
| name | string | 配置的唯一标识 |
| old_version | int64 | 配置的本地版本 |
| new_version | int64 | 配置的最新版本 |
| context | string | 配置的上下文 |
| check_status | CheckStatus | 配置的更新状态 |

### ConfigDetail

采集配置的详细信息。

| 参数 | 类型 | 说明 |
| - | - | - |
| type | ConfigType | 配置的类型 |
| name | string | 配置的唯一标识 |
| version | int64 | 配置的版本 |
| context | string | 配置的上下文 |
| detail | string | 配置的详细数据 |

### ConfigInfo

Agent 向 ConfigServer 请求时携带的配置文件信息。

| 参数 | 类型 | 说明 |
| - | - | - |
| type | ConfigType | 配置的类型 |
| name | string | 配置的唯一标识 |
| version | int64 | 配置的版本 |
| context | string | 配置的上下文 |

### ConfigType（枚举类型）

配置文件的类型。

| 值 | 说明 |
| - | - |
| PIPELINE_CONFIG | 采集配置 |
| AGENT_CONFIG | Agent 运行配置 |

### RespCode（枚举类型）

通信时返回的状态码。

| 值 | 说明 |
| - | - |
| ACCEPT | 请求成功 |
| INVALID_PARAMETER | 请求失败，参数有误 |
| INTERNAL_SERVER_ERROR | 请求失败，服务内部错误 |

## 接口说明

用户 API 供管理端操作 Agent 组、配置及绑定关系。仅使用 V1 服务端支持的分组功能，部署前请确认可用的组和权限。Agent API 由采集器主动调用。

### 用户 API：AgentGroup 创建/修改/删除/查看

#### `ip:port/User/CreateAgentGroup`

* 功能：新建 AgentGroup
* 请求方式：POST
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| agent_group | AgentGroup，无默认值（必填） | 新建的 AgentGroup 的信息 |

* 仅返回公共响应字段。

#### `ip:port/User/UpdateAgentGroup`

* 功能：修改已有的 AgentGroup 的信息
* 请求方式：PUT
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| agent_group | AgentGroup，无默认值（必填） | 修改后的 AgentGroup 的信息 |

* 仅返回公共响应字段。

#### `ip:port/User/DeleteAgentGroup`

* 功能：删除已建立的 AgentGroup
* 请求方式：DELETE
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| group_name | string，无默认值（必填） | 要删除的 AgentGroup 的名称 |

* 仅返回公共响应字段。

#### `ip:port/User/GetAgentGroup`

* 功能：查看 AgentGroup 的信息
* 请求方式：POST
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| group_name | string，无默认值（必填） | 要获取的 AgentGroup 的名称 |

* 返回值：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| agent_group | AgentGroup | 目标 AgentGroup 的信息 |

#### `ip:port/User/ListAgentGroups`

* 功能：获取所有的 AgentGroup 列表
* 请求方式：POST
* 仅需公共请求字段。
* 返回值：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| agent_groups | AgentGroup[] | 包含所有 Agent 组信息的数组 |

### 用户 API：采集配置 创建/修改/删除/查看

#### `ip:port/User/CreateConfig`

* 功能：导入本地 Config
* 请求方式：POST
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| config_detail | ConfigDetail，无默认值（必填） | 新增配置的详细信息 |

* 仅返回公共响应字段。

#### `ip:port/User/UpdateConfig`

* 功能：修改已有采集配置
* 请求方式：PUT
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| config_detail | ConfigDetail，无默认值（必填） | 更新后的配置详情 |

* 仅返回公共响应字段。

#### `ip:port/User/DeleteConfig`

* 功能：删除已保存的 Config
* 请求方式：DELETE
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| config_name | string，无默认值（必填） | 要删除的配置名称 |

* 仅返回公共响应字段。

#### `ip:port/User/GetConfig`

* 功能：查看指定配置的详细信息
* 请求方式：POST
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| config_name | string，无默认值（必填） | 要获取的 config 名称 |

* 返回值：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| config_detail | ConfigDetail | 目标 配置的信息 |

#### `ip:port/User/ListConfigs`

* 功能：获取所有的 Config 列表
* 请求方式：POST
* 仅需公共请求字段。
* 返回值：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| config_details | ConfigDetail[] | 包含所有 Config 信息的数组 |

### 用户 API：采集配置与 AgentGroup 绑定/解绑

#### `ip:port/User/ApplyConfigToAgentGroup`

* 功能：向 AgentGroup 中添加 Config
* 请求方式：PUT
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| group_name | string，无默认值（必填） | 目标 AgentGroup 的名字 |
| config_name | string，无默认值（必填） | 目标 配置的名字 |

* 仅返回公共响应字段。

#### `ip:port/User/RemoveConfigFromAgentGroup`

* 功能：删除 AgentGroup 中的 Config
* 请求方式：DELETE
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| group_name | string，无默认值（必填） | 目标 AgentGroup 的名字 |
| config_name | string，无默认值（必填） | 目标 配置的名字 |

* 仅返回公共响应字段。

#### `ip:port/User/GetAppliedConfigsForAgentGroup`

* 功能：查看 AgentGroup 中的 Config 列表
* 请求方式：POST
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| group_name | string，无默认值（必填） | 目标 AgentGroup 名称 |

* 返回值：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| config_names | string[] | AgentGroup 关联的所有 Config 名称的数组 |

#### `ip:port/User/GetAppliedAgentGroups`

* 功能：查看 Config 关联的 AgentGroup 列表
* 请求方式：POST
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| config_name | string，无默认值（必填） | 目标 Config 名称 |

* 返回值：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| agent_group_names | string[] | Config 关联的所有 AgentGroup 名称的数组 |

#### `ip:port/User/ListAgents`

* 功能：获取 AgentGroup 中 Agent 列表
* 请求方式：POST
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| group_name | string，无默认值（必填） | 目标 AgentGroup 名称 |

* 返回值：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| agents | Agent[] | 包含 AgentGroup 中所有的 Agent 信息及其状态的数组 |

### Agent API：写入心跳

V1 的 `HeartBeatRequest.tags` 为字符串数组。V1 客户端使用 `config_update_interval` 控制轮询间隔，默认 10 秒。请在 `HeartBeatResponse` 中原样返回 `request_id`，否则客户端忽略该次更新。心跳标识由固定前缀和秒级时间戳生成，同一秒内不同实例可能使用相同标识。请同时使用实例标识关联请求。

#### `ip:port/Agent/HeartBeat`

* 功能：Agent 向 ConfigServer 发送心跳
* 请求方式：POST
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| agent_id | string，无默认值（必填） | Agent 的唯一标识符 |
| agent_type | string | 当前客户端填写 `iLogtail`。 |
| attributes | AgentAttributes | 当前客户端填写 `ip` 和 `version`。 |
| tags | string[] | Agent 拥有的 tag |
| running_status | string | 当前客户端发送空字符串，不能据此判断进程状态。 |
| startup_time | int64 | 当前客户端填写 0，不能据此推断实际启动时间。 |
| interval | int32 | Agent 的心跳间隔 |
| pipeline_configs | ConfigInfo[] | 客户端记录的采集配置名称和版本，不代表配置已经生效。 |
| agent_configs | ConfigInfo[] | 协议预留的运行配置列表，当前客户端不填。 |

* 返回值：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| pipeline_check_results | ConfigCheckResult[] | Agent 拉取的采集配置更新信息 |
| agent_check_results | ConfigCheckResult[] | Agent 拉取的运行配置更新信息 |
| custom_commands | Command[] | Agent 接收到的命令 |

V2 调用 `POST /Agent/Heartbeat`。`HeartbeatRequest` 通过 `instance_id` 标识实例，携带 `sequence_num`、`capabilities`、`agent_type`、`attributes`、键值对 `tags`、运行状态、启动时间和配置清单。当前客户端声明支持持续采集配置和实例配置，心跳参数 `heartbeat_interval` 默认 10 秒。`ConfigInfo.status` 可为 `UNSET`、`APPLYING`、`APPLIED` 或 `FAILED`。

`HeartbeatResponse` 可直接返回 `continuous_pipeline_config_updates` 和 `instance_config_updates`。每个 `ConfigDetail` 包含名称、版本、JSON 字节串 `detail` 和可选扩展字段。版本为 `-1` 时删除相应的本地配置。

### Agent API：根据 Agent 获取采集配置（含变更信息）

#### `ip:port/Agent/FetchPipelineConfig`

* 功能：按 V1 心跳响应列出的变更拉取采集配置正文。
* 请求方式：POST
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| agent_id | string，无默认值（必填） | Agent 的唯一标识符 |
| req_configs | ConfigInfo[] | 心跳响应中 `NEW` 或 `MODIFIED` 项的 `name`、`new_version` 和 `context` 分别填入 `name`、`version` 和 `context`。`DELETED` 项不加入列表。 |

* 返回值：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| config_details | ConfigDetail[] | 每个请求项都应返回一份同名、同版本的 `ConfigDetail`，`detail` 为完整、非空的 YAML 配置。 |

V1 的删除操作由心跳中的 `DELETED` 触发。仅删除配置时，客户端仍可能发送 `req_configs` 为空的拉取请求。请在拉取响应中原样返回该次拉取请求的 `request_id`。

[当前 V1 客户端](https://github.com/alibaba/loongcollector/blob/main/core/config/common_provider/LegacyCommonConfigProvider.cpp)按名称匹配配置正文。若拉取失败、拉取响应的 `request_id` 不匹配或缺少同名详情，客户端仍可能记录新版本，并把原 YAML 文件替换为空文件。请检查 `conf/continuous_pipeline_config/common/` 下的文件、客户端日志和实际采集结果。修复服务端响应后，提高版本号并重新下发配置。

V2 也使用 `POST /Agent/FetchPipelineConfig`，请求和响应分别为 `FetchConfigRequest` 和 `FetchConfigResponse`。客户端根据心跳返回的配置名和版本填写 `continuous_pipeline_configs`，服务端返回 `continuous_pipeline_config_updates`。

#### `ip:port/Agent/FetchAgentConfig`

该路径属于 V1 协议。当前 [V1 客户端](https://github.com/alibaba/loongcollector/blob/main/core/config/common_provider/LegacyCommonConfigProvider.cpp)只主动拉取采集配置。

* 功能：Agent 向 ConfigServer 发送已有的运行配置列表，获取更新
* 请求方式：POST
* 参数：

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| agent_id | string，无默认值（必填） | Agent 的唯一标识符 |
| attributes | AgentAttributes | Agent 的信息 |
| req_configs | ConfigInfo[] | Agent 需要拉取的配置文件信息 |

* 返回值：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| config_details | ConfigDetail[] | Agent 拉取的配置文件完整信息 |

V2 拉取实例配置的路径为 `POST /Agent/FetchInstanceConfig`。请求字段为 `instance_configs`，响应字段为 `instance_config_updates`。

注意协议和实现的差异。[当前 V2 客户端](https://github.com/alibaba/loongcollector/blob/main/core/config/common_provider/CommonConfigProvider.cpp)在拉取两类配置时都检查 `FetchContinuousPipelineConfigDetail` 标志。仅设置 `FetchInstanceConfigDetail` 不会触发独立的实例配置请求。启用分离拉取时，客户端使用 `FetchConfigResponse` 中的更新列表写入或删除文件。即使心跳中已给出 `version: -1`，对应的拉取响应仍需返回同名、版本为 `-1` 的 `ConfigDetail`。返回空列表会保留本地配置。两类拉取请求的列表都可能为空。
