# input_agentsight 插件

## 简介

`input_agentsight` 用于观测 OpenClaw、Hermes 等应用调用大模型的请求与响应，支持 OpenAI、Anthropic 等接口格式。

在授权的 Linux x86-64 环境中使用，与当前版本的 `libagentsight.so` 配套部署。实例开关 `enable_ebpf_agentsight` 默认开启。该输入是全局单例。日志可能包含提示词、工具参数、请求头或响应正文。请先用合成数据评估采集范围，限制日志的访问与留存。`MessageDeltaOnly` 控制增量输出，不能用来脱敏。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

dev

## 版本说明

* 推荐版本：LoongCollector v3.3.4 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型。固定为 `input_agentsight` |
| ProbeConfig | object | 否 | / | AgentSight 探测配置。**整体未配置**时所有子项走默认。 |
| ProbeConfig.Verbose | int | 否 | `0` | 设为 `1` 时启用详细的 eBPF 日志。 |
| ProbeConfig.LogPath | string | 否 | `""` | eBPF 运行日志的输出路径。 |
| ProbeConfig.CmdlineWhitelist | array | 否 | 见下文 | 进程允许规则。每项包含非空 `AgentType` 和 `Args` 字符串数组。将 `Args` 中的模式与进程的命令行参数依次匹配。 |
| ProbeConfig.CmdlineBlacklist | array | 否 | `[]` | 进程排除规则，使用二维字符串数组，每项为一组命令行参数模式。匹配时排除该进程，优先于 HTTPS 允许规则。 |
| ProbeConfig.Https | []string | 否 | 内置 7 条 | 根据访问的主机名选择要观测的进程。忽略大小写，支持通配符 `*`。有效列表为空时使用内置规则。它不会限制已选进程上报的目标域名。 |
| ProbeConfig.Http | []string | 否 | `[]` | 明文 HTTP 目标列表。支持端口、IPv4 地址、IPv4 地址与端口的组合或域名。留空时不采集明文 HTTP。 |
| ProbeConfig.EventStreamFormat | bool | 否 | `true` | 默认将一次模型调用拆分为请求和响应两条日志。设为 `false` 时合并为一条日志。 |
| ProbeConfig.MessageDeltaOnly | bool | 否 | `true` | 默认省略完整的 `gen_ai.input.messages`。消息增量、系统指令、工具定义和回复仍可能包含原文。 |
| ProbeConfig.RawHttpsFallback | bool | 否 | `false` | 开启后，未识别为模型调用的 HTTPS 交换也可能输出请求和响应内容。使用前请核对下文的采集范围和隐私风险。 |

加载配置后，先在运行日志中核对探针能力和规则生效范围。

* 在 `AgentSight symbols loaded` 中检查 `procfs_root_api` 和 `raw_https_api`。缺少前者时，采集库仍读取自身的 `/proc`，可能无法发现其他 PID 命名空间的进程。缺少后者时，即使开启 `RawHttpsFallback`，原始 HTTPS 回退也不会生效。
* 在 `applied config rules` 中先检查 `cmdline_api`、`https_api` 和 `http_api`。若 `cmdline_api` 为 `false`，命令行允许及排除规则都会被跳过，其他规则仍可能触发采集。`cmdline_allow_rows_applied` 记录准备提交的允许规则数，即使该接口不可用也可能非零。
* 对照配置核对 `user_cmdline_whitelist`、`user_cmdline_blacklist` 和解析告警。检查 `builtin_cmdline_allow_injected`、`builtin_https_allow_injected`，确认是否启用了内置规则。在隔离环境中分别用应当采集和应当排除的合成请求验证结果。
* 出现 `AgentSight http target rejected` 告警时，检查目标格式。确认筛选和排除规则生效后再接入实际流量。

### SLS 日志主题

要为此配置采集的 LLM 日志和原始 HTTP 日志设置同一个 Topic，在与 `inputs` 同级的 `global` 中填写主题名：

```yaml
global:
  TopicType: custom
  TopicFormat: agentsight-prod
```

配置生效后，在目标 Logstore 中查询 `__topic__: "agentsight-prod"` 即可查看新采集的日志。

### 容器元信息标签（自动附加）

容器部署时，在授权环境中将宿主机 `/proc` 只读挂载到采集器的 `/logtail_host/proc`，并确认容器发现能获取目标运行时的元信息。`/logtail_host` 路径存在只表示采集器可以识别容器部署模式。成功关联容器后，插件将下列信息作为组标签附加到事件组。

