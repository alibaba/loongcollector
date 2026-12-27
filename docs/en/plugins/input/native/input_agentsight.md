# input_agentsight plugin

## Overview

`input_agentsight` observes requests and responses when applications such as OpenClaw and Hermes call large language models. It supports API formats including OpenAI and Anthropic.

Use this input in an authorized Linux x86-64 environment with the matching version of `libagentsight.so`. The instance switch `enable_ebpf_agentsight` is on by default. This input is a global singleton. Logs can include prompts, tool arguments, request headers, or response bodies. Evaluate the collection scope with synthetic data first and restrict log access and retention. The `MessageDeltaOnly` setting controls incremental output and does not redact sensitive data.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

dev

## Recommended version

* Use LoongCollector v3.3.4 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `input_agentsight`. |
| ProbeConfig | object | No | / | AgentSight probe settings. **Omitting the entire object** uses the defaults for all its fields. |
| ProbeConfig.Verbose | int | No | `0` | Set to `1` to enable verbose eBPF logging. |
| ProbeConfig.LogPath | string | No | `""` | Output path for eBPF runtime logs. |
| ProbeConfig.CmdlineWhitelist | array | No | See below | Process inclusion rules. Each entry contains a nonempty `AgentType` and an `Args` array of strings. The patterns in `Args` match process arguments in order. |
| ProbeConfig.CmdlineBlacklist | array | No | `[]` | Process exclusion rules. This two-dimensional array of strings contains one set of argument patterns per entry. A match excludes the process and takes precedence over HTTPS inclusion rules. |
| ProbeConfig.Https | []string | No | 7 built-in rules | Select processes by the hostnames they access. Matching is case-insensitive and supports the `*` wildcard. An empty effective list enables the built-in rules. This list does not restrict which destination domains a selected process can report. |
| ProbeConfig.Http | []string | No | `[]` | Plaintext HTTP targets. Each entry can be a port, IPv4 address, IPv4 address and port, or domain name. An empty list disables plaintext HTTP collection. |
| ProbeConfig.EventStreamFormat | bool | No | `true` | By default, a model call produces separate request and response logs. Set to `false` to combine them into one record. |
| ProbeConfig.MessageDeltaOnly | bool | No | `true` | By default, the plugin omits the full `gen_ai.input.messages` field. Incremental messages, system instructions, tool definitions, and replies may still contain the original text. |
| ProbeConfig.RawHttpsFallback | bool | No | `false` | When enabled, HTTPS exchanges that the plugin does not recognize as model calls may also produce request and response logs. Review the collection scope and privacy risks below before use. |

After loading the configuration, check the runtime logs for probe capabilities and the effective scope of the rules.

* In `AgentSight symbols loaded`, check `procfs_root_api` and `raw_https_api`. Without the former, the library still reads its own `/proc` and may miss processes in other PID namespaces. Without the latter, raw HTTPS fallback remains unavailable even when `RawHttpsFallback` is enabled.
* In `applied config rules`, first check `cmdline_api`, `https_api`, and `http_api`. If `cmdline_api` is `false`, both inclusion and exclusion rules for command lines are skipped. Other rules can still trigger collection. The `cmdline_allow_rows_applied` value counts inclusion rules prepared for submission and may be nonzero even if the API is unavailable.
* Compare `user_cmdline_whitelist`, `user_cmdline_blacklist`, and any parsing warnings with the configuration. Check `builtin_cmdline_allow_injected` and `builtin_https_allow_injected` to see whether built-in rules are active. In an isolated environment, use synthetic requests that should be included and excluded to verify both cases.
* If you see an `AgentSight http target rejected` warning, check the target format. Verify that selection and exclusion rules work before processing real traffic.

### SLS log topic

To assign the same topic to LLM logs and raw HTTP logs from this configuration, set the topic name in `global` at the same level as `inputs`.

```yaml
global:
  TopicType: custom
  TopicFormat: agentsight-prod
```

Once the configuration takes effect, query `__topic__: "agentsight-prod"` in the destination Logstore to find newly collected logs.

### Container metadata tags added automatically

For an authorized container deployment, mount the host's `/proc` read-only at `/logtail_host/proc` inside the collector and verify that container discovery can retrieve metadata from the target runtime. The presence of `/logtail_host` only indicates that the collector can detect container mode. After matching a container, the plugin adds the following group tags to the event group.

