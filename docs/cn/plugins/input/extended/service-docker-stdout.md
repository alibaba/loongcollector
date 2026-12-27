# 容器标准输出

## 简介

`service_docker_stdout` 读取容器标准输出和标准错误，将日志正文写入 `content`。可根据容器标签、环境变量或 Kubernetes 元数据选择容器，合并堆栈等多行日志，并添加容器和主机信息。

请先按 [Kubernetes 部署指南](../../../installation/start-with-k8s.md) 挂载节点的日志目录、`/proc` 和容器运行时套接字。若要使用标准输出验证采集结果，请限制目标范围，避免重复采集 LoongCollector 自身的日志。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.8.0 及以上

## 配置参数

### 基本参数

| 参数 | 类型 | 是否必选 | 说明 |
| ----------------- | ------- | ---- | -------------------------------------------------------------------------- |
| Type | string | 是 | 插件类型，固定为 `service_docker_stdout` |
| Stdout | bool | 否 | 是否采集标准输出，默认 `true`。 |
| Stderr | bool | 否 | 是否采集标准错误，默认 `true`。 |
| StartLogMaxOffset | int64 | 否 | 首次发现容器时，从日志文件末尾最多回读的字节数，默认 131072。 |
| UsePipelineEventTags | bool | 否 | 是否按 `global.UsingOldContentTag` 决定容器字段的存放位置，默认 `false`。 |
| FlushIntervalMs | int | 否 | 启动时立即刷新容器发现结果，此后按此间隔检查更新，默认 3000 毫秒。 |
| ReadIntervalMs | int | 否 | 读取日志的间隔，默认 1000 毫秒。 |
| SaveCheckPointSec | int | 否 | 保存读取进度的间隔，默认 60 秒。 |
| CloseUnChangedSec | int | 否 | 文件不再变化时关闭句柄的等待时间，默认 60 秒，最小为 10 秒。 |
| LogtailInDocker | bool | 否 | 在采集器容器内通过宿主机挂载路径读取日志，默认 `true`。 |
| CollectContainersFlag | bool | 否 | 默认 `false`。供 Go 容器自监控记录匹配结果，依赖 `metric_container` 的初始化。普通采集请保持关闭。要查看原生输入的匹配结果，请参考[容器匹配快照](../inputs.md#使用说明)。 |

### 筛选容器参数

请将这些参数直接写在 `service_docker_stdout` 下。不同筛选项必须同时满足。同一映射中任一条件命中即匹配，排除项优先。名称使用正则表达式。标签和环境变量的键按名称查找，值为空字符串时只检查键是否存在，以 `^` 开头时按正则表达式匹配，其他值按字面值精确匹配。

[容器发现](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/containercenter/container_center.go)会过滤部分环境变量，包括名称以 `KUBERNETES_` 开头、以 `PORT` 结尾或包含 `_SERVICE_PORT` 的变量。请使用应用自定义变量，例如 `LC_APP_ROLE`。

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

### 数据处理参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| BeginLineRegex | string | 否 | 日志首行的正则表达式。默认为空，按单行采集。匹配到新首行时输出之前缓存的日志。 |
| BeginLineCheckLength | int | 否 | 用来匹配首行的最大前缀长度，单位为字节，默认 10240。前缀应覆盖整个匹配范围。 |
| BeginLineTimeoutMs | int | 否 | 多行日志的等待超时，默认 3000 毫秒。 |
| MaxLogSize | int | 否 | 单条日志的最大长度，单位为字节。默认 524288，取值范围为 1024～20971520。 |
| ExternalK8sLabelTag | map[string]string | 否 | 将 Pod 标签名映射到输出标签名，如 `app: k8s_label_app`。 |
| ExternalEnvTag | map[string]string | 否 | 将容器环境变量名映射到输出标签名，如 `LC_STAGE: stage`。请勿映射凭证。 |

### 数据处理环境变量

| 环境变量 | 类型 | 是否必选 | 说明 |
| ---------------------- | ------ | ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `LOONG_ENV_TAGS` | string | 否 | <p>设置全局环境变量日志标签后，在日志中新增 **Agent 所在容器**可见的环境变量相关字段。多个环境变量名以 `\|` 分隔。</p><p>例如设置为 node_name\|node_ip，当采集 Pod 内暴露对应环境变量时，会以 tag 形式添加字段 node_ip:172.16.0.1 与 node_name:worknode。</p> |

## 容器标签

启用事件组标签后，`service_docker_stdout` 和 `service_docker_stdout_raw` 将容器名、IP、镜像及配置的外部标签写入事件组 Tag。与 `input_container_stdio` 一样，缺失的外部值不生成 Tag，已配置的外部映射可覆盖同名容器 Tag。

在 `service_docker_stdout` 或 `service_docker_stdout_raw` 的输入配置里省略 `UsePipelineEventTags` 或设为 `false` 时，容器字段按旧版格式写入正文，例如 `_container_name_` 和 `_image_name_`。显式设置 `UsePipelineEventTags: true` 后，`global.UsingOldContentTag` 省略或为 `false` 时写入组标签，为 `true` 时写入正文。

## 默认日志字段

下表描述默认正文格式。启用组标签后，容器元数据的位置会变化。Kubernetes 相关字段还取决于运行时返回的元数据。

| 字段名称 | 说明 |
| ------------------- | ------------------------------------------ |
| \_time\_ | 容器运行时记录的日志时间，例如 `2021-02-02T02:18:41.979147844Z`。 |
| \_source\_ | 输出流，取值为 `stdout` 或 `stderr`。 |
| \_image\_name\_ | 镜像名 |
| \_container\_name\_ | 容器名 |
| \_pod\_name\_ | Pod 名 |
| \_namespace\_ | Pod 所在的命名空间 |
| \_pod\_uid\_ | Pod 的唯一标识 |

## 样例

各示例独立使用。请先确认目标容器的元数据，在测试集群中每次只加载一份采集配置。输出应包含目标容器的新日志，并且 `_source_` 与所选输出流一致。

### 示例 1：按环境变量筛选容器 <a href="#h3-url-1" id="h3-url-1"></a>

采集环境变量包含 `LC_APP_ROLE=frontend` 且不含 `LC_STAGE=testing` 的容器的标准输出。

1. 在目标节点上检查容器环境变量。在 Docker 环境中，可设置 `CONTAINER_ID` 后运行以下命令，仅查看筛选所需的变量。请勿公开其他环境变量或完整的检查结果。

   ```bash
   docker inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "$CONTAINER_ID" |
     grep -E '^(LC_APP_ROLE|LC_STAGE)='
   ```

2. 创建采集配置。

```yaml
inputs:
  - Type: service_docker_stdout
    Stdout: true
    Stderr: false
    IncludeEnv:
        LC_APP_ROLE: "frontend"
    ExcludeEnv:
        LC_STAGE: "testing"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### 示例 2：按容器标签筛选 <a href="#h3-url-2" id="h3-url-2"></a>

采集容器标签包含 `io.kubernetes.container.name=nginx` 且不含 `io.kubernetes.pod.namespace=kube-system` 的容器标准输出。

1. 在 Docker 环境中，设置 `CONTAINER_ID` 后执行 `docker inspect --format '{{json .Config.Labels}}' "$CONTAINER_ID"`。在 containerd 节点上可查看 `crictl inspect "$CONTAINER_ID"` 返回的 `status.labels`。容器标签与 Pod 标签是不同的元数据。
2. 创建采集配置。

```yaml
inputs:
  - Type: service_docker_stdout
    Stdout: true
    Stderr: false
    IncludeContainerLabel:
      io.kubernetes.container.name: "nginx"
    ExcludeContainerLabel:
      io.kubernetes.pod.namespace: "kube-system"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### 示例 3：按命名空间、Pod 名称和容器名称筛选 <a href="#h3-url-3" id="h3-url-3"></a>

采集 `default` 命名空间下、名称以 `nginx-` 开头的 Pod 中 `nginx` 容器的标准输出。

1. 检查 Pod 信息。

用 `kubectl get pods -n default --show-labels` 查看标签，将变量 `POD` 设为目标 Pod 名称后执行 `kubectl describe pod -n default "$POD"`。

```plain
Name:         nginx-76d49876c7-r892w
Namespace:    default
...
Containers:
  nginx:
    Container ID:...
```

2. 创建采集配置。

```yaml
inputs:
  - Type: service_docker_stdout
    Stdout: true
    Stderr: false
    K8sNamespaceRegex: "^(default)$"
    K8sPodRegex: "^(nginx-.*)$"
    K8sContainerRegex: "^(nginx)$"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### 示例 4：按 Pod 标签筛选 <a href="#h3-url-4" id="h3-url-4"></a>

采集带有 `app=nginx` 标签的 Pod 的标准输出，排除 `env` 标签值以 `test` 开头的 Pod。

1. 检查 Pod 信息。

```plain
Name:         nginx-76d49876c7-r892w
Namespace:    default
...
Labels:       app=nginx
              ...
```

2. 创建采集配置。

```yaml
inputs:
  - Type: service_docker_stdout
    Stdout: true
    Stderr: false
    IncludeK8sLabel:
      app: "nginx"
    ExcludeK8sLabel:
      env: "^(test.*)$"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### 示例 5：多行日志的采集配置 <a href="#title-asn-vuf-17z" id="title-asn-vuf-17z"></a>

仅采集带有 `app=demo-java` 标签的测试 Pod 的标准错误流，将 Java 异常堆栈合并为一条日志。将 `app` 的值替换为实际测试应用的标签。

1. 确认日志以日期开头，堆栈行不带日期。

```plain
2021-02-03 14:18:41.969 ERROR [spring-cloud-monitor] [nio-8080-exec-4] c.g.s.web.controller.DemoController : java.lang.NullPointerException
at org.apache.catalina.core.ApplicationFilterChain.internalDoFilter(ApplicationFilterChain.java:193)
at org.apache.catalina.core.ApplicationFilterChain.doFilter(ApplicationFilterChain.java:166)
...
```

使用行首日期区分两条日志。

2. 创建采集配置。

```yaml
inputs:
  - Type: service_docker_stdout
    Stdout: false
    Stderr: true
    IncludeK8sLabel:
      app: demo-java
    BeginLineCheckLength: 32
    BeginLineRegex: '^\d{4}-\d{2}-\d{2} .*'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```
