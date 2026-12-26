# Syslog 数据

## 简介

`service_syslog` 在指定地址监听，接收 rsyslog、Nginx 或 Syslog 客户端转发的日志。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/input/syslog/syslog.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.31 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，无默认值（必填） | 插件类型，固定为 `service_syslog`。 |
| Address | string，`tcp://127.0.0.1:0` | 监听地址。默认端口 0 表示动态分配，请为固定的转发目标显式配置端口。支持 TCP、UDP（包括 `tcp4`、`tcp6`、`udp4`、`udp6`）及 `unixgram:///绝对路径`。TCP 或 UDP 只填写主机时使用 6514 端口，不会自动启用 TLS。 |
| MaxConnections | int，100 | 最大并发连接数，仅适用于 TCP。非正数不限制并发连接数。 |
| TimeoutSeconds | int，0 | 读取超时时间，单位为秒。`0` 表示不设置读取截止时间。TCP 超时关闭连接，UDP 和 `unixgram` 超时告警后重试。 |
| MaxMessageSize | int，65536 | 接收缓冲区的字节数上限。请设为正数，超过 524288（512 KiB）时按上限处理。TCP 按换行符分帧，请为行尾留出空间。行过长会停止扫描并关闭连接。UDP 和 `unixgram` 的超长报文可能被截断。 |
| KeepAliveSeconds | int，300 | TCP 保活周期，单位为秒。`0` 关闭保活，负数不修改原设置。 |
| ParseProtocol | string，空 | 留空时保留原文。可指定 `rfc3164`、`rfc5424` 或自动识别格式的 `auto`。 |
| IgnoreParseFailure | bool，`true` | 解析失败时是否保留原文。设为 `false` 时丢弃解析失败的消息，并且必须指定 `ParseProtocol`。 |
| AddHostname | bool，`false` | 解析缺少主机名的 RFC 3164 消息时，可用本机名补齐。 |
| AutoConfigRsyslog | bool，`false` | 自动管理 rsyslog 转发规则，仅支持 TCP 和 UDP，需要 root 权限。请先了解下文所列的重启影响。 |
| RsyslogFilters | string 数组，`["*.*"]` | 自动转发时使用的 rsyslog 选择器，默认转发所有日志。每个元素必须写在一行内。 |

使用 `unixgram` 时，请在实例独占的私有目录中选用未占用的新路径。即使绑定失败，插件停止时也可能删除该路径。不要使用 `/dev/log`、其他服务的套接字路径或已有的普通文件路径。

## 样例

在本机 UDP 端口 9009 接收 Syslog 消息。示例保留原始消息，无需修改系统的 rsyslog 配置。

* 采集配置