| Tag 键 | 说明 |
| --- | --- |
| `_container_name_` | 容器名 |
| `_image_name_` | 镜像名 |
| `_container_ip_` | 容器 IP |
| `_pod_name_` | Pod 名（K8s 场景） |
| `_namespace_` | 命名空间（K8s 场景） |
| `_pod_uid_` | Pod UID（K8s 场景） |

容器自定义元信息（如环境配置产生的附加标签）按原键名透传。在 SLS 中这些键呈现为 `__tag__:` 前缀；日志内容里的 `container.id` 字段（见字段表）保持不变。

**自动降级**（事件照常输出，仅缺少容器 Tag）：

- 采集器为宿主机直装等非容器化部署；
- 进程不在容器内（`container.id` 为空）；
- 容器刚退出、已移出容器快照，或事件早于启动后首轮容器快照完成（秒级窗口）；
- `container.id` 非完整 64 位容器 ID 的变体形态。

### `RawHttpsFallback: true` 输出的原始 HTTP 日志

仅在 AgentSight 无法把流量解析成 GenAI 语义时产生，与 `gen_ai.*` 日志**互斥**（一次流量最多产生一种）。

一次完整交换在同一个 `PipelineEventGroup` 内输出**两条**日志，共享同一个 `http.exchange.id` 供下游配对：`event.name=http.request`（请求开始时间戳）与 `http.response`（请求结束时间戳）。两条日志各有**自己的** `event.id`，先后顺序由 `event.sequence`（request=1、response=2）确定 —— 与 `gen_ai.*` 日志的 `event.id` / `gen_ai.step.id` / `gen_ai.event.sequence` 三者职责划分一致。

当响应状态码为 `0` 且响应头和响应体都为空时，只输出请求日志。若能获取响应头或响应体，即使状态码为 `0` 也会输出响应日志。

耗时由两条日志的时间戳之差表示，不单独输出 duration 字段。不受 `EventStreamFormat` 影响。

**公共字段**

| 字段 | 说明 |
| --- | --- |
| `event.name` | `http.request` 或 `http.response`，用于与 `gen_ai.*` 数据流区分 |
| `event.id` | 事件标识。同一次交换中的请求与响应有各自的标识。 |
| `http.exchange.id` | 一次 HTTP 交换的关联标识。按此字段配对请求和响应。 |
| `event.sequence` | 交换内排序：request 为 `1`、response 为 `2`。`duration_ns == 0` 时两条日志时间戳相同，只能靠该字段定序 |
| `pid` / `comm` | 进程 ID 与进程名 |
| `cmdline` | 进程完整命令行（argv 以空格连接，截断到 127 字节）。进程已退出时为空，此时该字段不输出 |
| `agent.type` | 探针提供的应用类型，转为小写。该值为空时不输出此字段。 |
| `container.id` | 从 `/proc/<pid>/cgroup` 解析的容器 ID；非容器进程为空，此时该字段不输出。容器化部署下容器元信息另以组级 Tag 附加，见上文「容器元信息标签（自动附加）」 |
| `url.scheme` | 固定 `https` |
| `time_unix_nano` / `observed_time_unix_nano` | 同 `gen_ai.*` 日志 |

原始 HTTP 事件不含 `gen_ai.*` 字段。跨数据流分析时可将 `agent.type` 和 `gen_ai.agent.type` 映射到同一列。进程标识可以帮助排查问题，但不能可靠地确定一次模型调用所属的会话。

**`http.request` 独有**

| 字段 | 说明 |
| --- | --- |
| `http.request.method` / `url.path` | 请求方法与路径。**无完整 URL** |
| `server.address` / `server.port` | 目标主机与端口，从请求头的 `host`（HTTP/2 为 `:authority`）提取而来 |
| `user_agent.original` | 客户端 UA，从请求头 `user-agent` 提取（OTel Stable 字段名，**不**输出 `http.request.header.user-agent`）|
| `http.request.header.<小写头名>` | 白名单请求头，仅 `content-type`、`content-length`、`traceparent` 三个，见下方说明 |
| `http.request.body.content` / `.size` | 见下方「body 的保真度」 |

**`http.response` 独有**

