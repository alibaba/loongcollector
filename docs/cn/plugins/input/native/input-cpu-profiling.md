# input_cpu_profiling 插件

## 简介

`input_cpu_profiling` 使用 eBPF 探针采集进程的 CPU 调用栈和采样数据。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.3.4 及以上

## 配置参数

此插件适用于支持 eBPF 的 Linux x86-64 主机，默认未注册。默认环境检查要求内核版本至少为 4.19，请确认 BTF 可用。请先在[实例配置](../../../configuration/system-config.md)顶层设置 `"enable_ebpf_cpu_profiling": true`，重启 LoongCollector 后再加载采集配置。检查运行日志，确认驱动、内核和权限均满足要求。

* 表 1 列出基本选项。

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | 无 | 固定为 `input_cpu_profiling`。 |
| CollectIntervalMs | uint | 否 | 0 | 聚合和读取采样数据的间隔，单位为毫秒。多份配置共用最小的正值。未指定正值时使用 1000 毫秒。 |
| CommandLines | []string | 否 | 空 | 按命令行正则表达式筛选进程。省略时不按命令行过滤。 |
| AppName | string | 否 | 空 | 设置 `labels` 字符串内的 `__name__` 属性，不参与进程匹配。 |
| Language | string | 否 | java | 设置输出的 `language` 字段。 |
| ContainerFilters | object | 否 | 空 | 仅在容器模式下使用，见表 2。 |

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

## 样例

### 采集进程 CPU 性能剖析数据

* 输入

准备好 GCC，先加载下方配置，再在空的测试目录执行以下命令。保留帧指针和调试信息以方便识别调用栈。

```shell
cat > fibo.c << 'EOF'
#include <stdio.h>
int fibo(int n) {
    if (n <= 1)
        return n;
    return fibo(n - 1) + fibo(n - 2);
}
int main() {
    int n = 42;
    int result = fibo(n);
    printf("fibo(%d) = %d\n", n, result);
    return 0;
}
EOF
gcc -O0 -g -fno-omit-frame-pointer -o fibo fibo.c
for i in 1 2 3 4 5; do ./fibo; done
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_cpu_profiling
    CommandLines:
      - ".*fibo.*"
    AppName: "fibo_app"
    Language: "C"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* 输出

以下只展示部分日志字段。`labels` 是包含 JSON 的字符串。读取事件后，再将该字符串解析为 JSON，即可访问应用名 `__name__` 和线程名 `thread`。实际采样值和堆栈随运行环境变化。

```json
{
  "dataType": "CallStack",
  "language": "C",
  "name": "fibo",
  "type": "profile_cpu",
  "units": "nanoseconds",
  "val": "50000000",
  "labels": "{\"__name__\":\"fibo_app\",\"thread\":\"fibo\"}"
}
```
