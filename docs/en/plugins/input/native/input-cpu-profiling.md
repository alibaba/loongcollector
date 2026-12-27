# input_cpu_profiling plugin

## Overview

`input_cpu_profiling` uses eBPF probes to collect process CPU call stacks and samples.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.3.4 or later.

## Configuration parameters

This plugin requires an eBPF-capable Linux x86-64 host. It is unregistered by default. The default environment check requires kernel 4.19 or later. Verify that BTF is available. Set `"enable_ebpf_cpu_profiling": true` at the top level of the [instance configuration](../../../configuration/system-config.md), restart LoongCollector, and then load the collection configuration. Check the runtime logs for driver, kernel, and permission issues.

* Table 1 lists the basic options.

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | None | Set to `input_cpu_profiling`. |
| CollectIntervalMs | uint | No | 0 | Interval in milliseconds for aggregating and reading samples. Configurations share the smallest positive value. If none is positive, the plugin uses 1000 ms. |
| CommandLines | []string | No | Empty | Filter processes using regular expressions against their command lines. Omit to skip command-line filtering. |
| AppName | string | No | Empty | Set the `__name__` property in the `labels` string. This setting does not affect process matching. |
| Language | string | No | java | Set the `language` output field. |
| ContainerFilters | object | No | Empty | Used only in container mode. See Table 2. |

* Table 2 lists the container filters.

All filter categories in `ContainerFilters` must match. Within a map, any matching entry satisfies that filter. Exclusions take precedence. Omit a filter to skip that check.

Name filters search for a substring using a regular expression. Label and environment variable keys must match exactly. An empty value checks only for key presence. A value starting with `^` is a regular expression. Other values are literal. For example, `^prod` matches values beginning with `prod`, while `^prod$` matches only `prod`. Quote numbers and other non-string values.

Container discovery [filters out some environment variables](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/containercenter/container_center.go), including names starting with `KUBERNETES_`, ending with `PORT`, or containing `_SERVICE_PORT`. Use application-defined variables such as `LC_APP_ROLE`.

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| K8sNamespaceRegex | string | No | Empty | Match the namespace name. |
| K8sPodRegex | string | No | Empty | Match the Pod name. |
| K8sContainerRegex | string | No | Empty | Match the Kubernetes container name. |
| IncludeK8sLabel | map[string]string | No | Empty | Include containers with matching Pod labels. |
| ExcludeK8sLabel | map[string]string | No | Empty | Exclude containers with matching Pod labels. |
| IncludeEnv | map[string]string | No | Empty | Include containers with matching environment variables. |
| ExcludeEnv | map[string]string | No | Empty | Exclude containers with matching environment variables. |
| IncludeContainerLabel | map[string]string | No | Empty | Include containers with matching container labels. |
| ExcludeContainerLabel | map[string]string | No | Empty | Exclude containers with matching container labels. |

## Examples

### Collect CPU profiles for a process

* Input

Install GCC and load the configuration below. Run the following commands in an empty test directory. Retain frame pointers and debug information to make call stacks easier to identify.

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

* Collection configuration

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

* Output

Only selected log fields are shown. The `labels` field contains a JSON string. After reading the event, parse this string as JSON to access the application name `__name__` and the thread name `thread`. Sample values and stacks vary by environment.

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