```yaml
enable: true
inputs:
  - Type: service_syslog
    Address: udp://127.0.0.1:9009
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

加载后，在 Bash 中发送测试消息。

```bash
printf '%s' '<78>Dec 23 15:35:01 demo CRON[3364]: job finished' > /dev/udp/127.0.0.1/9009
```

* 输出中的主要字段

```json
{
  "_content_": "<78>Dec 23 15:35:01 demo CRON[3364]: job finished",
  "_client_ip_": "127.0.0.1"
}
```

* 采集字段含义

| 字段 | 说明 |
| --- | --- |
| `_hostname_` | 消息中的主机名，缺失时取采集器所在主机名。 |
| `_program_` | 发送消息的程序名。 |
| `_priority_` | 消息的优先级编码。 |
| `_facility_` | 产生日志的设施代码。 |
| `_severity_` | 严重程度编码。 |
| `_unixtimestamp_` | 事件的 Unix 时间戳，单位为纳秒。 |
| `_content_` | 消息正文。未启用解析或保留解析失败的消息时为原文。 |
| `_ip_` | 采集器所在主机的 IP 地址。 |
| `_client_ip_` | 发送端 IP 地址。 |
| `_structured_data_` | 报文包含结构化数据时输出的 JSON 字符串。 |
| `_message_id_` | 报文中存在的消息标识。 |
| `_process_id_` | 报文中存在的进程标识。 |

## 自动配置 rsyslog 转发

开启 `AutoConfigRsyslog` 后，LoongCollector 会在 `/etc/rsyslog.d/` 目录下自动生成 rsyslog v8+ 转发配置文件（文件名格式为 `10-loongcollector-{configName}.conf`），并在生成的转发配置内容发生变化时自动重启 rsyslogd 使其生效。

> **注意**：文件名中的 `{configName}` 会经过清洗——所有非 `[a-zA-Z0-9_-]` 的字符（如空格、`/`、`.`、`:`、中文等）都会被替换为 `_`。例如采集配置名为 `my config.a` 时，实际生成的文件为 `10-loongcollector-my_config_a.conf`。请按清洗后的名称查找文件；此外，若两个配置名清洗后相同，会指向同一个文件，需注意避免相互覆盖。

> **副作用与清理**：插件通过 **重启 rsyslogd**（`systemctl restart rsyslog` 或 `service rsyslog restart`）应用或撤销转发规则。这是 **宿主机全局操作**，会短暂影响该主机上所有基于 rsyslog 的日志链路，因此仅在确有必要时触发。当开启自动配置的采集配置被**永久删除**时，LoongCollector 会尝试删除对应的转发配置文件并在成功删除后重启 rsyslogd，以避免残留的转发规则持续向已停止的端口投递并堆积磁盘队列。
>
> **重启判定原则**：生成的转发配置内容仅由 `Address` 解析出的 **目标地址 / 端口 / 网络协议（tcp、udp）** 以及 **`RsyslogFilters`** 决定。仅在生成的内容与磁盘上的文件不一致且校验通过后才尝试重启 rsyslogd；接收端参数（如 `MaxConnections`、`TimeoutSeconds`、`KeepAliveSeconds`、`ParseProtocol` 等）与转发规则无关，改动它们不会触发重启。判定通过“重写前先与磁盘上现有文件逐字节比对”实现，因此纯重载（reload）本身不会重启。
>
> **校验与停用**。写入变化后，插件会先执行 `rsyslogd -N1` 校验配置。校验失败时会尝试回滚并跳过重启。仅将 `AutoConfigRsyslog` 从 `true` 改为 `false` 的热更新不会触发永久删除回调，原转发文件可能仍在生效。停用自动转发时，请在开关仍开启时永久删除该采集配置，确认对应规则已移除、服务正常后再加载关闭此开关的新配置。若校验、回滚或重启失败，请先检查告警和磁盘上的实际配置。
>
> **各场景重启行为**（假设权限、校验和服务管理正常）
>
> | 场景 | 是否影响转发配置 | rsyslogd 重启次数 | 说明 |
> |------|:---:|:---:|------|
> | 采集配置未开启 `AutoConfigRsyslog`（默认） | — | 0 | 不生成任何转发配置，不介入 rsyslog |
> | 首次开启 `AutoConfigRsyslog`（新建配置，或将开关由 false 改为 true） | 是（首次建立） | 1 | 转发配置文件此前不存在，写入并重启 |
> | 修改 `MaxConnections` / `TimeoutSeconds` / `KeepAliveSeconds` 等接收端参数 | 否 | 0 | 转发配置内容不变，重载时按内容比对跳过重启（日志：`rsyslog config unchanged (no restart needed)`） |
> | 修改 `ParseProtocol`（如 rfc3164 → rfc5424） | 否 | 0 | 报文解析协议仅作用于接收端，不写入转发配置 |
> | 修改监听 **端口**（如 9001 → 9002） | 是 | 1 | omfwd 的 `Port` 变化，重写并重启 |
> | 修改 **网络协议**（`Address` scheme，如 tcp → udp） | 是 | 1 | omfwd 的 `Protocol` 变化，重写并重启（注意与 `ParseProtocol` 区分） |
> | 修改目标 **地址 / 主机** 或 `RsyslogFilters` | 是 | 1 | omfwd 的 `target` / 过滤选择器变化，重写并重启 |
> | **永久删除** 采集配置 | 是（移除） | 1 | 删除对应转发配置文件并重启，避免残留转发规则持续向已停端口投递、堆积磁盘队列 |
> | LoongCollector 进程退出 / 升级重启 | — | 0 | 保留转发配置，TCP 转发可使用有限容量的队列缓冲。UDP 缺少送达确认，停机期间可能丢失数据 |
>
> 每次真正的重启在日志中都表现为一对配对记录，便于核对重启次数：
>
> ```text
> [configureRsyslogIfNeeded] rsyslog config updated, restarting rsyslogd:configName ...
> [restartRsyslog] rsyslog restarted successfully:via systemctl
> ```
>
> 删除配置触发的重启则为：
>
> ```text
> [cleanupRsyslogConfig] rsyslog config removed on stop, restarting rsyslogd:configName ...
> [restartRsyslog] rsyslog restarted successfully:via systemctl
> ```

**前提条件**：
- 需要 root 权限运行 LoongCollector
- 仅支持 TCP 和 UDP。请显式设置固定的非零端口。转发规则按 `Address` 中的端口生成，若使用 `:0`，规则中的端口仍为 0，无法转发到实际监听端口。
- 目标机器需安装 rsyslogd v8 及以上版本

* 采集配置

```yaml
enable: true
inputs:
  - Type: service_syslog
    Address: tcp://127.0.0.1:9000
    AutoConfigRsyslog: true
    RsyslogFilters:
      - "auth.warning"
      - "kern.err"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

按照 [rsyslog 选择器语义](https://docs.rsyslog.com/doc/configuration/filters.html)，`auth.warning` 匹配 `auth` 中 warning 及更严重的消息，`kern.err` 匹配 `kern` 中 err 及更严重的消息。省略 `RsyslogFilters` 时默认转发所有日志（`*.*`）。配置生效后，请核对生成的文件和服务状态。
