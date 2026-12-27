# SLS

## Overview

`flusher_sls` sends events to Alibaba Cloud Simple Log Service (SLS). Prepare a project and destination store in the same region. Set `default_access_key_id` and `default_access_key` in the [instance configuration](../../../configuration/system-config.md), save it and restart the process. Use credentials with write access only to the target resources. Startup logs may include credential values from the instance configuration. Restrict access to configuration and log directories and redact diagnostics before sharing them. Keep credentials out of collection configurations and source control.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| Type | string | Yes | None | Set to `flusher_sls`. |
| Project | string | Yes | None | Name of an existing project. |
| Logstore | string | Conditional | None | For `TelemetryType` values of `logs`, `metrics` or `metrics_multivalue`, specify the corresponding Logstore or Metricstore name. |
| Region | string | No | Process default region | Specify the project's region explicitly, for example `cn-hangzhou`. |
| Endpoint | string | Yes | None | Domain name of the [SLS endpoint](https://help.aliyun.com/zh/sls/developer-reference/api-sls-2020-12-30-endpoint). Omit the scheme, project prefix, port and path. |
| TelemetryType | string | No | `logs` | Use `logs` for logs and `metrics` or `metrics_multivalue` for metrics according to the destination store. The `metrics_host`, `arms_agentinfo`, `arms_metrics` and `arms_traces` values select dedicated reporting channels. |
| Workspace | string | No | Empty | Workspace required by the specific APM or ARMS reporting channel. |
| ShardHashKeys | []string | No | Empty | Event group tag names used to calculate the shard hash. Supported only on the `logs` channel with exactly-once delivery disabled. Log body fields cannot be used directly as group tags. |
| Batch | object | No | See below | Batch delivery thresholds. |
| Batch.MinSizeBytes | uint | No | 524288 | Total size in bytes that triggers batch delivery. |
| Batch.MinCnt | uint | No | 4000 | Number of events that triggers batch delivery. |
| Batch.TimeoutSecs | uint | No | 3 | Batch timeout in seconds. |
| CompressType | string | No | `lz4` | Use `lz4` or `zstd`. On Linux ARM64 with v3.4.4, `none` may cause the process to exit unexpectedly. |
| MaxSendRate | uint | No | 0 | Maximum bytes per second for one delivery queue. With 0, the queue has no additional limit. Process-wide rate limits and service quotas still apply. |
| ExtraHeaders | map[string]string | No | Empty | Additional HTTP request headers. Avoid overriding authentication and protocol headers. |
| Match | object | No | None | Select events by type or group tag in an all-native pipeline. See [Routing](router.md). |

A batch is ready to send when it reaches the size, event count or timeout threshold. Queuing, rate limiting and retries can increase end-to-end latency.

## Routing and security

The open source release connects to `<Project>.<Endpoint>` over HTTPS on port 443. Verify DNS resolution and connectivity from the collector. Choose the endpoint for the appropriate region and network, private or public. `data_server_port` does not change this plugin's transport protocol.

For routing, set `Match` on each native flusher. When combining conditional and unconditional outputs, list every conditional output first to avoid misrouting or duplicate delivery. Check for overlapping conditions and verify each destination using the [routing example](router.md#examples).

## Examples

Replace the project, Logstore, region and endpoint in the example with your own test resources. Load the configuration, then append a line to the test file.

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

Wait one batch interval, then check recent records in the target Logstore. Look for `loongcollector-sls-demo` in the `content` field. If no logs arrive, check the local `log/loongcollector.LOG` for configuration, network and authentication errors.
