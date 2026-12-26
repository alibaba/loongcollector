# SLS

## 简介

`flusher_sls` 将事件发送到阿里云日志服务（SLS）。使用前先准备同一地域的 Project 和目标存储，在[实例配置](../../../configuration/system-config.md)中设置 `default_access_key_id` 和 `default_access_key`，保存后重启进程。使用仅具有目标资源写入权限的凭证，启动日志可能包含实例配置中的凭证值。请限制配置目录和日志目录的访问权限，分享诊断信息前先脱敏。不要把凭证写入采集配置或提交到代码仓库。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| Type | string | 是 | 无 | 固定为 `flusher_sls`。 |
| Project | string | 是 | 无 | 已创建的 Project 名称。 |
| Logstore | string | 条件必填 | 无 | 当 `TelemetryType` 为 `logs`、`metrics` 或 `metrics_multivalue` 时，填写对应的 Logstore 或 Metricstore 名称。 |
| Region | string | 否 | 进程默认地域 | 建议显式填写 Project 所在地域，例如 `cn-hangzhou`。 |
| Endpoint | string | 是 | 无 | [SLS 接入点](https://help.aliyun.com/zh/sls/developer-reference/api-sls-2020-12-30-endpoint)的域名，不含协议、Project 前缀、端口或路径。 |
| TelemetryType | string | 否 | `logs` | 日志用 `logs`，指标按目标存储选择 `metrics` 或 `metrics_multivalue`。`metrics_host`、`arms_agentinfo`、`arms_metrics` 和 `arms_traces` 用于对应的专用上报通道。 |
| Workspace | string | 否 | 空 | 使用 APM 或 ARMS 专用通道时按接入要求填写工作空间。 |
| ShardHashKeys | []string | 否 | 空 | 用于计算分片哈希的事件组标签名列表。仅适用于未启用 Exactly Once 的 `logs` 通道，普通日志正文字段不能直接用作组标签。 |
| Batch | object | 否 | 见下文 | 批量发送阈值。 |
| Batch.MinSizeBytes | uint | 否 | 524288 | 触发批处理的累计数据大小，单位为字节。 |
| Batch.MinCnt | uint | 否 | 4000 | 触发批处理的事件数。 |
| Batch.TimeoutSecs | uint | 否 | 3 | 批处理超时，单位为秒。 |
| CompressType | string | 否 | `lz4` | 使用 `lz4` 或 `zstd`。在 v3.4.4 Linux ARM64 上，设置为 `none` 可能导致进程异常退出。 |
| MaxSendRate | uint | 否 | 0 | 单个发送队列每秒允许发送的最大字节数。0 表示不额外限制该队列，仍受进程级限速和服务端配额约束。 |
| ExtraHeaders | map[string]string | 否 | 空 | 附加 HTTP 请求头。避免覆盖认证和协议相关字段。 |
| Match | object | 否 | 无 | 在全原生流程中按事件类型或组标签选择要发送的数据，详见[路由](router.md)。 |

批次达到大小、数量或超时条件之一即可触发发送。排队、限速和失败重试会增加端到端延迟。

## 路由与安全性

开源版通过 HTTPS 的 443 端口访问 `<Project>.<Endpoint>`。请确认采集环境能解析并访问该域名，同地域内网和公网应分别选用对应的接入点。`data_server_port` 不改变此插件的发送协议。

分流时建议为每个原生输出设置 `Match`。若要混用，请将所有带条件的输出放在无条件输出之前，避免错投或重复投递。检查条件是否重叠，并按[路由示例](router.md#样例)验证每个目标。

## 样例

将示例中的 Project、Logstore、地域和接入点替换为自己的测试资源。加载配置后，向测试文件追加一行日志。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-sls.log
flushers:
  - Type: flusher_sls
    Region: cn-hangzhou
    Endpoint: cn-hangzhou.log.aliyuncs.com
    Project: demo-project
    Logstore: demo-logstore
    TelemetryType: logs
    CompressType: lz4
    Batch:
      MinSizeBytes: 524288
      MinCnt: 4000
      TimeoutSecs: 3
```

```bash
printf '%s\n' 'loongcollector-sls-demo' >> /tmp/loongcollector-sls.log
```

等待一个批处理周期后，在目标 Logstore 中查看最近写入的数据，检查 `content` 字段是否包含 `loongcollector-sls-demo`。如果没有收到日志，请先检查本地 `log/loongcollector.LOG` 中的配置、网络和鉴权错误。
