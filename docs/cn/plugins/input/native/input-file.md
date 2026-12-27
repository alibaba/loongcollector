# 文本日志

## 简介

`input_file` 持续读取文本日志，将内容写入事件的 `content` 字段。默认按换行符分隔记录。采集压缩归档前，请先解压到独立目录，避免将压缩数据当作文本读取。

`FilePaths` 只允许配置一个路径。一个带通配符的路径可以匹配多个文件。需要采集不同路径时，请分别创建采集配置，避免匹配范围重叠。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型，固定为 `input_file`。 |
| FilePaths | []string | 是 | 无 | **只允许配置一个路径**，用仅含一个元素的数组表示。可用 `*` 匹配文件名或单层目录，用 `**` 递归匹配目录。`**` 只能出现一次，且必须紧邻文件名所在的路径段，例如 `/var/log/app/**/*.log`。 |
| MaxDirSearchDepth | int | 否 | 0 | 使用 `**` 时向下搜索的最大目录深度，范围为 0～1000。要采集子目录，请设置正值。 |
| PreservedDirDepth | int | 否 | -1 | 在此深度以内保留目录监控，更深的目录可因不活跃而超时。负值表示不按深度超时。 |
| AllowingCollectingFilesInRootDir | bool | 否 | false | 允许直接采集根目录下的文件。启用后会打开进程级开关，建议明确指定业务子目录。 |
| MaxCheckpointDirSearchDepth | uint | 否 | 0 | 还原检查点时如果文件已被移动，找回文件的最大目录搜索深度。 |
| ExcludeFilePaths | []string | 否 | 空 | 按绝对路径排除文件，支持 `*` 通配符。 |
| ExcludeFiles | []string | 否 | 空 | 按文件名排除文件，支持 `*` 通配符。 |
| ExcludeDirs | []string | 否 | 空 | 按绝对路径排除目录，支持 `*` 通配符。 |
| FileEncoding | string | 否 | utf8 | 文件编码，支持 `utf8` 和 `gbk`。 |
| TailSizeKB | uint | 否 | 1024（Linux），51200（Windows） | 首次从文件末尾回读的窗口大小，单位为 KiB，上限为 104857600。创建不超过 10 分钟的文件默认取原配置和 20 MiB 中的较大值。若 ReadDelaySkipThresholdBytes 大于 0，先将 20 MiB 限制在该字节阈值内，再与原配置取较大值。旧文件或无法获取创建时间时使用原配置。文件小于窗口时从头读取。 |
| UseAutoFixedTailSize | bool | 否 | false | 设为 true 时，首次尾读始终按 TailSizeKB 定位。若 TailSizeKB 为 0 且只希望从末尾读取后续追加内容，需将此项设为 true，否则新文件可能回读最多 20 MiB。此项不影响检查点续读或已有的从头读取逻辑。 |
| Multiline | object | 否 | 空 | 多行聚合选项。见表 1。 |
| EnableContainerDiscovery | bool | 否 | false | 是否启用容器发现功能。需将 LoongCollector 部署在容器中，并提供运行时和宿主机文件访问权限。此时填写目标容器内的路径。 |
| ContainerFilters | object | 否 | 空 | 容器过滤选项。多个选项之间为“且”的关系，仅当 `EnableContainerDiscovery` 为 `true` 时有效，见表 2。 |
| ExternalK8sLabelTag | map[string]string | 否 | 空 | 将 Pod 标签映射到事件组标签。例如 `app: k8s_label_app` 将标签 `app` 的值写入 `k8s_label_app`。 |
| ExternalEnvTag | map[string]string | 否 | 空 | 将目标容器环境变量映射到事件组标签。例如 `VERSION: env_version`。请勿映射密钥等敏感变量。 |
| CollectingContainersMeta | bool | 否 | false | 启用容器发现后，是否记录采集配置与容器的匹配结果。需要单独配置 [`input_internal_config_container_info`](../inputs.md#使用说明) 才能输出快照。 |
| FileOffsetKey | string | 否 | 不添加 | 保存日志起始字节偏移量的字段名。填 `__default__` 时使用 `__file_offset__`。如需记录 inode，另设 `Tags.FileInodeTagKey`。 |
| FlushTimeoutSecs | uint | 否 | 60 | 当文件超过指定时间未出现新的完整日志行时，将当前读取缓存中的内容作为**一条数据**输出。 |
| EnableExactlyOnce | uint | 否 | 0 | 实验性功能，指定 Exactly Once 并发度。0 表示关闭，默认上限为 512。仅在配套的 SLS 投递链路中评估，不能据此推断其他输出端具备去重保证。 |
| ReadDelayAlertThresholdBytes | uint | 否 | 209715200 | 默认阈值为 200 MiB。读取到数据后，若未读字节数持续超过阈值并达到告警等待时间（默认 60 秒），则报告读取延迟。告警可能包含本次读取内容的前 256 字节。 |
| ReadDelaySkipThresholdBytes | uint | 否 | 0 | 0 表示不跳过。设置正值后，若本次读取后剩余的字节数超过阈值，采集器立即跳到文件末尾并清空读取缓冲区，**未处理的数据会丢失**。跳读会立即触发告警，可能包含本次读取内容的前 256 字节。 |
| CloseUnusedReaderIntervalSec | uint | 否 | 60 | 空闲文件句柄的关闭间隔，单位为秒。实际关闭时间有一定浮动。 |
| RotatorQueueSize | uint | 否 | 20 | 文件轮转队列容量。频繁轮转时应同时检查读取速度和文件保留时间。 |
| TailingAllMatchedFiles | bool | 否 | false | 设为 `true` 时跳过常规检查点恢复和首次发现时的文件活跃度筛选，可能重复读取历史内容。 |
| AllowingIncludedByMultiConfigs | bool | 否 | false | 是否允许当前配置采集其他配置已匹配的文件。 |
| Tags | map[string]string | 否 | 空 | 键为标签配置项，值为输出标签名。值为空字符串时删除标签，为 `__default__` 时使用默认名称。例如 `K8sPodNameTagKey: pod` 将 Pod 名称写入 `pod` 标签。 |

* 表 1 列出多行聚合选项。

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Mode | string | 否 | custom | `custom` 按正则表达式合并，`JSON` 识别跨行 JSON，`whole_file` 按整文件读取，较大的文件可能因读取缓冲区限制被拆分。 |
| IgnoringUnmatchWarning | bool | 否 | false | 是否忽略多行匹配失败的警告。此项不改变未匹配内容的处理方式。 |
| StartPattern | string | 条件必填 | 空 | 第一行的正则表达式。`custom` 模式至少设置 `StartPattern` 和 `EndPattern` 之一。 |
| ContinuePattern | string | 否 | 空 | 续行的正则表达式。只能搭配行首或行尾之一。单独设置或同时设置三个表达式时，此项会被忽略。 |
| EndPattern | string | 条件必填 | 空 | 最后一行的正则表达式。可与 `StartPattern` 配合使用。 |
| FileWriteMode | string | 否 | append | 仅用于 `whole_file` 模式。`append` 表示追加写入，`overwrite` 表示文件在原位截断并重写，此时从头读取。 |
| MaxWholeFileBytes | uint | 否 | 10485760 | 仅在 `Mode: whole_file` 且 `FileWriteMode: overwrite` 时限制大小，单位为字节，默认 10 MiB。超过上限时跳过本次读取。`append` 模式不使用此上限。 |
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

* 表 3 列出 `Tags` 可配置的标签名。容器标签仅在启用容器发现时添加。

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

### 采集指定目录下的文件

从 `/home/test-log` 目录采集文件名匹配 `*.log` 的日志，并将结果写入标准输出。

* 输入

```json
{"key1": 123456, "key2": "abcd"}
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(.*)$'
    Keys:
      - message
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* 输出

```json
{
    "message": "{\"key1\": 123456, \"key2\": \"abcd\"}"
}
```

启用 `Tags: true` 后，[标准输出插件](../../flusher/extended/flusher-stdout.md)在单独的 `[Event]` 行打印组标签，可在该行查找 `__path__`。本页输出仅展示相关的日志字段。以下示例独立运行，请勿同时启用路径重叠的采集配置。

### 递归采集匹配的文件

从 `/home/test-log` 向下最多搜索 10 层目录，采集匹配 `*.log` 的文件并将日志写入标准输出。

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/**/*.log
    MaxDirSearchDepth: 10
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### 采集 K8s 容器文件（仅限以 DaemonSet 部署的 LoongCollector / 容器采集场景）

在 `default` 命名空间内选择名称以 `deploy` 开头且带有 `version: v1.0` 标签的 Pod，排除环境变量 `ID` 为 `123` 的容器。采集其余容器内的 `/home/test-log/*.log` 并将日志写入标准输出。

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
    EnableContainerDiscovery: true
    ContainerFilters:
      K8sNamespaceRegex: ^default$
      K8sPodRegex: ^(deploy.*)$
      IncludeK8sLabel:
        version: v1.0
      ExcludeEnv:
        ID: "123"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

### 采集简单多行日志

用行首正则表达式切分 `/home/test-log/regMulti.log` 中的多行日志，再提取字段并写入标准输出。

* 输入

```plain
[2022-07-07T10:43:27.360266763] [INFO] java.lang.Exception: exception happened
    at com.aliyun.sls.devops.logGenerator.type.RegexMultiLog.f2(RegexMultiLog.java:108)
    at java.base/java.lang.Thread.run(Thread.java:833)
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/regMulti.log
    Multiline:
      StartPattern: \[\d+-\d+-\w+:\d+:\d+\.\d+]\s\[\w+]\s.*
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Keys:
      - time
      - level
      - msg
    Regex: \[(\S+)]\s\[(\S+)]\s(.*)
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* 输出

```json
{
    "time": "2022-07-07T10:43:27.360266763",
    "level": "INFO",
    "msg": "java.lang.Exception: exception happened\n    at com.aliyun.sls.devops.logGenerator.type.RegexMultiLog.f2(RegexMultiLog.java:108)\n    at java.base/java.lang.Thread.run(Thread.java:833)"
}
```

### 采集复杂多行日志

用行首和行尾正则表达式切分 `/home/test-log/regMulti.log` 中的多行日志，再提取字段并写入标准输出。

* 输入

```plain
[2022-07-07T10:43:27.360266763] [ERROR] java.lang.Exception: exception happened
[2022-07-07T10:43:27.360266763]    at com.aliyun.sls.devops.logGenerator.type.RegexMultiLog.f2(RegexMultiLog.java:108)
[2022-07-07T10:43:27.360266763]    at java.base/java.lang.Thread.run(Thread.java:833)
[2022-07-07T10:43:27.360266763]    ... 23 more
[2022-07-07T10:43:27.360266763] Some user custom log
[2022-07-07T10:43:27.360266763] Some user custom log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/regMulti.log
    Multiline:
      StartPattern: \[\d+-\d+-\w+:\d+:\d+\.\d+].*Exception.*
      EndPattern: .*\.\.\. \d+ more
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Keys:
      - msg
      - time
    Regex: (\[(\S+)].*)
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* 输出

第一条异常堆栈匹配起止行。其余两行未匹配起始行，按默认策略分别输出。

```json
{
    "time": "2022-07-07T10:43:27.360266763",
    "msg": "[2022-07-07T10:43:27.360266763] [ERROR] java.lang.Exception: exception happened\n[2022-07-07T10:43:27.360266763]    at com.aliyun.sls.devops.logGenerator.type.RegexMultiLog.f2(RegexMultiLog.java:108)\n[2022-07-07T10:43:27.360266763]    at java.base/java.lang.Thread.run(Thread.java:833)\n[2022-07-07T10:43:27.360266763]    ... 23 more"
}

{
    "time": "2022-07-07T10:43:27.360266763",
    "msg": "[2022-07-07T10:43:27.360266763] Some user custom log"
}

{
    "time": "2022-07-07T10:43:27.360266763",
    "msg": "[2022-07-07T10:43:27.360266763] Some user custom log"
}
```