| Tag key | Description |
| --- | --- |
| `_container_name_` | Container name |
| `_image_name_` | Image name |
| `_container_ip_` | Container IP address |
| `_pod_name_` | Pod name (Kubernetes) |
| `_namespace_` | Namespace (Kubernetes) |
| `_pod_uid_` | Pod UID (Kubernetes) |

The plugin passes through custom container metadata, such as extra tags from environment settings, using the original keys. SLS displays these keys with the `__tag__:` prefix. The `container.id` field in the log body stays unchanged. See the field table below.

**When container tags are unavailable**, events still appear without them in the following cases.

- The collector runs outside a container, for example directly on the host.
- The process runs outside a container, so `container.id` is empty.
- The container has just exited and is no longer in the snapshot, or the event predates the first snapshot after startup, typically by a few seconds.
- `container.id` differs from the full 64-character container ID.

### Raw HTTP logs with `RawHttpsFallback: true`

AgentSight emits these logs only when it cannot interpret the traffic as a GenAI operation. Raw HTTP and `gen_ai.*` logs are **mutually exclusive** for a given exchange.

Each complete exchange produces **two** logs in one `PipelineEventGroup`. They share `http.exchange.id` for correlation. The `event.name=http.request` log uses the request start time, and `http.response` uses the request end time. Each record has **its own** `event.id`. The `event.sequence` field orders the request (1) and response (2). This separates identity, correlation, and ordering just as `gen_ai.*` logs use `event.id`, `gen_ai.step.id`, and `gen_ai.event.sequence`.

If the status code is `0` and both the response headers and body are empty, only the request is logged. If headers or a body are available, the plugin logs the response even with status code `0`.

Subtract the two log timestamps to obtain the duration. There is no separate duration field. The `EventStreamFormat` setting has no effect on these logs.

**Common fields**

| Field | Description |
| --- | --- |
| `event.name` | `http.request` or `http.response`, distinguishing these events from the `gen_ai.*` stream. |
| `event.id` | Unique event ID. The request and response have separate IDs within an exchange. |
| `http.exchange.id` | HTTP exchange ID. Pair requests and responses by this field. |
| `event.sequence` | Order within an exchange. The request is `1` and the response is `2`. When `duration_ns == 0`, the timestamps are identical, so this field is the only way to order the two records. |
| `pid` / `comm` | Process ID and name. |
| `cmdline` | Process command line with arguments joined by spaces, truncated to 127 bytes. Omitted if empty, for example after process exit. |
| `agent.type` | Application type supplied by the probe, converted to lowercase. Omitted if empty. |
| `container.id` | Container ID parsed from `/proc/<pid>/cgroup`. Omitted for processes outside containers. In container deployments, container metadata also appears in group tags as described above. |
| `url.scheme` | Always `https`. |
| `time_unix_nano` / `observed_time_unix_nano` | Same as in `gen_ai.*` logs. |

Raw HTTP events have no `gen_ai.*` fields. To analyze both streams, map `agent.type` and `gen_ai.agent.type` to the same column. Process identifiers help with troubleshooting but cannot reliably identify the session of a model call.

**Fields specific to `http.request`**

| Field | Description |
| --- | --- |
| `http.request.method` / `url.path` | Request method and path. **The full URL is omitted.** |
| `server.address` / `server.port` | Destination host and port from the `host` request header (`:authority` for HTTP/2). |
| `user_agent.original` | Client user agent from `user-agent`. The plugin uses the stable OpenTelemetry field name and omits `http.request.header.user-agent`.|
| `http.request.header.<lowercase-header-name>` | Limited to `content-type`, `content-length`, and `traceparent`. See the notes below. |
| `http.request.body.content` / `.size` | See Body fidelity below. |

**Fields specific to `http.response`**

| Field | Description |
| --- | --- |
| `http.response.status_code` / `is_sse` | Response status code and whether the response uses SSE. |
| `http.response.header.<lowercase-header-name>` | **One field per header** following the OpenTelemetry semantic conventions, for example `http.response.header.content-type`. Names are lowercase. **The plugin omits sensitive or invalid headers and includes up to 64 per log.** See below. |
| `http.response.body.content` / `.size` | See Body fidelity below. |

#### Body fidelity

`http.request.body.content` and `http.response.body.content` contain text. The `.size` suffix gives the byte length of the output text. When the library converts bytes to UTF-8 strings, it may replace undecodable sequences with `U+FFFD` and change the length.