| 字段 | 说明 |
| --- | --- |
| `http.response.status_code` / `is_sse` | 状态码、是否 SSE |
| `http.response.header.<小写头名>` | **逐头输出**（OTel semconv 模板名），如 `http.response.header.content-type`。头名统一小写。**敏感头、头名不合规的头均不输出，且每条日志上限 64 个**，见下方说明 |
| `http.response.body.content` / `.size` | 见下方「body 的保真度」 |

#### body 的保真度（重要）

`http.request.body.content` 和 `http.response.body.content` 使用文本表示。`.size` 表示输出文本的字节数。若采集库将字节序列转换为 UTF-8 字符串，无法解码的序列会被替换为 `U+FFFD`，转换后的长度可能发生变化。

| 载荷类型 | 如何解读 |
| --- | --- |
| JSON 或纯文本 | 检查字符编码和内容是否完整。只有编码和传输方式都未改变时，长度才适合与 `Content-Length` 比较。 |
| 压缩或分块传输的文本 | 输出取决于协议、传输头和解压结果。解压或去除分块标记后的长度可能与传输长度不同。 |
| 图片、Protobuf 等二进制数据 | 转换可能不可逆，日志也没有独立的失真标志。请勿据此还原原始报文或统计网络字节数。 |

#### 去框与解压：请求侧和响应侧不对称

| 场景 | 处理方式 |
| --- | --- |
| HTTP/1 请求 | 读取请求体字节后转成文本，分块标记或压缩内容可能保留。 |
| HTTP/1 普通响应 | 根据传输头尝试去除分块标记并解压。无法解码或超过解压限制时可能保留原始内容。 |
| HTTP/1 服务端推送事件（SSE） | 解析事件后重组，输出可能与原始字节序列不同。 |
| HTTP/2 请求和响应 | 由 HTTP/2 帧组装消息体，根据内容编码尝试解压。 |

作为 `http.request.header.*` 输出的请求头仅限 `content-type`、`content-length` 和 `traceparent`。主机和用户代理等还可能映射到独立字段。

响应头名称统一转为小写。插件忽略不符合 HTTP 头名称语法的项，并排除 `set-cookie`、`set-cookie2`、`www-authenticate`、`proxy-authenticate`、`authorization`、`proxy-authorization`、`x-api-key`、`api-key`、`x-auth-token` 和 `x-amz-security-token`。每条日志最多输出 64 个响应头。头名称无法解码时，部分字段可能缺失。

**这些过滤规则不能保证脱敏。** 自定义头、命令行、路径和正文仍可能携带个人信息或凭证。请在测试前检查样本内容，限制能读取采集结果的人员，并设置留存期限。

#### 采集范围：`Https` 域名列表**不限制**上报范围

`Https` 用于选择观测进程。进程一旦因命令行或域名规则被选中，开启 `RawHttpsFallback` 后，它访问其他域名产生的非模型流量也可能被上报，例如健康检查和遥测请求。

在共享主机上，其他进程也可能访问同一域名。请优先保持 `RawHttpsFallback: false`，在隔离环境中使用合成请求核对范围。需要排除特定进程时使用 `CmdlineBlacklist`。明文 HTTP 另按 `Http` 的目的地规则筛选。

### `AgentType` 取值命名规范

本插件通过 **cmdline 白名单** 设置的是 **agent 类型**，命中后写入日志的 `gen_ai.agent.type` 字段。

**推荐**（非强制）的 `AgentType` 取值约定：

- 仅使用 **小写字母**、**数字**、**连字符** `-`
- 以字母或数字开头/结尾，**不**以 `-` 开头或结尾
- 多个单词用 **单个** 连字符连接，不用空格、下划线或驼峰

| 推荐 | 不推荐 |
| --- | --- |
| `openclaw` | `OpenClaw`、`open_claw` |
| `claude-code` | `Claude Code`、`claude_code` |
| `hermes` | `Hermes` |
| `cosh` | `Cosh` |
| `codex` | `Codex` |

`AgentType` 必须是非空字符串。采集库在输出前将应用类型转为小写，建议事先统一拼写，便于聚合分析。

### 优先级与默认值

#### 黑白名单判定逻辑

本插件有**两条独立判定链**：

- **HTTPS 加密流量** 走 **进程级判定**：由 `CmdlineBlacklist` / `CmdlineWhitelist` / `Https` 决定哪些进程被纳入采集。
- **HTTP 明文流量** 走 **目的地级判定**：由 `Http` 列表按"目的端口 / 目的 IP / 目的域名"过滤要采集的流量，与进程无关。

