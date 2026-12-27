# Container stdout and stderr

## Overview

`service_docker_stdout` reads container stdout and stderr and stores the log body in `content`. It can select containers by labels, environment variables or Kubernetes metadata, combine multiline logs such as stack traces and add container and host information.

Follow the [Kubernetes deployment guide](../../../installation/start-with-k8s.md) to mount the node log directory, `/proc` and the container runtime socket. If you print records to stdout for verification, restrict the targets to avoid collecting LoongCollector's own logs repeatedly.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.8.0 or later.

## Configuration parameters

### Basic settings

| Parameter | Type | Required | Description |
| ----------------- | ------- | ---- | -------------------------------------------------------------------------- |
| Type | string | Yes | Set to `service_docker_stdout`. |
| Stdout | bool | No | Collect stdout. Defaults to `true`. |
| Stderr | bool | No | Collect stderr. Defaults to `true`. |
| StartLogMaxOffset | int64 | No | Maximum number of bytes to read back from the end of the log file when a container is first discovered. Defaults to 131072. |
| UsePipelineEventTags | bool | No | Use `global.UsingOldContentTag` to determine where container fields are stored. Defaults to `false`. |
| FlushIntervalMs | int | No | The plugin refreshes container discovery results at startup, then checks for updates at this interval. The default is 3000 ms. |
| ReadIntervalMs | int | No | Log read interval. Defaults to 1000 milliseconds. |
| SaveCheckPointSec | int | No | Interval for saving the read position. Defaults to 60 seconds. |
| CloseUnChangedSec | int | No | Time to wait before closing the handle of an unchanged file. Defaults to 60 seconds. Minimum 10 seconds. |
| LogtailInDocker | bool | No | Read logs through host mounts inside the collector container. Defaults to `true`. |
| CollectContainersFlag | bool | No | Defaults to `false`. Go container self-monitoring uses this flag to record matches and requires `metric_container` to be initialized. Leave it disabled for normal collection. For native inputs, see [Container match snapshots](../inputs.md#usage). |

### Container filters

Put these settings directly under `service_docker_stdout`. Different filters must all match. Within a map, any one matching entry suffices. Exclusions take precedence. Names use regular expressions. Label and environment variable keys are matched by name. An empty value checks for the key's presence, a value starting with `^` is a regular expression and any other value must match literally.

[Container discovery](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/containercenter/container_center.go) filters out some environment variables, including names starting with `KUBERNETES_`, ending in `PORT` or containing `_SERVICE_PORT`. Use application-specific variables such as `LC_APP_ROLE`.

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| K8sNamespaceRegex | string | No | Match the namespace name. |
| K8sPodRegex | string | No | Match the Pod name. |
| K8sContainerRegex | string | No | Match the Kubernetes container name. |
| IncludeK8sLabel | map[string]string | No | Include containers with matching Pod labels. |
| ExcludeK8sLabel | map[string]string | No | Exclude containers with matching Pod labels. |
| IncludeEnv | map[string]string | No | Include containers with matching environment variables. |
| ExcludeEnv | map[string]string | No | Exclude containers with matching environment variables. |
| IncludeContainerLabel | map[string]string | No | Include containers with matching container labels. |
| ExcludeContainerLabel | map[string]string | No | Exclude containers with matching container labels. |

### Data processing settings

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| BeginLineRegex | string | No | Regular expression matching the first line of a record. By default it is empty and each line is a separate log. A new first line flushes the previously buffered record. |
| BeginLineCheckLength | int | No | Maximum prefix length in bytes to scan for the first line. Defaults to 10240. The prefix must include the entire match. |
| BeginLineTimeoutMs | int | No | Multiline log timeout. Defaults to 3000 milliseconds. |
| MaxLogSize | int | No | Maximum bytes per log. Defaults to 524288. Valid range is 1024 to 20971520. |
| ExternalK8sLabelTag | map[string]string | No | Map pod labels to output tag names, for example `app: k8s_label_app`. |
| ExternalEnvTag | map[string]string | No | Map container environment variables to output tag names, for example `LC_STAGE: stage`. Do not map credentials. |

### Environment variables for data processing

| Environment variables | Type | Required | Description |
| ---------------------- | ------ | ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `LOONG_ENV_TAGS` | string | No | <p>Adds tags from environment variables visible to the **collector container**. Separate variable names with `\|`.</p><p>For example, set this to `node_name\|node_ip`. If the collector pod exposes these variables, it can add tags such as `node_ip:172.16.0.1` and `node_name:worknode`.</p> |

## Container tags

With event group tags enabled, `service_docker_stdout` and `service_docker_stdout_raw` write the container name, IP, image and configured external tags to group tags. As with `input_container_stdio`, missing external values produce no tag. External mappings can overwrite container tags of the same name.

If you omit `UsePipelineEventTags` or set it to `false` in `service_docker_stdout` or `service_docker_stdout_raw`, the plugin writes legacy container fields such as `_container_name_` and `_image_name_` to the log body. With `UsePipelineEventTags: true`, omitting `global.UsingOldContentTag` or setting it to `false` puts them in group tags. Setting it to `true` puts them in the body.

## Default log fields

The table describes the default body format. Enabling group tags changes the location of container metadata. Kubernetes fields also depend on the metadata returned by the runtime.

| Field name | Description |
| ------------------- | ------------------------------------------ |
| \_time\_ | Log timestamp recorded by the container runtime, for example `2021-02-02T02:18:41.979147844Z`. |
| \_source\_ | Output stream, either `stdout` or `stderr`. |
| \_image\_name\_ | Image name |
| \_container\_name\_ | Container name |
| \_pod\_name\_ | Pod name |
| \_namespace\_ | Pod namespace |
| \_pod\_uid\_ | Unique pod identifier |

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

### Example 2. Filter by container label <a href="#h3-url-2" id="h3-url-2"></a>

Collect stdout from containers with the label `io.kubernetes.container.name=nginx` and without `io.kubernetes.pod.namespace=kube-system`.

1. For Docker, set `CONTAINER_ID` and run `docker inspect --format '{{json .Config.Labels}}' "$CONTAINER_ID"`. On containerd nodes, run `crictl inspect "$CONTAINER_ID"` and check `status.labels`. Container labels and pod labels are separate metadata.
2. Create a collection configuration.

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