| Payload type | How to interpret the output |
| --- | --- |
| JSON or plain text | Check the character encoding and whether the content is complete. Compare the length with `Content-Length` only if encoding and transfer framing are unchanged. |
| Compressed or chunked text | Output depends on the protocol, transfer headers, and decompression. Removing chunk framing or decompressing the payload can change its length. |
| Binary data such as images or Protobuf | Conversion may be irreversible, and logs have no separate flag for this condition. Do not use them to reconstruct the original message or count network bytes. |

#### Framing and decompression for requests and responses

| Scenario | Processing |
| --- | --- |
| HTTP/1 request | The library reads the request body as bytes and converts it to text. Chunk framing or compressed content may remain. |
| Regular HTTP/1 response | The library attempts to remove chunk framing and decompress the body based on the transfer headers. It may retain the original content if decoding fails or the decompression limit is exceeded. |
| HTTP/1 server-sent events (SSE) | The library parses and reassembles events. The result may differ from the original bytes. |
| HTTP/2 requests and responses | The library assembles bodies from HTTP/2 frames and attempts decompression according to the content encoding. |

Only `content-type`, `content-length`, and `traceparent` appear as `http.request.header.*` fields. The host, user agent, and other information may also appear in dedicated fields.

The plugin lowercases response header names, skips names that violate HTTP header syntax, and excludes `set-cookie`, `set-cookie2`, `www-authenticate`, `proxy-authenticate`, `authorization`, `proxy-authorization`, `x-api-key`, `api-key`, `x-auth-token`, and `x-amz-security-token`. Each log contains up to 64 response headers. Some fields may be missing if header names cannot be decoded.

**These filters do not guarantee redaction.** Custom headers, command lines, paths, and bodies may still contain personal information or credentials. Review sample content before testing, restrict who can read the results, and set a retention period.

#### Collection scope of the `Https` domain list

`Https` selects processes for observation. Once a command-line or domain rule selects a process, enabling `RawHttpsFallback` can also capture its non-model traffic to other domains, including health checks and telemetry requests.

Other processes on a shared host may access the same domains. Keep `RawHttpsFallback: false` whenever possible. Check the scope with synthetic requests in an isolated environment. Exclude specific processes with `CmdlineBlacklist`. Plaintext HTTP uses separate destination rules under `Http`.

### Naming conventions for `AgentType`

The **command-line inclusion list** specifies the **agent type**. The plugin writes the matched value to `gen_ai.agent.type`.

These naming conventions for `AgentType` are **recommended** and optional.

- Use only **lowercase letters**, **digits**, and **hyphens** (`-`).
- Start and end with a letter or digit. Avoid a leading or trailing `-`.
- Join words with a **single** hyphen. Avoid spaces, underscores, and camel case.

| Recommended | Avoid |
| --- | --- |
| `openclaw` | `OpenClaw`, `open_claw` |
| `claude-code` | `Claude Code`, `claude_code` |
| `hermes` | `Hermes` |
| `cosh` | `Cosh` |
| `codex` | `Codex` |

`AgentType` must be a nonempty string. The library lowercases the application type before emitting it. Use consistent spelling to simplify aggregation.

### Precedence and defaults

#### How inclusion and exclusion rules work

The plugin makes **two independent decisions**.

- **Encrypted HTTPS traffic** uses **process-level selection**. The `CmdlineBlacklist`, `CmdlineWhitelist`, and `Https` settings determine which processes are included.
- **Plaintext HTTP traffic** uses **destination-level selection**. The `Http` list matches the destination port, IP address, or domain name regardless of process.

The two decisions are independent. Rules within the same list use **OR** logic. Any one match is sufficient.

##### 1. Encrypted HTTPS collection by process

The plugin evaluates each process in the following **fixed order**. See Defaults below for omitted settings.

1. If `CmdlineBlacklist` matches, **exclude the process**. Command-line exclusions take precedence.
2. If no exclusion matches and `CmdlineWhitelist` matches, **include the process**.
3. If the process is still unselected and it accesses a domain matching `Https`, **include the process**.
4. If none of these rules match, **exclude the process**.

```mermaid
graph TD
    A["Select process for HTTPS collection?"] --> B{"Matches CmdlineBlacklist?"}
    B -->|Yes| N["Exclude"]
    B -->|No| C{"Matches CmdlineWhitelist?"}
    C -->|Yes| Y["Include"]
    C -->|No| D{"Accesses a domain matching Https?"}
    D -->|Yes| Y
    D -->|No| N
```