两条链相互独立、互不影响；同一名单内的多条规则之间为 **OR**（命中任一条即可）。

##### 1. HTTPS 加密流量采集（进程级）

进程是否纳入采集，按下列**固定顺序**判定（未配置项见下文「默认值」）：

1. 命中 `CmdlineBlacklist` → **不采集**（cmdline 黑名单优先）
2. 未命中黑名单，且命中 `CmdlineWhitelist` → **纳入采集**
3. 仍未纳入，且进程访问域名命中 `Https` → **纳入采集**
4. 以上均未命中 → **不采集**

```mermaid
graph TD
    A["进程是否纳入 HTTPS 采集?"] --> B{"命中 CmdlineBlacklist?"}
    B -->|是| N["不采集"]
    B -->|否| C{"命中 CmdlineWhitelist?"}
    C -->|是| Y["纳入采集"]
    C -->|否| D{"访问域名命中 Https?"}
    D -->|是| Y
    D -->|否| N
```

例如：只配置了 cmdline 黑名单、未配 `Https` 时，仍会注入默认 `Https` 列表；只配 `Https`、未配 cmdline 黑白名单时，仍会注入下文的默认 cmdline 白名单。

##### 2. HTTP 明文流量采集（目的地级）

`Http` 是**纯流量白名单**，不区分进程，按目的地 `:端口` / `IP` / `IP:端口` / `域名` 命中即采集：

```mermaid
graph TD
    A["HTTP 明文流量是否采集?"] --> B{"目的地命中 Http?"}
    B -->|是| Y["采集该流量"]
    B -->|否| N["不采集"]
```

`Http` 列表 **为空时不采集任何明文 HTTP 流量**（默认关闭）；非空时仅采集命中目的地的流量。

#### Cmdline 规则优先级和默认注入值

1. **黑名单优先于白名单**：同一进程同时命中黑/白名单时，**黑名单生效**。
2. **多条白名单之间**：**OR**，命中任一条即可。
3. `CmdlineWhitelist` 和 `CmdlineBlacklist` 解析后均为空时，使用下方的内置允许规则。任一列表有有效规则时，使用自定义配置。
4. 显式指定 `CmdlineWhitelist: []` 会导致配置校验失败。要使用内置允许规则，请省略命令行允许和排除列表。
5. `CmdlineBlacklist` 类型错误或某一行无效时，采集器会发出告警并跳过错误项。例如，`[["private*"]]` 是一条排除规则，误写成 `["private*"]` 会使该排除规则失效。如果两个列表解析后都为空，还会启用内置允许规则。

**默认 `CmdlineWhitelist`（9 条）**

| AgentType | Args（cmdline 各段 glob） |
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

