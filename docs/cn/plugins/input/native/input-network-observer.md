# input_network_observer 插件

## 简介

`input_network_observer` 使用 eBPF 观察四层连接和七层请求。请在支持 eBPF 的 Linux x86-64 测试机上运行，并确认内核、驱动和权限满足要求。实例开关 `enable_ebpf_network_observer` 默认开启。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Dev](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.1.4 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | 无 | 固定为 `input_network_observer`。 |
| ProbeConfig | object | 是 | 无 | 观测配置，包含以下三组必填设置及可选的工作负载选择器。 |
| ProbeConfig.L7Config | object | 是 | 无 | 七层观测配置。 |
| ProbeConfig.L7Config.Enable | bool | 是 | 无 | 是否启用七层协议解析。 |
| ProbeConfig.L7Config.SampleRate | number | 否 | 0.01 | 七层日志和 Span 的常规采样率，取值范围为 0 到 1。慢请求和错误请求可能被额外采样。 |
| ProbeConfig.L7Config.EnableMetric | bool | 否 | false | 是否上报指标。 |
| ProbeConfig.L7Config.EnableLog | bool | 否 | false | 是否上报日志。 |
| ProbeConfig.L7Config.EnableSpan | bool | 否 | false | 是否上报 Span。 |
| ProbeConfig.L4Config | object | 是 | 无 | 四层观测配置。 |
| ProbeConfig.L4Config.Enable | bool | 是 | 无 | 是否启用四层连接观测。 |
| ProbeConfig.ApmConfig | object | 是 | 无 | 应用设置。 |
| ProbeConfig.ApmConfig.AppName | string | 条件必填 | 空 | 应用名称。按工作负载筛选时需设置非空值，否则无法关联匹配的容器。 |
| ProbeConfig.ApmConfig.AppId | string | 否 | 空 | 应用标识。 |
| ProbeConfig.ApmConfig.Workspace | string | 否 | 空 | 工作空间。 |
| ProbeConfig.ApmConfig.ServiceId | string | 否 | 空 | 服务标识。 |
| ProbeConfig.ApmConfig.Language | string | 否 | 空 | 应用语言。 |
| ProbeConfig.WorkloadSelectors | object 数组 | 否 | 空 | 按 Kubernetes 工作负载筛选。省略或设为空数组时会注册全局匹配配置。 |
| ProbeConfig.WorkloadSelectors[].Namespace | string | 是 | 无 | 每个选择器匹配的命名空间。 |
| ProbeConfig.WorkloadSelectors[].WorkloadKind | string | 是 | 无 | 工作负载类型，如 `Deployment`、`DaemonSet` 或 `StatefulSet`。 |
| ProbeConfig.WorkloadSelectors[].WorkloadName | string | 是 | 无 | 工作负载名称。 |

**采集范围**。当前 HTTP 解析逻辑会额外采样耗时超过 500 毫秒或状态码不小于 400 的请求。即使 `SampleRate: 0` 也可能生成日志或 Span。要关闭相应的七层输出，请分别设置 `EnableLog: false` 或 `EnableSpan: false`。指标由 `EnableMetric` 独立控制。

事件可能包含 HTTP 路径、请求及响应正文或 SQL 语句。请在授权范围内限定工作负载，检查样本及下游访问权限。不要在共享环境中通过删除选择器来排查无数据问题。

## 样例

### 开启 L7/L4 与应用探针配置

* 输入

以下示例选择 `default` 命名空间的 `test-workload` Deployment。请使用合成流量并在加载配置前完成以下检查。

1. 在目标应用所在节点以 Kubernetes 容器模式运行采集器，确认 eBPF 探针可用。
2. 确认已经部署兼容的 Kubernetes 元数据服务。默认地址为 `loongcollector-singleton:8899`，可通过实例参数 `k8s_metadata_server_name` 和 `k8s_metadata_server_port` 调整。仅完成 [Kubernetes 快速开始](../../../installation/start-with-k8s.md) 不会创建该服务。若使用 [Kubernetes 元数据插件](../extended/service-kubernetesmeta-v2.md#环境变量)，可将 Service 的 `port: 8899` 转到默认监听的 `targetPort: 9000`。本例按 Deployment 筛选，元数据端至少开启 `Pod: true` 和 `ReplicaSet: true` 并授予相应读取权限。仅启用 Pod 无法通过 ReplicaSet 还原 Deployment 名称。
3. 从采集器日志核对 `k8smetadata enable status`、服务地址和端口。确认服务可访问，并且能把容器 ID 关联到命名空间、工作负载类型和名称。元数据功能依赖 `KUBERNETES_SERVICE_HOST`，不要启用 `disable_k8s_meta`。
4. 将下例中的应用标识和选择器替换为测试环境中的实际值。配置生效后，让测试应用在对应节点上处理几次 HTTP 请求。

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_network_observer
    ProbeConfig:
      L7Config:
        Enable: true
        SampleRate: 1.0
        EnableMetric: false
        EnableSpan: false
        EnableLog: true
      L4Config:
        Enable: true
      ApmConfig:
        AppName: test-app-name
        AppId: test-app-id
        Workspace: test-workspace
        ServiceId: test-service-id
      WorkloadSelectors:
        - WorkloadName: test-workload
          Namespace: default
          WorkloadKind: Deployment
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* 输出

示例启用了七层日志，采样率设为 1。在标准输出中查找请求对应的日志事件。`latency` 是请求到响应的耗时，单位为纳秒。其余字段随协议和可用的容器元数据而变化。若无输出，请先检查探针加载日志、工作负载匹配结果及实际请求是否经过该节点。