For example, if you configure only command-line exclusions and omit `Https`, the default `Https` list still applies. If you specify only `Https` and omit both command-line lists, the default command-line inclusion rules below still apply.

##### 2. Plaintext HTTP collection by destination

`Http` is a **destination allowlist** independent of the process. Traffic matches by `:port`, `IP`, `IP:port`, or `domain`.

```mermaid
graph TD
    A["Collect plaintext HTTP traffic?"] --> B{"Destination matches Http?"}
    B -->|Yes| Y["Collect traffic"]
    B -->|No| N["Skip traffic"]
```

An empty `Http` list **disables all plaintext HTTP collection** (the default). A nonempty list collects only matching destinations.

#### Command-line rule precedence and built-in defaults

1. **Exclusions take precedence.** If a process matches both lists, **the exclusion wins**.
2. **Inclusion rules** use **OR** logic. A match on any rule is sufficient.
3. If both `CmdlineWhitelist` and `CmdlineBlacklist` are empty after parsing, the plugin uses the built-in inclusion rules below. A valid rule in either list activates the custom configuration.
4. An explicit `CmdlineWhitelist: []` fails validation. To use the built-in inclusion rules, omit both command-line lists.
5. If `CmdlineBlacklist` has the wrong type or contains an invalid row, the collector warns and skips the invalid entry. For example, `[["private*"]]` specifies an exclusion. Writing `["private*"]` instead leaves that exclusion inactive. If both lists are empty after parsing, the built-in inclusion rules also take effect.

**Default `CmdlineWhitelist` (9 rules)**

| AgentType | Args (glob patterns for command-line arguments) |
| --- | --- |
| `hermes` | `hermes*` |
| `hermes` | `*python*`, `*hermes*` |
| `hermes` | `*python*`, `-m`, `*hermes*` |
| `cosh` | `node*`, `*/usr/bin/co*` |
| `cosh` | `node*`, `*/usr/bin/cosh*` |
| `cosh` | `node*`, `*/usr/bin/copliot*` |
| `cosh` | `node*`, `*copilot-shell*` |
| `openclaw` | `*openclaw-gatewa*` |
| `openclaw` | `node*`, `*openclaw*` |

