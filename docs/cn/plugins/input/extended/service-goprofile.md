# Go 性能剖析

## 简介

`service_go_profile` 从 Go 应用的 pprof 端点抓取采样数据，并将调用栈作为日志事件输出。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/input/goprofile/manager.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本说明

* 推荐版本：iLogtail v1.7.1 及以上

## 配置参数

### 全局参数

| 参数 | 类型和默认值 | 说明 |
| --- | --- | --- |
| Type | string，必填 | 固定为 `service_go_profile`。 |
| Mode | string，必填 | 目标发现方式，支持 `host` 和 `kubernetes`。容器自动发现存在限制，见下文。 |
| Config | object，必填 | 模式对应的子配置。 |
| Interval | int32，`10` | 抓取间隔，单位为秒。 |
| Timeout | int32，`15` | 抓取超时，单位为秒。 |
| BodyLimitSize | int32，`10240` | 响应体大小上限，单位为 KB。 |
| EnabledProfiles | []string，`["cpu", "mem", "goroutines", "mutex", "block"]` | 要抓取的性能数据类型。 |
| Labels | map[string]string，`{}` | 附加到全部目标的标签。 |

### host 模式子配置

为每个地址的 `InstanceLabels` 指定 `service` 标签。[静态发现逻辑](https://github.com/alibaba/loongcollector/blob/main/plugins/input/goprofile/discovery_static.go) 会优先读取并移除全局 `Labels.service`，因此多地址配置只设置一次全局值可能导致后续地址缺少服务名。

* 子配置

| 参数 | 类型，默认值 | 说明 |
|-----------|--------------------|-------------------|
| Addresses | []Address，无默认值（必填） | 需要抓取的应用地址列表。 |

* Address 配置

| 参数 | 类型，默认值 | 说明 |
|----------------|------------------------|--------------|
| Host | string，无默认值（必填） | 实例地址 |
| Port | int32，无默认值（必填） | 实例端口 |
| InstanceLabels | map[string]string，`{}` | 当前地址的标签，请包含 `service`。 |

### kubernetes 模式子配置

[自动发现逻辑](https://github.com/alibaba/loongcollector/blob/main/plugins/input/goprofile/discovery_kubernetes.go) 需要读取目标容器的 `ILOGTAIL_PROFILE_PORT`，并将其与容器 IP 组合成抓取地址。[容器发现](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/containercenter/container_center.go)会过滤部分环境变量，包括名称以 `KUBERNETES_` 开头、以 `PORT` 结尾或包含 `_SERVICE_PORT` 的变量。这会导致该端口不可见，即使 Pod 标签匹配也无法生成目标。使用当前版本时，建议选择 `host` 模式，填写采集器可访问的固定地址。

以下选项只用于 `Config` 下的容器筛选和标签映射。不同筛选项必须同时满足。同一映射中任一条件命中即匹配，排除项优先。名称使用正则表达式。标签和环境变量的键按名称查找，值为空字符串时只检查键是否存在，以 `^` 开头时按正则表达式匹配，其他值按字面值精确匹配。

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| K8sNamespaceRegex | string | 否 | 匹配命名空间名称。 |
| K8sPodRegex | string | 否 | 匹配 Pod 名称。 |
| K8sContainerRegex | string | 否 | 匹配 Kubernetes 容器名称。 |
| IncludeK8sLabel | map[string]string | 否 | 保留匹配 Pod 标签的容器。 |
| ExcludeK8sLabel | map[string]string | 否 | 排除匹配 Pod 标签的容器。 |
| IncludeEnv | map[string]string | 否 | 保留匹配环境变量的容器。 |
| ExcludeEnv | map[string]string | 否 | 排除匹配环境变量的容器。 |
| IncludeContainerLabel | map[string]string | 否 | 保留匹配容器标签的容器。 |
| ExcludeContainerLabel | map[string]string | 否 | 排除匹配容器标签的容器。 |
| ExternalK8sLabelTag | map[string]string | 否 | 将 Pod 标签名映射到输出标签名，如 `app: k8s_label_app`。 |
| ExternalEnvTag | map[string]string | 否 | 将容器环境变量名映射到输出标签名，如 `LC_STAGE: stage`。请勿映射凭证。 |

## 样例

目标应用需要启用 pprof，且采集器必须能够访问其端口。请限制诊断接口的访问范围，避免在公网开放。主机示例假设应用与采集器位于同一网络命名空间。

### 采集 host 模式性能数据

* 配置样例

```yaml
enable: true
inputs:
  - Type: service_go_profile
    Mode: host
    Labels:
      environment: test
    Config:
      Addresses:
        - Host: "127.0.0.1"
          Port: 18689
          InstanceLabels:
            service: example-go
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 采集结果节选，实际数值取决于应用负载。

```json
{"language":"go","type":"profile_mem","dataType":"CallStack","units":"bytes","valueTypes":"inuse_space","val":"1615794.00"}
```

### 采集 Kubernetes 应用的性能数据

为目标应用提供一个可从采集器访问的内部地址。示例假定 `demo` 命名空间下的 `example-go` Service 只指向一个测试实例，并通过 18689 端口暴露 pprof。请确认集群 DNS、网络策略和监听地址允许来自采集器的访问。若需要逐实例采样，请为每个目标配置独立、稳定的地址，避免同一抓取地址轮流命中不同的 Pod。

* 配置样例

```yaml
enable: true
inputs:
  - Type: service_go_profile
    Mode: host
    Config:
      Addresses:
        - Host: example-go.demo.svc
          Port: 18689
          InstanceLabels:
            service: example-go
            namespace: demo
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 验证

检查目标应用是否收到对 `/debug/pprof/` 下相应接口的请求，再检查输出中的调用栈和标签。若没有请求，请先从采集器所在网络核对域名解析和端口连通性。