表中的 `copliot` 保留了[内置规则](https://github.com/alibaba/loongcollector/blob/main/core/ebpf/plugin/agentsight/AgentsightManager.cpp)的实际拼写。自定义规则时请按进程的真实参数填写。

#### 自定义命令行规则示例

本例只替换内置的命令行规则。由于未设置 `Https`，七条内置域名规则仍会生效。即使进程的命令行不匹配以下规则，它也可能因访问这些域名而被选中。

```yaml
ProbeConfig:
  CmdlineWhitelist:
    - AgentType: openclaw
      Args: ["node*", "*openclaw*"]
    - AgentType: claude-code
      Args: ["node*", "*claude*"]
```

#### Https 规则优先级和默认注入值

1. **多条 Https 规则之间**：**OR**，命中任一条即可。
2. 未设置 `Https`、设置为空数组、参数类型不正确或没有有效条目时，都可能使用内置的七条规则。请勿用空数组关闭 HTTPS 采集。只要存在有效的自定义规则，就不再追加内置规则。

**默认 `Https`（7 条）**

| 域名 | 说明 |
| --- | --- |
| `api.openai.com` | OpenAI |
| `api.anthropic.com` | Anthropic |
| `dashscope.aliyuncs.com` | 百炼 DashScope 兼容域名，华北 2（北京） |
| `dashscope-intl.aliyuncs.com` | 百炼 DashScope 兼容域名，新加坡 |
| `dashscope-us.aliyuncs.com` | 百炼 DashScope 兼容域名，美国（弗吉尼亚） |
| `coding.dashscope.aliyuncs.com` | 百炼 Coding Plan |
| `*.maas.aliyuncs.com` | 百炼业务空间专属、试用及 Token Plan 等域名 |

> 内置列表反映探针的匹配规则。应用连接百炼时，请按[当前服务端点说明](https://help.aliyun.com/zh/model-studio/base-url)选择适合地域和计费方案的地址。例如，`{WorkspaceId}.{region}.maas.aliyuncs.com`、`trial.cn-beijing.maas.aliyuncs.com` 和 `token-plan.cn-beijing.maas.aliyuncs.com` 都能被 `*.maas.aliyuncs.com` 匹配，此处的 `*` 可以跨越 `.`。
>
> 对于 HTTPS 流量，通配域名用于 TLS 服务器名称指示（SNI）匹配。按 TCP 目的 IP 发现进程时会跳过无法直接解析的通配域名。请在目标环境用合成请求核对匹配结果。

#### Http 规则优先级和默认注入值

1. **多条 Http 条目之间**：**OR**，命中任一条即可，顺序无关。
2. **每一项**可写以下四种形态之一：
   - `:端口`（如 `:8080`）：匹配任意目的 IP + 指定端口。
   - `IP`（如 `10.0.0.1`）：匹配指定目的 IPv4 + 任意端口。
   - `IP:端口`（如 `10.0.0.1:9090`）：精确匹配目的 IPv4 + 端口。
   - `域名`（如 `model-svc.default.svc`、`*.internal.svc`）：在**运行时**根据域名解析结果动态生效。
3. **默认注入条件**：`Http` 列表 **为空** 时不注入任何默认值，明文 HTTP 流量采集**默认关闭**。

#### `gen_ai.agent.type` 的取值规则

探针根据命令行匹配结果提供应用类型。采集器仅在类型非空时写入 `gen_ai.agent.type`。`Https` 和 `Http` 中的域名、IP 或端口不会直接成为应用类型。只配置 `Https` 时，命令行的内置规则仍然有效。

### Cmdline 规则自定义写法

配置里**每一项**是一条白名单规则对象，包含两个字段：

| 字段 | 说明 |
| --- | --- |
| `AgentType` | 命中该规则后，写入日志 `gen_ai.agent.type` 的类型标识（如 `openclaw`）。多条规则可使用相同 `AgentType`。取值规范见上文。 |
| `Args` | 与进程 cmdline 各参数（即 `argv`，与 `/proc/<PID>/cmdline` 一致）按位置做 glob 匹配的字符串数组。 |

先在当前终端将 `PID` 设为已获授权的测试进程编号，再逐项核对参数并编写 glob。命令行可能包含凭证，请勿分享原始输出。

```bash
tr '\0' '\n' < "/proc/${PID:?Set PID first}/cmdline"
```

每一段用 **glob** 匹配，不关心的位置写 `"*"`。

**前缀匹配**：当 `Args` 的段数**少于** cmdline 实际参数数时，只对前 N 段按位置做 glob 匹配，**后面多出来的参数不参与匹配**。例如 `Args: ["node*", "*openclaw*"]` 可命中 `node openclaw.js gateway`（第三段 `gateway` 被忽略）。若需约束后续参数，须在 `Args` 中继续写出对应段。反之，`Args` 段数**多于** cmdline 实际参数数时则不命中。

**示例**（须写在 `ProbeConfig` 下）：

```yaml
ProbeConfig:
  CmdlineWhitelist:
    - AgentType: openclaw
      Args: ["node*", "*openclaw*"]
    - AgentType: hermes
      Args: ["*python*", "*hermes*"]
```

同一进程命中多条规则时，**采集仍生效**；`gen_ai.agent.type` 取**列表中第一条**命中规则的 `AgentType`。若需固定类型，把更具体的规则排在前面，或避免 glob 重叠。

### Https 规则自定义写法

`Https` 根据进程访问的主机名进行匹配，忽略大小写。默认规则中有六个精确主机名和一个通配模式 `*.maas.aliyuncs.com`。自定义列表也可以使用 `*`。将以下片段放在 `input_agentsight` 的 `ProbeConfig` 下。

```yaml
Https:
  - "api.openai.com"
  - "dashscope.aliyuncs.com"
  - "*.anthropic.com"
```

### Http 规则自定义写法

`Http` 里每一项可以是 `:端口`、`IP`、`IP:端口` 或域名（含 glob），四种形态可混合书写。命中其中之一即采集相应的明文 HTTP 流量。请按授权范围选择目标，将以下片段放在 `input_agentsight` 的 `ProbeConfig` 下。

```yaml
Http:
  - ":8080"
  - "10.0.0.1:9090"
  - "model-svc.default.svc"
  - "*.internal.svc"
```

### Codex 采集支持说明

HTTPS 采集取决于目标程序使用的 TLS 实现、构建方式以及探针能否定位相应函数。部分裁剪过符号的 Codex CLI 构建无法被识别。请在获准的测试环境中使用合成输入检查探针运行日志，不能仅凭进程命中规则就判定采集成功。

### `EventStreamFormat: false`（合并日志）

一次 LLM 调用输出 **一条** 日志，同时包含请求与响应字段（见下表）。

- **无** `event.name`、**无** `event.id`
- 时间戳为**请求开始**时刻
- 同条内可有 `gen_ai.request.model`、`gen_ai.response.id`、`status_code`、`gen_ai.response.duration`、`gen_ai.response.finish_reasons`（JSON 数组）等

`Http` / `Https` 只影响**是否采集**对应流量，不改变上述合并/拆分形态。

### `EventStreamFormat: true`（默认，流式拆分）

一次模型调用在同一日志组内生成请求和响应两条日志。一个轮次可能包含多次调用。字段齐全时，使用 `gen_ai.session.id`、`gen_ai.turn.id` 和 `gen_ai.step.id` 的组合配对。

| `event.name` | 时间戳 | 主要字段 |
| :--- | :--- | :--- |
| `gen_ai.model.request` | 请求开始时刻 | `gen_ai.input.messages`（`MessageDeltaOnly: false` 且非空时**每次**）、`gen_ai.input.messages_delta`、`gen_ai.system_instructions_hash` / `gen_ai.tool.definitions_hash`（非空时）、`gen_ai.system_instructions` / `gen_ai.tool.definitions`（hash 相对 session 上一轮变化时）、`gen_ai.request.model`、`server.*`、`time_unix_nano`、`observed_time_unix_nano` |
| `gen_ai.model.response` | 请求结束时刻（开始 + 耗时） | `gen_ai.output.messages`（非空时）、`gen_ai.response.id`、`gen_ai.response.model`（非空时）、`gen_ai.response.finish_reasons`、`gen_ai.usage.*`（token，无 cost）、`status_code`、`is_sse`、`gen_ai.response.duration`、`gen_ai.provider.name` |

两条日志均可能包含：`event.id`（仅流式拆分）、`gen_ai.session.id`、`gen_ai.turn.id`、`pid`、`comm`、`cmdline`、`container.id`、`gen_ai.agent.type`、`gen_ai.provider.name`。

### 字段表（合并模式 / 拆分模式中的并集）

| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `event.id` | string | 仅在 `EventStreamFormat: true` 时输出，请求与响应各有自己的标识。 |
| `event.name` | string | **`gen_ai.model.request`** 或 **`gen_ai.model.response`**；**仅** `EventStreamFormat: true` 时输出 |
| `gen_ai.session.id` | string | 用户会话 ID。 |
| `gen_ai.turn.id` | string | 会话中的轮次 ID。 |
| `gen_ai.response.id` | string | 一次模型调用的响应 ID。 |
| `pid` | string | 进程号（十进制字符串） |
| `comm` | string | 进程名称 |
| `cmdline` | string | 进程命令行。从 `/proc/<PID>/cmdline` 读取 `argv`，以空格拼接，最多保留 127 字节。进程退出等导致无法取得内容时省略。 |
| `container.id` | string | AgentSight 按 PID 解析的容器 ID，非容器进程或解析失败时省略。容器化部署还会按上文说明添加组标签。 |
| `gen_ai.agent.type` | string | Agent **类型**（如 `openclaw`、`claude-code`），来自 cmdline 白名单 |
| `time_unix_nano` | string | 本条日志事件时刻，Unix 纪元纳秒（十进制字符串）；与 `SetLogTimestampFromNs` 所用时间戳一致 |
| `observed_time_unix_nano` | string | 观测时刻，与 `time_unix_nano` **相同**（十进制字符串） |
| `gen_ai.response.duration` | string | 模型调用耗时，输出整数毫秒的十进制字符串。小于 1 毫秒的部分截去。 |
| `server.address` | string | 从请求 URL 解析出的服务端主机名（有请求 URL 时输出） |
| `server.port` | string | 从请求 URL 解析出的端口（URL 中含显式端口时输出） |
| `gen_ai.provider.name` | string | 大模型厂商名称 |
| `gen_ai.request.model` | string | 模型名称，写入合并日志或拆分模式的请求日志。 |
| `gen_ai.step.id` | string | 拆分模式下，轮次标识非空时生成 `{turn.id}:s1`、`{turn.id}:s2` 等调用标识。同一次调用的请求和响应使用同一个值。 |
| `gen_ai.event.sequence` | string | 拆分模式下，按请求、响应顺序分配的逻辑序号。会话和轮次标识均为空时省略。 |
| `gen_ai.response.model` | string | 仅在 `EventStreamFormat: true` 且模型名非空时写入响应日志。[当前实现](https://github.com/alibaba/loongcollector/blob/main/core/ebpf/plugin/agentsight/AgentsightManager.cpp)与 `gen_ai.request.model` 使用同一来源，不能据此判断服务端是否切换了模型。 |
| `status_code` | string | 一次请求的状态码，同 HTTP 状态码（十进制字符串，如 `200`）；合并条或 response 条 |
| `is_sse` | string | 是否为 SSE（Server-Sent Events）连接；日志中取值为 `1`（是）或 `0`（否） |
| `gen_ai.response.finish_reasons` | string | 停止原因 **JSON 数组字符串**（如 `["stop"]`、`["tool_calls","stop"]`）；从 `output.messages`（含 `parts` 内）收集；仅有一个停止原因时也输出单元素数组 |
| `is_usage_from_api` | string | 用量来源。`true` 表示 API 响应提供用量，`false` 表示本地估算。 |
| `gen_ai.usage.input_tokens` | string | 发送给模型的 token 数量（十进制字符串） |
| `gen_ai.usage.output_tokens` | string | 模型输出的 token 数量（十进制字符串） |
| `gen_ai.usage.total_tokens` | string | 一次请求消耗的 Token 总量（十进制字符串） |
| `gen_ai.usage.cache_creation.input_tokens` | string | 本次请求中，被系统新写入缓存的那部分输入 Token 数量（十进制字符串） |
| `gen_ai.usage.cache_read.input_tokens` | string | 本次请求中，直接从已有缓存中命中并读取的输入 Token 数量（十进制字符串） |
| `gen_ai.input.messages` | string | 当次 LLM 请求的完整 messages JSON 数组（**仅** `MessageDeltaOnly: false`，非空则**每次**输出） |
| `gen_ai.input.messages_delta` | string | 当次请求 input 相对同 session 上一轮的增量片段（JSON 数组字符串）；**不含** `role=system` 消息；非空时输出 |
| `gen_ai.system_instructions_hash` | string | 从 request messages 提取的 system 消息 JSON 数组的 SHA-256 摘要（十六进制；非空时输出；用于漂移检测） |
| `gen_ai.system_instructions` | string | 系统指令（system 角色）消息 JSON 数组字符串；**仅当** `gen_ai.system_instructions_hash` 相对同 session 上一轮变化时输出 |
| `gen_ai.tool.definitions_hash` | string | 请求 tools 定义 JSON 的 SHA-256 摘要（十六进制；非空时输出；用于漂移检测） |
| `gen_ai.tool.definitions` | string | 请求 tools 定义 JSON 数组；**仅当** `gen_ai.tool.definitions_hash` 相对同 session 上一轮变化时输出 |
| `gen_ai.output.messages` | string | 大模型回复 message 的序列化 json（**不受** `MessageDeltaOnly` 控制，非空时输出） |

本表字段在日志内容中**键值类型均为字符串**。其中带数值语义的字段以十进制文本（或 `is_sse` 的 `1`/`0`）输出。

### `MessageDeltaOnly` 与 input 字段

- `MessageDeltaOnly: true`（默认）：不输出全量 `gen_ai.input.messages`；按内容输出 `gen_ai.input.messages_delta`（非空时）、`gen_ai.system_instructions_hash` / `gen_ai.tool.definitions_hash`（非空时），以及 hash 变化时的 system/tools 全文；`gen_ai.output.messages`（若有）**不受**本开关影响。
- `MessageDeltaOnly: false`：全量 `gen_ai.input.messages` 非空时**每次**输出；system/tools 仍按 hash 变化决定是否输出全文；**不因 turn 切换而重置** session 状态（同 session 内 input 通常连续累积）。

#### 会话、`gen_ai.step.id` 与 `gen_ai.event.sequence`

- 会话级 input 关联按 **`gen_ai.session.id`** 索引（无 session 时用 `gen_ai.turn.id`）；同一会话内 **不因 turn 切换而清空**。最多保留 **4096** 个 session，超出时淘汰最久未使用的条目。
- **`gen_ai.turn.id`**：独立字段，来自 lib conversation id。
- 拆分模式下，同一轮次中的调用依次分配 `gen_ai.step.id`，从 `{turn.id}:s1` 开始。没有轮次标识时省略该字段。
- 拆分模式下，请求与响应按顺序分配 `gen_ai.event.sequence`，例如第一组为 1、2，下一组为 3、4。切换轮次或缓存状态重建时序号重新从 1 开始。会话和轮次标识都为空时不会分配序号。合并模式下两种标识都不输出。

序号只表示生成顺序。采集器在入队前更新序号和消息增量状态。入队失败时，下游可能看到跳号，也可能无法用后续增量恢复缺失的消息。排查时请检查 `Agentsight push queue failed` 日志。若需要每次调用的完整输入，在授权范围内评估使用 `MessageDeltaOnly: false`，同时注意敏感数据和日志体积。

#### 全量 `gen_ai.input.messages`

- `MessageDeltaOnly: false`：每次 LLM 调用在 request 侧日志中输出当次完整 input 数组（非空时）。
- `MessageDeltaOnly: true`：**不**输出全量 input；仍输出 `gen_ai.input.messages_delta`（非空时）。插件内部按 session 维护上一轮条数与 H_in（role+parts 归一化）以计算 delta；H_out 仅保留 **role**（便于 response 与下一轮 replay 在 `parts`/tool_call id 等字段不一致时仍能匹配）。

#### system / tools 与 hash 去重

- `gen_ai.system_instructions_hash`：对 `ExtractSystemInstructionsJson` 提取结果的 SHA-256；**每轮**非空时输出。
- `gen_ai.tool.definitions_hash`：对 tools JSON 原文的 SHA-256；**每轮**非空时输出。
- 全文 `gen_ai.system_instructions` / `gen_ai.tool.definitions`：**仅当**对应 hash 相对同 session 上一轮变化时输出（首轮视为变化）。

字段含义见上文字段表中的 `gen_ai.input.messages`、`gen_ai.input.messages_delta`。

### `EventStreamFormat: false` 且 `MessageDeltaOnly: true`（精简合并日志）

- 每次 LLM 调用 **一条** 日志，**无** `event.name`、**无** `event.id`；时间戳为请求开始时刻。
- **有**：关联字段、HTTP/`usage` 元数据、`gen_ai.input.messages_delta`（非空时）、system/tools hash（非空时）、摘要变化时的系统指令和工具定义全文，以及非空的 `gen_ai.output.messages`。
- **无**：全量 `gen_ai.input.messages`、拆分后的 `gen_ai.model.request` / `gen_ai.model.response`。

## 样例

### 采集 agent 与 llm 交互数据

在隔离的 Linux 测试机上，使用授权的测试应用和兼容的模型接口。将下例中的 `llm.example.test` 替换为测试服务的主机名，按实际进程调整 `Args`。先检查进程匹配范围，再加载配置。示例为展示完整输入设置了 `MessageDeltaOnly: false`，请只发送合成内容。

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

发起一次测试调用，在标准输出中检查应用类型和模型字段。以下为合成的事件内容节选，省略组标签和部分元数据。消息数组保存在字符串字段中，读取时需再解析一次 JSON。

- 合并模式下，一次调用输出一条日志。响应耗时单位为毫秒。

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

- 单独测试拆分模式时，将同一份配置中 `ProbeConfig` 下的两个选项改为以下值，重新加载后再发起调用。

```yaml
EventStreamFormat: true
MessageDeltaOnly: false
```

请求和响应各有自己的 `event.id`。在本例中按 `gen_ai.step.id` 配对，再按 `gen_ai.event.sequence` 的数值排序。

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
