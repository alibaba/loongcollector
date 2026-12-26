# 容器标准输出（原生插件）

## 简介

`input_container_stdio` 从容器的标准输出和标准错误流采集日志，将正文保存到 `content` 字段。可按容器元数据筛选、合并多行或附加标签。

本插件需要容器模式。请按 [Kubernetes 部署指南](../../../installation/start-with-k8s.md) 将节点上的 Pod 日志目录和 `/proc` 挂到 `/logtail_host` 下的对应位置，并挂载容器运行时套接字。确保采集器能发现目标容器并读取其日志。使用标准输出验证时，只匹配测试容器，避免采集器重复读取自身的输出。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | 无 | 固定为 `input_container_stdio`。 |
| IgnoringStdout | bool | 否 | false | 是否忽略标准输出（stdout）。 |
| IgnoringStderr | bool | 否 | false | 是否忽略标准错误（stderr）。 |
| IgnoreParseWarning | bool | 否 | false | 是否忽略容器日志解析告警。 |
| KeepingSourceWhenParseFail | bool | 否 | true | 解析失败时是否保留原始内容。 |
| FileEncoding | string | 否 | utf8 | 文件编码，支持 `utf8` 和 `gbk`。 |
| TailSizeKB | uint | 否 | 1024（Linux） | 首次从文件末尾回读的窗口大小，单位为 KiB。创建不超过 10 分钟的文件默认取原配置和 20 MiB 中的较大值。若 ReadDelaySkipThresholdBytes 大于 0，先将 20 MiB 限制在该字节阈值内，再与原配置取较大值。旧文件或无法获取创建时间时使用原配置。文件小于窗口时从头读取。 |
| UseAutoFixedTailSize | bool | 否 | false | 设为 true 时，首次尾读始终按 TailSizeKB 定位。若 TailSizeKB 为 0 且只希望从末尾读取后续追加内容，需将此项设为 true，否则新文件可能回读最多 20 MiB。此项不影响检查点续读或已有的从头读取逻辑。 |
| Multiline | object | 否 | 空 | 多行聚合选项，见表 1。请只选择一种输出流，以免交错的 stdout 和 stderr 被合并到同一条记录中。 |
| ContainerFilters | object | 否 | 空 | 容器过滤选项，见表 2。 |
| ExternalK8sLabelTag | map[string]string | 否 | 空 | 将 Pod 标签映射到事件组标签。例如 `app: k8s_label_app` 将标签 `app` 的值写入 `k8s_label_app`。 |
| ExternalEnvTag | map[string]string | 否 | 空 | 将目标容器环境变量映射到事件组标签。例如 `VERSION: env_version`。请勿映射密钥等敏感变量。 |
| CollectingContainersMeta | bool | 否 | false | 是否记录采集配置与容器的匹配结果。需要单独配置 [`input_internal_config_container_info`](../inputs.md#使用说明) 才能输出快照。 |
| FileOffsetKey | string | 否 | 不添加 | 保存日志起始字节偏移量的字段名。填 `__default__` 时使用 `__file_offset__`。如需记录 inode，另设 `Tags.FileInodeTagKey`。 |
| FlushTimeoutSecs | uint | 否 | 60 | 当文件超过指定时间未出现新的完整日志行时，将当前读取缓存中的内容作为**一条数据**输出。 |
| ReadDelayAlertThresholdBytes | uint | 否 | 209715200 | 默认阈值为 200 MiB。读取到数据后，若未读字节数持续超过阈值并达到告警等待时间（默认 60 秒），则报告读取延迟。告警可能包含本次读取内容的前 256 字节。 |
| ReadDelaySkipThresholdBytes | uint | 否 | 0 | 0 表示不跳过。设置正值后，若本次读取后剩余的字节数超过阈值，采集器立即跳到文件末尾并清空读取缓冲区，**未处理的数据会丢失**。跳读会立即触发告警，可能包含本次读取内容的前 256 字节。 |
| CloseUnusedReaderIntervalSec | uint | 否 | 60 | 空闲文件句柄的关闭间隔，单位为秒。实际关闭时间有一定浮动。 |
| RotatorQueueSize | uint | 否 | 20 | 文件轮转队列容量。频繁轮转时应同时检查读取速度和文件保留时间。 |
| TailingAllMatchedFiles | bool | 否 | false | 设为 `true` 时跳过常规检查点恢复和首次发现时的文件活跃度筛选，可能重复读取历史内容。 |
| AllowingIncludedByMultiConfigs | bool | 否 | false | 是否允许本配置采集其他配置已经匹配的容器日志。 |
| Tags | map[string]string | 否 | 空 | 键为标签配置项，值为输出标签名。值为空字符串时删除标签，为 `__default__` 时使用默认名称。例如 `K8sPodNameTagKey: pod` 将 Pod 名称写入 `pod` 标签。 |

* 表 1 列出多行聚合选项。

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Mode | string | 否 | custom | `custom` 按正则表达式合并，`JSON` 识别跨行 JSON。容器标准流不支持按整文件读取。 |
| IgnoringUnmatchWarning | bool | 否 | false | 是否忽略多行匹配失败的警告。此项不改变未匹配内容的处理方式。 |
| StartPattern | string | 条件必填 | 空 | 第一行的正则表达式。`custom` 模式至少设置 `StartPattern` 和 `EndPattern` 之一。 |
| ContinuePattern | string | 否 | 空 | 续行的正则表达式。只能搭配行首或行尾之一。单独设置或同时设置三个表达式时，此项会被忽略。 |
| EndPattern | string | 条件必填 | 空 | 最后一行的正则表达式。可与 `StartPattern` 配合使用。 |
| UnmatchedContentTreatment | string | 否 | single_line | `single_line` 将未匹配的每一行单独作为一条事件，`discard` 丢弃未匹配内容。 |

* 表 2 列出容器过滤选项。

`ContainerFilters` 中的不同过滤项必须同时满足。同一映射中任一条件命中即匹配该项，排除项优先。省略某项表示不按该项筛选。

名称条件按正则表达式搜索子串。标签和环境变量按键名精确查找。值为空字符串时只检查键是否存在，以 `^` 开头时按正则表达式匹配，其余值按字面值匹配。例如 `^prod` 匹配以 `prod` 开头的值，`^prod$` 只匹配 `prod`。数字等非字符串值需加引号。

容器发现会[过滤部分环境变量](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/containercenter/container_center.go)，包括名称以 `KUBERNETES_` 开头、以 `PORT` 结尾或包含 `_SERVICE_PORT` 的变量。请选用应用自己设置的变量，如 `LC_APP_ROLE`。

| 参数 | 类型 | 是否必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| K8sNamespaceRegex | string | 否 | 空 | 匹配命名空间名称。 |
| K8sPodRegex | string | 否 | 空 | 匹配 Pod 名称。 |
| K8sContainerRegex | string | 否 | 空 | 匹配 Kubernetes 容器名称。 |
| IncludeK8sLabel | map[string]string | 否 | 空 | 保留匹配 Pod 标签的容器。 |
| ExcludeK8sLabel | map[string]string | 否 | 空 | 排除匹配 Pod 标签的容器。 |
| IncludeEnv | map[string]string | 否 | 空 | 保留匹配环境变量的容器。 |
| ExcludeEnv | map[string]string | 否 | 空 | 排除匹配环境变量的容器。 |
| IncludeContainerLabel | map[string]string | 否 | 空 | 保留匹配容器标签的容器。 |
| ExcludeContainerLabel | map[string]string | 否 | 空 | 排除匹配容器标签的容器。 |

## 默认日志字段

解析成功的记录包含以下字段。

| 字段名称 | 说明 |
| ------------------- | ------------------------------------------ |
| \_time\_ | 容器运行时记录的日志时间，例如 `2021-02-02T02:18:41.979147844Z`。 |
| \_source\_ | 输出流，取值为 `stdout` 或 `stderr`。 |

## 默认标签字段

在 `Tags` 中使用下列配置项。实际输出取决于容器运行时提供的元数据和输出插件。

| 配置项 | 是否默认添加 | 默认标签名 |
| --- | --- | --- |
| FileInodeTagKey | 否 | `__inode__` |
| FilePathTagKey | 是 | `__path__` |
| K8sNamespaceTagKey | 是 | `_namespace_` |
| K8sPodNameTagKey | 是 | `_pod_name_` |
| K8sPodUidTagKey | 是 | `_pod_uid_` |
| ContainerNameTagKey | 是 | `_container_name_` |
| ContainerIpTagKey | 是 | `_container_ip_` |
| ContainerImageNameTagKey | 是 | `_image_name_` |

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
  - Type: input_container_stdio
    IgnoringStdout: false
    IgnoringStderr: true
    ContainerFilters:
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
  - Type: input_container_stdio
    IgnoringStdout: false
    IgnoringStderr: true
    ContainerFilters:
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
  - Type: input_container_stdio
    IgnoringStdout: false
    IgnoringStderr: true
    ContainerFilters:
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
  - Type: input_container_stdio
    IgnoringStdout: false
    IgnoringStderr: true
    ContainerFilters:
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
  - Type: input_container_stdio
    IgnoringStdout: true
    IgnoringStderr: false
    ContainerFilters:
      IncludeK8sLabel:
        app: demo-java
    Multiline:
      StartPattern: '^\d{4}-\d{2}-\d{2} .*'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```
