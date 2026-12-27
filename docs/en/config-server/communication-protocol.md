# Communication protocol

The LoongCollector community and Bilibili developed this protocol together.

This page covers the V1 API of the community ConfigServer and the V2 agent protocol supported by LoongCollector. Check your [instance configuration](usage-instructions.md) before connecting.

## Common parameters

`ip:port` is the server's listening address. The V1 routes and methods below follow the [community server implementation](https://github.com/iLogtail/ConfigServer/blob/fd64f6c98c137ac1e57391788bc423f53c32804a/router/router.go). Paths are case-sensitive and have no trailing slash. The client sends binary Protocol Buffers over HTTP with the header `Content-Type: application/x-protobuf`.

## API responses

Generate the client from the [V1 Agent messages](https://github.com/alibaba/loongcollector/blob/main/config_server/protocol/v1/agent.proto) and [V1 user messages](https://github.com/alibaba/loongcollector/blob/main/config_server/protocol/v1/user.proto). Each request includes a `request_id`. When implementing a client, check the HTTP status, decode the corresponding Protobuf message, and verify the request ID and application status. The user API returns the request ID in `response_id`. The Agent API uses `request_id`. The parameter and response tables below omit these common fields.

| Field | Type | Description |
| --- | --- | --- |
| response_id or request_id | string | Must match the request identifier. |
| code | RespCode | Application status. `ACCEPT` indicates success. |
| message | string | Description of the result from the server. |

V2 uses [separate message definitions](https://github.com/alibaba/loongcollector/blob/main/config_server/protocol/v2/agentV2.proto). Responses include a byte string `request_id` and a `common_response` containing `status` and `errorMessage`. Do not mix V1 and V2 messages. See the [V2 management protocol](https://github.com/alibaba/loongcollector/blob/main/config_server/protocol/v2/README.en.md) for the complete field definitions and message sequence.

Keep the following limitations in mind when integrating with the current collector.

- If the HTTP transfer succeeds, the Agent may process a response body even when the status code is outside the 2xx range. V1 compares `request_id` but does not filter changes by `code`. V2 checks neither the response `request_id` nor `common_response.status`. Both versions ignore the return value of `ParseFromString`.
- Echo the ID of each request in the corresponding response. If a heartbeat fails, clear all change lists, including deletion entries. A failed V2 fetch must also contain no updates. In V1, announce additions or changes in a heartbeat only when the full configuration is ready to fetch. See `/Agent/FetchPipelineConfig` below for the consequences of a failed V1 fetch.

## Common data types

The following tables describe V1 messages. The agent API sections explain where V2 differs.

### Agent

Information about a collection agent.

| Parameter | Type | Description |
| - | - | - |
| agent_type | string | Agent type |
| agent_id | string | Unique agent identifier |
| attributes | AgentAttributes | Runtime information |
| tags | string[] | Agent tags |
| running_status | string | Agent status |
| startup_time | int64 | Agent start time |
| interval | int32 | Heartbeat interval |

### AgentAttributes

| Parameter | Type | Description |
| - | - | - |
| version | string | Agent version |
| category | string | Agent category used to fetch `AGENT_CONFIG` |
| ip | string | Agent IP address |
| hostname | string | Agent hostname |
| region | string | Region |
| zone | string | Availability zone |
| extras | `map<string,string>` | Additional agent information |

### AgentGroup

Information about an agent group.

| Parameter | Type | Description |
| - | - | - |
| group_name | string | Unique group identifier |
| description | string | Group description |
| tags | AgentGroupTag[] | Array of group tags |

### AgentGroupTag

A tag on an agent group.

| Parameter | Type | Description |
| - | - | - |
| name | string | Tag name |
| value | string | Tag value |

### CheckStatus enum

Change status returned when checking for configuration updates.

| Value | Description |
| - | - |
| NEW | New configuration |
| DELETED | Deleted configuration |
| MODIFIED | Modified configuration |

### Command

A command the agent receives from ConfigServer.

| Parameter | Type | Description |
| - | - | - |
| type | string | Command type |
| name | string | Command name |
| id | string | Command ID |
| args | `map<string,string>` | Command arguments |

### ConfigCheckResult

Details of a configuration change returned by ConfigServer.

| Parameter | Type | Description |
| - | - | - |
| type | ConfigType | Configuration type |
| name | string | Unique configuration identifier |
| old_version | int64 | Local version |
| new_version | int64 | Latest available version |
| context | string | Configuration context |
| check_status | CheckStatus | Change status |

### ConfigDetail

Collection configuration details.

| Parameter | Type | Description |
| - | - | - |
| type | ConfigType | Configuration type |
| name | string | Unique configuration identifier |
| version | int64 | Configuration version |
| context | string | Configuration context |
| detail | string | Configuration contents |

### ConfigInfo

Information about a configuration included in a request from an agent to ConfigServer.

| Parameter | Type | Description |
| - | - | - |
| type | ConfigType | Configuration type |
| name | string | Unique configuration identifier |
| version | int64 | Configuration version |
| context | string | Configuration context |

### ConfigType enum

Type of configuration.

| Value | Description |
| - | - |
| PIPELINE_CONFIG | Collection configuration |
| AGENT_CONFIG | Agent runtime configuration |

### RespCode enum

Response status codes.

| Value | Description |
| - | - |
| ACCEPT | Request succeeded |
| INVALID_PARAMETER | Invalid request parameters |
| INTERNAL_SERVER_ERROR | Internal server error |

## API reference

Management clients use the user API to manage agent groups, configurations, and their bindings. Use only the grouping features supported by your V1 server. Check available groups and permissions before deployment. The collector initiates agent API calls.

### User API for agent groups

#### `ip:port/User/CreateAgentGroup`

* Create an agent group.
* HTTP method `POST`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| agent_group | AgentGroup, required, no default | New group details |

* The response contains only the common fields.

#### `ip:port/User/UpdateAgentGroup`

* Update an existing agent group.
* HTTP method `PUT`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| agent_group | AgentGroup, required, no default | Updated group details |

* The response contains only the common fields.

#### `ip:port/User/DeleteAgentGroup`

* Delete an agent group.
* HTTP method `DELETE`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| group_name | string, required, no default | Name of the group to delete |

* The response contains only the common fields.

#### `ip:port/User/GetAgentGroup`

* Get an agent group.
* HTTP method `POST`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| group_name | string, required, no default | Name of the group to retrieve |

* Response

| Parameter | Type | Description |
| --- | --- | --- |
| agent_group | AgentGroup | Requested group details |

#### `ip:port/User/ListAgentGroups`

* List all agent groups.
* HTTP method `POST`
* Only common request fields are required.
* Response

| Parameter | Type | Description |
| --- | --- | --- |
| agent_groups | AgentGroup[] | Array of all agent groups |

### User API for collection configurations

#### `ip:port/User/CreateConfig`

* Import a local configuration.
* HTTP method `POST`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| config_detail | ConfigDetail, required, no default | New configuration details |

* The response contains only the common fields.

#### `ip:port/User/UpdateConfig`

* Update an existing configuration.
* HTTP method `PUT`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| config_detail | ConfigDetail, required, no default | Updated configuration details |

* The response contains only the common fields.

#### `ip:port/User/DeleteConfig`

* Delete a saved configuration.
* HTTP method `DELETE`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| config_name | string, required, no default | Name of the configuration to delete |

* The response contains only the common fields.

#### `ip:port/User/GetConfig`

* Get a specific configuration.
* HTTP method `POST`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| config_name | string, required, no default | Name of the configuration to retrieve |

* Response

| Parameter | Type | Description |
| --- | --- | --- |
| config_detail | ConfigDetail | Requested configuration details |

#### `ip:port/User/ListConfigs`

* List all configurations.
* HTTP method `POST`
* Only common request fields are required.
* Response

| Parameter | Type | Description |
| --- | --- | --- |
| config_details | ConfigDetail[] | Array of all configurations |

### User API for binding configurations to agent groups

#### `ip:port/User/ApplyConfigToAgentGroup`

* Bind a configuration to an agent group.
* HTTP method `PUT`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| group_name | string, required, no default | Target group name |
| config_name | string, required, no default | Target configuration name |

* The response contains only the common fields.

#### `ip:port/User/RemoveConfigFromAgentGroup`

* Unbind a configuration from an agent group.
* HTTP method `DELETE`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| group_name | string, required, no default | Target group name |
| config_name | string, required, no default | Target configuration name |

* The response contains only the common fields.

#### `ip:port/User/GetAppliedConfigsForAgentGroup`

* List the configurations bound to an agent group.
* HTTP method `POST`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| group_name | string, required, no default | Target group name |

* Response

| Parameter | Type | Description |
| --- | --- | --- |
| config_names | string[] | Array of configuration names bound to the group |

#### `ip:port/User/GetAppliedAgentGroups`

* List the agent groups bound to a configuration.
* HTTP method `POST`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| config_name | string, required, no default | Target configuration name |

* Response

| Parameter | Type | Description |
| --- | --- | --- |
| agent_group_names | string[] | Array of group names bound to the configuration |

#### `ip:port/User/ListAgents`

* List agents in an agent group.
* HTTP method `POST`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| group_name | string, required, no default | Target group name |

* Response

| Parameter | Type | Description |
| --- | --- | --- |
| agents | Agent[] | Array of all agents in the group and their statuses |

### Agent API for heartbeats

In V1, `HeartBeatRequest.tags` is an array of strings. The V1 client polls every 10 seconds by default, as configured by `config_update_interval`. Echo `request_id` in `HeartBeatResponse` or the client will ignore the update. Heartbeat IDs consist of a fixed prefix and a timestamp with one-second precision. Different instances may use the same ID within a second. Include the instance ID when correlating requests.

#### `ip:port/Agent/HeartBeat`

* Send a heartbeat from the agent to ConfigServer.
* HTTP method `POST`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| agent_id | string, required, no default | Unique agent identifier |
| agent_type | string | The current client sends `iLogtail`. |
| attributes | AgentAttributes | The current client sets `ip` and `version`. |
| tags | string[] | Agent tags |
| running_status | string | The current client sends an empty string. It provides no information about process health. |
| startup_time | int64 | The current client sends 0. This value does not indicate the actual start time. |
| interval | int32 | Heartbeat interval |
| pipeline_configs | ConfigInfo[] | The pipeline configuration names and versions recorded by the client. This list does not confirm that the configurations have taken effect. |
| agent_configs | ConfigInfo[] | The protocol reserves this list for agent configurations. The current client leaves it empty. |

* Response

| Parameter | Type | Description |
| --- | --- | --- |
| pipeline_check_results | ConfigCheckResult[] | Available collection configuration changes |
| agent_check_results | ConfigCheckResult[] | Available runtime configuration changes |
| custom_commands | Command[] | Commands for the agent |

V2 uses `POST /Agent/Heartbeat`. A `HeartbeatRequest` identifies the instance by `instance_id` and includes `sequence_num`, `capabilities`, `agent_type`, `attributes`, key-value `tags`, runtime status, start time, and a configuration inventory. The current client advertises support for continuous collection and instance configurations. The `heartbeat_interval` defaults to 10 seconds. Valid values of `ConfigInfo.status` are `UNSET`, `APPLYING`, `APPLIED`, and `FAILED`.

A `HeartbeatResponse` can return `continuous_pipeline_config_updates` and `instance_config_updates` directly. Each `ConfigDetail` includes a name, a version, a JSON byte string in `detail`, and optional extension fields. Version `-1` removes the corresponding local configuration.

### Agent API for fetching collection configuration changes

#### `ip:port/Agent/FetchPipelineConfig`

* Fetch the pipeline configuration bodies for changes announced in the V1 heartbeat response.
* HTTP method `POST`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| agent_id | string, required, no default | Unique agent identifier |
| req_configs | ConfigInfo[] | For each `NEW` or `MODIFIED` entry in the heartbeat response, copy `name`, `new_version`, and `context` into `name`, `version`, and `context` respectively. Omit `DELETED` entries. |

* Response

| Parameter | Type | Description |
| --- | --- | --- |
| config_details | ConfigDetail[] | Return a `ConfigDetail` with the same name and version for each requested configuration. The `detail` field must contain a complete, nonempty YAML configuration. |

In V1, a `DELETED` entry in the heartbeat triggers deletion. If the only changes are deletions, the client may still send a fetch request with an empty `req_configs` list. Echo the fetch request's `request_id` in the fetch response.

The [current V1 client](https://github.com/alibaba/loongcollector/blob/main/core/config/common_provider/LegacyCommonConfigProvider.cpp) matches configuration bodies by name. If the fetch fails, the fetch response has a mismatched `request_id`, or the response lacks a matching entry, the client can still record the new version and replace the original YAML file with an empty file. Check the files in `conf/continuous_pipeline_config/common/`, the client logs, and actual output. After correcting the server response, increment the version and send the configuration again.

V2 also uses `POST /Agent/FetchPipelineConfig`, with `FetchConfigRequest` and `FetchConfigResponse` as the request and response messages. The client fills `continuous_pipeline_configs` with names and versions from the heartbeat. The server returns `continuous_pipeline_config_updates`.

#### `ip:port/Agent/FetchAgentConfig`

This path belongs to V1. The current [V1 client](https://github.com/alibaba/loongcollector/blob/main/core/config/common_provider/LegacyCommonConfigProvider.cpp) only fetches collection configurations.

* Send the agent's current list of runtime configurations to ConfigServer to retrieve updates.
* HTTP method `POST`
* Parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| agent_id | string, required, no default | Unique agent identifier |
| attributes | AgentAttributes | Agent attributes |
| req_configs | ConfigInfo[] | Configurations the agent requests |

* Response

| Parameter | Type | Description |
| --- | --- | --- |
| config_details | ConfigDetail[] | Complete configurations returned to the agent |

V2 fetches instance configurations through `POST /Agent/FetchInstanceConfig`. The request uses `instance_configs` and the response uses `instance_config_updates`.

The [current V2 client](https://github.com/alibaba/loongcollector/blob/main/core/config/common_provider/CommonConfigProvider.cpp) checks `FetchContinuousPipelineConfigDetail` for both types of fetch. Setting only `FetchInstanceConfigDetail` does not trigger a separate instance configuration request. With separate fetching enabled, the client writes or deletes files from the update lists in `FetchConfigResponse`. Even if the heartbeat specifies `version: -1`, the corresponding fetch response must include the same name with version `-1` in a `ConfigDetail`. An empty response list leaves local configurations in place. Either type of fetch request can contain an empty list.