The spelling `copliot` in the table matches the [built-in rule](https://github.com/alibaba/loongcollector/blob/main/core/ebpf/plugin/agentsight/AgentsightManager.cpp). Use the actual arguments of your process in custom rules.

#### Example of custom command-line rules

This example replaces only the built-in command-line rules. Because `Https` is omitted, the seven built-in domain rules remain active. A process whose command line does not match the following rules may still be selected when it accesses one of those domains.

```yaml
ProbeConfig:
  CmdlineWhitelist:
    - AgentType: openclaw
      Args: ["node*", "*openclaw*"]
    - AgentType: claude-code
      Args: ["node*", "*claude*"]
```

#### Https rule precedence and built-in defaults

1. **Https rules** use **OR** logic. A match on any rule is sufficient.
2. The seven built-in rules can apply when you omit `Https`, supply an empty array, use the wrong type, or provide no valid entries. Do not use an empty array to disable HTTPS collection. At least one valid custom rule replaces the built-in list.

**Default `Https` list (7 rules)**

| Domain | Description |
| --- | --- |
| `api.openai.com` | OpenAI |
| `api.anthropic.com` | Anthropic |
| `dashscope.aliyuncs.com` | Alibaba Cloud Model Studio DashScope compatibility endpoint for China (Beijing) |
| `dashscope-intl.aliyuncs.com` | Alibaba Cloud Model Studio DashScope compatibility endpoint for Singapore |
| `dashscope-us.aliyuncs.com` | Alibaba Cloud Model Studio DashScope compatibility endpoint for the US (Virginia) |
| `coding.dashscope.aliyuncs.com` | Alibaba Cloud Model Studio Coding Plan |
| `*.maas.aliyuncs.com` | Model Studio domains for dedicated workspaces, trials, Token Plan, and other services |

> The built-in list describes the probe's matching rules. To connect an application to Model Studio, refer to the [current service endpoints](https://www.alibabacloud.com/help/en/model-studio/base-url) for your region and billing plan. For example, `{WorkspaceId}.{region}.maas.aliyuncs.com`, `trial.cn-beijing.maas.aliyuncs.com`, and `token-plan.cn-beijing.maas.aliyuncs.com` all match `*.maas.aliyuncs.com` because `*` can span multiple `.` separators.
>
> For HTTPS traffic, wildcard domains apply to TLS Server Name Indication (SNI) matching. Process discovery by TCP destination IP skips wildcard domains that cannot be resolved directly. Check the matching behavior with synthetic requests in your target environment.

#### Http rule precedence and defaults

1. **Http entries** use **OR** logic. Any one match is sufficient, regardless of order.
2. **Each entry** can use one of four forms.
   - `:port`, such as `:8080`, matches that destination port on any IP address.
   - `IP`, such as `10.0.0.1`, matches any port on that destination IPv4 address.
   - `IP:port`, such as `10.0.0.1:9090`, matches the exact destination IPv4 address and port.
   - A `domain` such as `model-svc.default.svc` or `*.internal.svc` matches dynamically according to name resolution at **runtime**.
3. **Default behavior.** An **empty** `Http` list adds no default entries. Plaintext HTTP collection is **off by default**.

#### How `gen_ai.agent.type` is set

The probe determines the application type from command-line matches. The collector writes `gen_ai.agent.type` only when the type is nonempty. Domains, IP addresses, and ports in `Https` and `Http` do not directly set the application type. If you configure only `Https`, the built-in command-line rules still apply.

### Custom command-line rules

**Each entry** is an inclusion rule object with two fields.

| Field | Description |
| --- | --- |
| `AgentType` | Type identifier written to `gen_ai.agent.type` on a match, for example `openclaw`. Multiple rules can share the same `AgentType`. See the naming conventions above. |
| `Args` | Array of glob patterns matched by position against process arguments (`argv` as shown in `/proc/<PID>/cmdline`). |

In the current terminal, set `PID` to the ID of a test process you have permission to inspect. Check each argument before writing a glob. Command lines may contain credentials. Do not share the raw output.

```bash
tr '\0' '\n' < "/proc/${PID:?Set PID first}/cmdline"
```

Each argument uses a **glob**. Use `"*"` for positions that can match anything.

**Prefix matching.** If `Args` has **fewer** entries than the command line, the plugin matches only the first N arguments by position. **Extra arguments are ignored.** For example, `Args: ["node*", "*openclaw*"]` matches `node openclaw.js gateway` and ignores the third argument, `gateway`. To constrain subsequent arguments, extend `Args` with the corresponding patterns. A rule with **more** entries in `Args` than arguments does not match.

**Example** to place under `ProbeConfig`

```yaml
ProbeConfig:
  CmdlineWhitelist:
    - AgentType: openclaw
      Args: ["node*", "*openclaw*"]
    - AgentType: hermes
      Args: ["*python*", "*hermes*"]
```

When a process matches several rules, **the plugin still collects it**. The `gen_ai.agent.type` field takes the `AgentType` value of the **first matching rule**. Put specific rules first or avoid overlapping patterns to make the type predictable.

### Custom Https rules

`Https` matches hostnames accessed by the process, ignoring case. The defaults include six exact hostnames and one wildcard pattern, `*.maas.aliyuncs.com`. Custom lists can also use `*`. Place the following snippet under `ProbeConfig` in the `input_agentsight` configuration.

```yaml
Https:
  - "api.openai.com"
  - "dashscope.aliyuncs.com"
  - "*.anthropic.com"
```

### Custom Http rules

Each entry in `Http` can be a `:port`, `IP`, `IP:port`, or a domain name (including a glob). Combine these forms as needed. Matching any entry selects the corresponding plaintext HTTP traffic. Choose only authorized destinations and place the following snippet under `ProbeConfig` in the `input_agentsight` configuration.

```yaml
Http:
  - ":8080"
  - "10.0.0.1:9090"
  - "model-svc.default.svc"
  - "*.internal.svc"
```

### Codex collection support

HTTPS collection depends on the application's TLS implementation and build and on whether the probe can locate the required functions. Some Codex CLI builds with stripped symbols may be unrecognizable. Use synthetic inputs in an approved test environment and check the probe logs. A process rule match alone does not confirm successful collection.

### `EventStreamFormat: false` (combined logs)

Each LLM call produces **one** log containing both request and response fields. See the table below.

- Both `event.name` and `event.id` are **omitted**.
- The timestamp marks the **request start**.
- The same log may include `gen_ai.request.model`, `gen_ai.response.id`, `status_code`, `gen_ai.response.duration`, and `gen_ai.response.finish_reasons` (a JSON array).

`Http` and `Https` control **which traffic is collected**. They do not change whether logs are combined or split.

### `EventStreamFormat: true` (default, separate request and response logs)

A model call produces a request and a response log in the same log group. A turn can contain several calls. When available, combine `gen_ai.session.id`, `gen_ai.turn.id`, and `gen_ai.step.id` to pair the records.

| `event.name` | Timestamp | Main fields |
| :--- | :--- | :--- |
| `gen_ai.model.request` | Request start | `gen_ai.input.messages` (**every** nonempty value with `MessageDeltaOnly: false`), `gen_ai.input.messages_delta`, `gen_ai.system_instructions_hash` and `gen_ai.tool.definitions_hash` when nonempty, `gen_ai.system_instructions` and `gen_ai.tool.definitions` when the corresponding hash has changed since the previous call in the session, `gen_ai.request.model`, `server.*`, `time_unix_nano`, and `observed_time_unix_nano` |
| `gen_ai.model.response` | Request end (start plus duration) | `gen_ai.output.messages` when nonempty, `gen_ai.response.id`, `gen_ai.response.model` when nonempty, `gen_ai.response.finish_reasons`, `gen_ai.usage.*` (token counts without costs), `status_code`, `is_sse`, `gen_ai.response.duration`, and `gen_ai.provider.name` |

Both logs can include `event.id` (split mode only), `gen_ai.session.id`, `gen_ai.turn.id`, `pid`, `comm`, `cmdline`, `container.id`, `gen_ai.agent.type`, and `gen_ai.provider.name`.

### Fields across combined and split modes

| Field | Type | Description |
| :--- | :--- | :--- |
| `event.id` | string | Present only with `EventStreamFormat: true`. Each request and response has its own ID. |
| `event.name` | string | Either **`gen_ai.model.request`** or **`gen_ai.model.response`**. Present only with `EventStreamFormat: true`. |
| `gen_ai.session.id` | string | User session ID. |
| `gen_ai.turn.id` | string | Turn ID within a session. |
| `gen_ai.response.id` | string | Response ID for one model call. |
| `pid` | string | Process ID as a decimal string. |
| `comm` | string | Process name. |
| `cmdline` | string | Process command line. The plugin reads `argv` from `/proc/<PID>/cmdline`, joins arguments with spaces, and keeps up to 127 bytes. Omitted when the command line is unavailable, for example after process exit. |
| `container.id` | string | Container ID resolved by AgentSight from the PID. Omitted for processes outside containers or if lookup fails. Container deployments can also add the group tags described above. |
| `gen_ai.agent.type` | string | Agent **type**, such as `openclaw` or `claude-code`, from the command-line inclusion list. |
| `time_unix_nano` | string | Event time in Unix nanoseconds as a decimal string. Matches the timestamp used by `SetLogTimestampFromNs`. |
| `observed_time_unix_nano` | string | Observation time as a decimal string, **equal to** `time_unix_nano`. |
| `gen_ai.response.duration` | string | Model call duration in whole milliseconds as a decimal string. The fractional part is truncated. |
| `server.address` | string | Server hostname parsed from the request URL, when available. |
| `server.port` | string | Server port, present only if specified explicitly in the URL. |
| `gen_ai.provider.name` | string | Model provider. |
| `gen_ai.request.model` | string | Model name in combined logs or in the request log in split mode. |
| `gen_ai.step.id` | string | In split mode, a nonempty turn ID produces step identifiers such as `{turn.id}:s1` and `{turn.id}:s2`. Both halves of a call share the same ID. |
| `gen_ai.event.sequence` | string | Logical sequence number assigned to requests and responses in split mode. Omitted when both the session and turn IDs are empty. |
| `gen_ai.response.model` | string | Included in the response log only when `EventStreamFormat: true` and the model name is nonempty. The [current implementation](https://github.com/alibaba/loongcollector/blob/main/core/ebpf/plugin/agentsight/AgentsightManager.cpp) uses the same source as `gen_ai.request.model`. This field cannot tell you whether the server switched models. |
| `status_code` | string | HTTP status code as a decimal string such as `200`, in combined or response logs. |
| `is_sse` | string | Whether the connection uses server-sent events (SSE). The value is `1` for yes and `0` for no. |
| `gen_ai.response.finish_reasons` | string | Finish reasons as a **JSON array string**, such as `["stop"]` or `["tool_calls","stop"]`. The plugin extracts reasons from `output.messages` including nested `parts`. A single reason still appears in a one-element array. |
| `is_usage_from_api` | string | Source of usage data. A value of `true` indicates usage reported by the API. A value of `false` indicates a local estimate. |
| `gen_ai.usage.input_tokens` | string | Number of tokens sent to the model as a decimal string. |
| `gen_ai.usage.output_tokens` | string | Number of output tokens as a decimal string. |
| `gen_ai.usage.total_tokens` | string | Total tokens for this request as a decimal string. |
| `gen_ai.usage.cache_creation.input_tokens` | string | Number of input tokens newly written to the cache for this request as a decimal string. |
| `gen_ai.usage.cache_read.input_tokens` | string | Number of input tokens read from the cache for this request as a decimal string. |
| `gen_ai.input.messages` | string | Full JSON array of input messages for the current LLM request. Included **every time** it is nonempty, **only** with `MessageDeltaOnly: false`. |
| `gen_ai.input.messages_delta` | string | New input since the previous call in the same session as a JSON array string. Excludes `role=system` messages. Omitted if empty. |
| `gen_ai.system_instructions_hash` | string | SHA-256 digest of the JSON array of system messages extracted from the request. Present in hexadecimal when nonempty, for detecting changes. |
| `gen_ai.system_instructions` | string | System messages as a JSON array string. Included **only when** `gen_ai.system_instructions_hash` has changed since the previous call in the same session. |
| `gen_ai.tool.definitions_hash` | string | SHA-256 digest of the JSON tool definitions in the request. Present in hexadecimal when nonempty, for detecting changes. |
| `gen_ai.tool.definitions` | string | JSON array of tool definitions in the request. Included **only when** `gen_ai.tool.definitions_hash` has changed since the previous call in the same session. |
| `gen_ai.output.messages` | string | Model replies serialized as JSON. Included whenever nonempty, **independently of** `MessageDeltaOnly`. |

All log keys and values in this table are **strings**. Numeric fields use decimal text, including `is_sse` and its `1` or `0` values.

### `MessageDeltaOnly` and input fields

- With `MessageDeltaOnly: true` (default), the plugin omits the full `gen_ai.input.messages`. It includes `gen_ai.input.messages_delta` when nonempty, `gen_ai.system_instructions_hash` and `gen_ai.tool.definitions_hash` when nonempty, and the full system instructions or tool definitions when their hashes change. This setting **does not affect** `gen_ai.output.messages`.
- With `MessageDeltaOnly: false`, the full `gen_ai.input.messages` is included **every time** it is nonempty. The plugin still uses hash changes to decide when to emit full system instructions and tool definitions. **Switching turns does not reset** session state. Input usually accumulates within the same session.

#### Sessions, `gen_ai.step.id`, and `gen_ai.event.sequence`

- The plugin tracks input by **`gen_ai.session.id`**, falling back to `gen_ai.turn.id` when there is no session ID. It **retains state across turns** within a session. It keeps up to **4096** sessions and evicts the least recently used entry when the limit is exceeded.
- **`gen_ai.turn.id`** is a separate field supplied by the library's conversation ID.
- In split mode, calls in the same turn receive consecutive `gen_ai.step.id` values starting with `{turn.id}:s1`. The field is omitted if there is no turn ID.
- In split mode, requests and responses receive consecutive `gen_ai.event.sequence` values, such as 1 and 2 for the first pair, then 3 and 4. Numbering starts at 1 again on a new turn or when cached state is rebuilt. With neither a session nor a turn ID, the plugin skips sequence numbering. Combined mode omits both the step ID and the sequence number.

Sequence numbers indicate generation order only. The collector updates sequence numbers and message deltas before queue insertion. If insertion fails, downstream systems may see gaps and later deltas may be insufficient to recover missed messages. Look for `Agentsight push queue failed` in the logs. If you require full input for every call, consider `MessageDeltaOnly: false` within the authorized scope and account for sensitive data and increased log volume.

#### Full `gen_ai.input.messages`

- With `MessageDeltaOnly: false`, each LLM call includes the full input array on the request side whenever the array is nonempty.
- With `MessageDeltaOnly: true`, the plugin **omits** the full input but still includes nonempty `gen_ai.input.messages_delta`. To compute the delta, the plugin tracks the previous message count and H_in (normalized role and parts) per session. H_out keeps only the **role**, so a reply can match a replay in the next turn even if `parts` or tool call IDs differ.

#### Deduplication of system instructions and tool definitions by hash

- `gen_ai.system_instructions_hash` contains the SHA-256 digest of the output of `ExtractSystemInstructionsJson`. It appears on **every call** when nonempty.
- `gen_ai.tool.definitions_hash` contains the SHA-256 digest of the original tools JSON. It appears on **every call** when nonempty.
- The full `gen_ai.system_instructions` and `gen_ai.tool.definitions` appear **only when** the corresponding hash differs from the previous call in the session. The first call counts as a change.

See `gen_ai.input.messages` and `gen_ai.input.messages_delta` in the field table above.

### `EventStreamFormat: false` with `MessageDeltaOnly: true` (compact combined logs)

- Each LLM call produces **one** record, without `event.name` or `event.id`. The timestamp marks the request start.
- **Included fields** cover correlation, HTTP and `usage` metadata, nonempty `gen_ai.input.messages_delta`, nonempty system and tool hashes, full system instructions and tool definitions when their digests change, and nonempty `gen_ai.output.messages`.
- **Omitted fields** include the full `gen_ai.input.messages` and the separate `gen_ai.model.request` and `gen_ai.model.response` events.

## Examples

### Collect agent interactions with an LLM

Use an authorized test application and a compatible model API on an isolated Linux test host. Replace `llm.example.test` with the hostname of your test service and adjust `Args` to match the actual process. Review the process selection before loading the configuration. The example sets `MessageDeltaOnly: false` to show the full input. Send synthetic content only.

```yaml
enable: true
inputs:
  - Type: input_agentsight
    ProbeConfig:
      CmdlineWhitelist:
        - AgentType: openclaw
          Args: ["node*", "*openclaw*"]
      CmdlineBlacklist:
        - ["node*", "*webpack*"]
      Https:
        - "llm.example.test"
      EventStreamFormat: false
      MessageDeltaOnly: false
      RawHttpsFallback: false
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

Make a test call and check the application type and model fields in stdout. These synthetic event excerpts omit group tags and some metadata. Parse the message array strings as JSON when reading them.

- In combined mode, one call produces one log. Response duration is in milliseconds.

```json
{
  "gen_ai.agent.type": "openclaw",
  "gen_ai.session.id": "example-session",
  "gen_ai.turn.id": "example-turn",
  "gen_ai.provider.name": "openai",
  "time_unix_nano": "1735689600000000000",
  "gen_ai.request.model": "demo-model",
  "gen_ai.input.messages": "[{\"role\":\"user\",\"parts\":[{\"type\":\"text\",\"content\":\"Hello\"}]}]",
  "gen_ai.response.duration": "250",
  "status_code": "200",
  "gen_ai.output.messages": "[{\"role\":\"assistant\",\"parts\":[{\"type\":\"text\",\"content\":\"Hi\"}]}]"
}
```

- To test split mode separately, change the two options under `ProbeConfig` in the same configuration as shown below. Reload it and then make another call.

```yaml
EventStreamFormat: true
MessageDeltaOnly: false
```

The request and response each have their own `event.id`. In this example, pair them by `gen_ai.step.id` and sort numerically by `gen_ai.event.sequence`.

**`gen_ai.model.request`**

```json
{
  "event.id": "8c0f2b45-d7cc-4913-806c-c07803560c41",
  "event.name": "gen_ai.model.request",
  "gen_ai.agent.type": "openclaw",
  "gen_ai.session.id": "example-session",
  "gen_ai.turn.id": "example-turn",
  "gen_ai.provider.name": "openai",
  "gen_ai.step.id": "example-turn:s1",
  "gen_ai.event.sequence": "1",
  "time_unix_nano": "1735689600000000000",
  "gen_ai.request.model": "demo-model",
  "gen_ai.input.messages": "[{\"role\":\"user\",\"parts\":[{\"type\":\"text\",\"content\":\"Hello\"}]}]"
}
```

**`gen_ai.model.response`**

```json
{
  "event.id": "a624e5f6-751f-40fb-baf9-124be99e4549",
  "event.name": "gen_ai.model.response",
  "gen_ai.agent.type": "openclaw",
  "gen_ai.session.id": "example-session",
  "gen_ai.turn.id": "example-turn",
  "gen_ai.provider.name": "openai",
  "gen_ai.step.id": "example-turn:s1",
  "gen_ai.event.sequence": "2",
  "time_unix_nano": "1735689600250000000",
  "gen_ai.response.duration": "250",
  "status_code": "200",
  "gen_ai.output.messages": "[{\"role\":\"assistant\",\"parts\":[{\"type\":\"text\",\"content\":\"Hi\"}]}]"
}
```
