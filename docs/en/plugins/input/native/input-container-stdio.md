# Container stdout and stderr (native plugin)

## Overview

`input_container_stdio` collects logs from container stdout and stderr and stores the message body in `content`. It can filter by container metadata, combine multiple lines, or add tags.

This plugin requires container mode. Follow the [Kubernetes deployment guide](../../../installation/start-with-k8s.md) to mount the node's Pod log directory and `/proc` at their corresponding paths under `/logtail_host` and to mount the container runtime socket. Ensure the collector can discover the target containers and read their logs. When testing with a stdout flusher, match only test containers to prevent the collector from reading its own output in a loop.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | None | Set to `input_container_stdio`. |
| IgnoringStdout | bool | No | false | Ignore standard output (stdout). |
| IgnoringStderr | bool | No | false | Ignore standard error (stderr). |
| IgnoreParseWarning | bool | No | false | Suppress container log parsing warnings. |
| KeepingSourceWhenParseFail | bool | No | true | Keep the raw content if parsing fails. |
| FileEncoding | string | No | utf8 | File encoding, either `utf8` or `gbk`. |
| TailSizeKB | uint | No | 1024 (Linux) | Initial window to read back from the end of a file, in KiB. For files created within the last 10 minutes, the default behavior uses the larger of the configured window and 20 MiB. If ReadDelaySkipThresholdBytes is positive, the plugin caps the 20 MiB value at that byte limit before comparing it with the configured window. For older files or files with no creation time, it uses the configured window. Files smaller than the window are read from the beginning. |
| UseAutoFixedTailSize | bool | No | false | Set to true to always use TailSizeKB for the initial position. If TailSizeKB is 0 and you want only newly appended data, set this option to true. Otherwise, the plugin may read back up to 20 MiB from new files. This option does not affect checkpoint recovery or cases that already read from the beginning. |
| Multiline | object | No | Empty | Multiline options in Table 1. Select a single stream to avoid combining interleaved stdout and stderr lines into one record. |
| ContainerFilters | object | No | Empty | Container filters in Table 2. |
| ExternalK8sLabelTag | map[string]string | No | Empty | Map Pod labels to event group tags. For example, `app: k8s_label_app` writes the value of label `app` to `k8s_label_app`. |
| ExternalEnvTag | map[string]string | No | Empty | Map environment variables from the target container to event group tags. For example, use `VERSION: env_version`. Avoid mapping secrets or other sensitive variables. |
| CollectingContainersMeta | bool | No | false | Whether to record which containers match the pipeline. To emit snapshots, configure [`input_internal_config_container_info`](../inputs.md#usage) in a separate pipeline. |
| FileOffsetKey | string | No | Omitted | Name of the field that stores the starting byte offset of the log entry. Set it to `__default__` to use `__file_offset__`. To record the inode as well, configure `Tags.FileInodeTagKey` separately. |
| FlushTimeoutSecs | uint | No | 60 | If no new complete log line arrives within this interval, emit the current read buffer as **one record**. |
| ReadDelayAlertThresholdBytes | uint | No | 209715200 | The default threshold is 200 MiB. After a successful read, the collector reports a delay if the unread byte count stays above the threshold for the alarm delay period (60 seconds by default). The alarm may include the first 256 bytes of the data just read. |
| ReadDelaySkipThresholdBytes | uint | No | 0 | 0 disables skipping. If the threshold is positive and the unread byte count after a read exceeds it, the collector immediately jumps to the end of the file and clears the read buffer. **Unprocessed data is lost.** Skipping triggers an immediate alarm that may include the first 256 bytes of the data just read. |
| CloseUnusedReaderIntervalSec | uint | No | 60 | Interval in seconds for closing idle file handles. The actual time can vary. |
| RotatorQueueSize | uint | No | 20 | Capacity of the file rotation queue. If files rotate frequently, check the read rate and file retention period as well. |
| TailingAllMatchedFiles | bool | No | false | Set to `true` to bypass normal checkpoint recovery and the file activity filter on first discovery. This may cause the plugin to reread older data. |
| AllowingIncludedByMultiConfigs | bool | No | false | Allow this pipeline to collect container logs already matched by other pipelines. |
| Tags | map[string]string | No | Empty | Each key is a tag setting and each value is the output tag name. An empty string removes the tag. Use `__default__` for the default name. For example, `K8sPodNameTagKey: pod` writes the Pod name to the `pod` tag. |

* Table 1 lists the multiline options.

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Mode | string | No | custom | `custom` combines lines using regular expressions. `JSON` detects JSON spanning multiple lines. Container streams do not support whole-file mode. |
| IgnoringUnmatchWarning | bool | No | false | Suppress multiline mismatch warnings. This does not affect how unmatched content is handled. |
| StartPattern | string | Conditional | Empty | Regular expression for the first line. In `custom` mode, specify at least one of `StartPattern` and `EndPattern`. |
| ContinuePattern | string | No | Empty | Regular expression for continuation lines. Pair it with either a start or an end pattern. The plugin ignores this option if it is the only pattern or if all three patterns are specified. |
| EndPattern | string | Conditional | Empty | Regular expression for the last line. Can be used with `StartPattern`. |
| UnmatchedContentTreatment | string | No | single_line | `single_line` emits each unmatched line as a separate event. `discard` drops unmatched content. |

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

## Default log fields

Successfully parsed records include the following fields.

| Field name | Description |
| ------------------- | ------------------------------------------ |
| \_time\_ | Log timestamp recorded by the container runtime, for example `2021-02-02T02:18:41.979147844Z`. |
| \_source\_ | Output stream, either `stdout` or `stderr`. |

## Default tags

Use the following settings in `Tags`. Actual output depends on the metadata provided by the container runtime and on the flusher.

| Setting | Added by default | Default tag name |
| --- | --- | --- |
| FileInodeTagKey | No | `__inode__` |
| FilePathTagKey | Yes | `__path__` |
| K8sNamespaceTagKey | Yes | `_namespace_` |
| K8sPodNameTagKey | Yes | `_pod_name_` |
| K8sPodUidTagKey | Yes | `_pod_uid_` |
| ContainerNameTagKey | Yes | `_container_name_` |
| ContainerIpTagKey | Yes | `_container_ip_` |
| ContainerImageNameTagKey | Yes | `_image_name_` |

## Examples

Use the examples independently. Verify the target container's metadata first and load one configuration at a time in a test cluster. The output should include new logs from the target container with `_source_` matching the selected stream.

### Example 1. Filter containers by environment variable <a href="#h3-url-1" id="h3-url-1"></a>

Collect stdout from containers whose environment includes `LC_APP_ROLE=frontend` and excludes `LC_STAGE=testing`.

1. Check container environment variables on the target node. For Docker, set `CONTAINER_ID` and run the following command to display only the variables needed for filtering. Keep other environment variables and full inspection results private.

   ```bash
   docker inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "$CONTAINER_ID" |
     grep -E '^(LC_APP_ROLE|LC_STAGE)='
   ```

2. Create a collection configuration.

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

### Example 2. Filter by container label <a href="#h3-url-2" id="h3-url-2"></a>

Collect stdout from containers with the label `io.kubernetes.container.name=nginx` and without `io.kubernetes.pod.namespace=kube-system`.

1. For Docker, set `CONTAINER_ID` and run `docker inspect --format '{{json .Config.Labels}}' "$CONTAINER_ID"`. On containerd nodes, run `crictl inspect "$CONTAINER_ID"` and check `status.labels`. Container labels and pod labels are separate metadata.
2. Create a collection configuration.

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

### Example 3. Filter by namespace, pod name and container name <a href="#h3-url-3" id="h3-url-3"></a>

Collect stdout from `nginx` containers in pods whose names start with `nginx-` in the `default` namespace.

1. Check the pod details.

List labels with `kubectl get pods -n default --show-labels`. Set `POD` to the target pod name and run `kubectl describe pod -n default "$POD"`.

```plain
Name:         nginx-76d49876c7-r892w
Namespace:    default
...
Containers:
  nginx:
    Container ID:...
```

2. Create a collection configuration.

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

### Example 4. Filter by pod label <a href="#h3-url-4" id="h3-url-4"></a>

Collect stdout from pods labeled `app=nginx`, excluding pods whose `env` label starts with `test`.

1. Check the pod details.

```plain
Name:         nginx-76d49876c7-r892w
Namespace:    default
...
Labels:       app=nginx
              ...
```

2. Create a collection configuration.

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

### Example 5. Collect multiline logs <a href="#title-asn-vuf-17z" id="title-asn-vuf-17z"></a>

Collect only stderr from test pods labeled `app=demo-java` and combine each Java stack trace into one log. Replace the `app` value with your test application's label.

1. Check that the first line starts with a date and subsequent stack frames have no date.

```plain
2021-02-03 14:18:41.969 ERROR [spring-cloud-monitor] [nio-8080-exec-4] c.g.s.web.controller.DemoController : java.lang.NullPointerException
at org.apache.catalina.core.ApplicationFilterChain.internalDoFilter(ApplicationFilterChain.java:193)
at org.apache.catalina.core.ApplicationFilterChain.doFilter(ApplicationFilterChain.java:166)
...
```

Use the date at the start of each record to distinguish the two logs.

2. Create a collection configuration.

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
