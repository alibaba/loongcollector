# Text files

## Overview

`input_file` continuously reads text logs into the `content` field of each event. By default, it splits records at line breaks. Extract compressed archives to a separate directory before collection to avoid reading compressed bytes as text.

`FilePaths` accepts only one path. A single wildcard path can match multiple files. Use separate collection configurations for different paths and avoid overlapping matches.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `input_file`. |
| FilePaths | []string | Yes | None | **Only one path is allowed.** Specify it as a single-element array. Use `*` to match file names or a single directory level and `**` to match directories recursively. Use `**` at most once, immediately before the file name segment, as in `/var/log/app/**/*.log`. |
| MaxDirSearchDepth | int | No | 0 | Maximum directory depth to search with `**`, from 0 to 1000. Use a positive value to search subdirectories. |
| PreservedDirDepth | int | No | -1 | Keep directory watches up to this depth. Watches for deeper directories may expire after inactivity. A negative value disables depth-based expiration. |
| AllowingCollectingFilesInRootDir | bool | No | false | Allow collection of files directly under the root directory. Enabling this sets a process-wide switch. Prefer explicit application subdirectories. |
| MaxCheckpointDirSearchDepth | uint | No | 0 | Maximum directory search depth for locating a moved file during checkpoint recovery. |
| ExcludeFilePaths | []string | No | Empty | Exclude files by absolute path. Supports the `*` wildcard. |
| ExcludeFiles | []string | No | Empty | Exclude files by name. Supports the `*` wildcard. |
| ExcludeDirs | []string | No | Empty | Exclude directories by absolute path. Supports the `*` wildcard. |
| FileEncoding | string | No | utf8 | File encoding, either `utf8` or `gbk`. |
| TailSizeKB | uint | No | 1024 (Linux), 51200 (Windows) | Initial window to read back from the end of a file, in KiB, up to 104857600. For files created within the last 10 minutes, the default behavior uses the larger of the configured window and 20 MiB. If ReadDelaySkipThresholdBytes is positive, the plugin caps the 20 MiB value at that byte limit before comparing it with the configured window. For older files or files with no creation time, it uses the configured window. Files smaller than the window are read from the beginning. |
| UseAutoFixedTailSize | bool | No | false | Set to true to always use TailSizeKB for the initial position. If TailSizeKB is 0 and you want only newly appended data, set this option to true. Otherwise, the plugin may read back up to 20 MiB from new files. This option does not affect checkpoint recovery or cases that already read from the beginning. |
| Multiline | object | No | Empty | Multiline options. See Table 1. |
| EnableContainerDiscovery | bool | No | false | Enable container discovery. Deploy LoongCollector in a container with access to the container runtime and host files. Specify the path as it appears inside the target container. |
| ContainerFilters | object | No | Empty | Container filters. All specified filters must match. Applies only when `EnableContainerDiscovery` is `true`. See Table 2. |
| ExternalK8sLabelTag | map[string]string | No | Empty | Map Pod labels to event group tags. For example, `app: k8s_label_app` writes the value of label `app` to `k8s_label_app`. |
| ExternalEnvTag | map[string]string | No | Empty | Map environment variables from the target container to event group tags. For example, use `VERSION: env_version`. Avoid mapping secrets or other sensitive variables. |
| CollectingContainersMeta | bool | No | false | When container discovery is enabled, controls whether to record which containers match the pipeline. To emit snapshots, configure [`input_internal_config_container_info`](../inputs.md#usage) in a separate pipeline. |
| FileOffsetKey | string | No | Omitted | Name of the field that stores the starting byte offset of the log entry. Set it to `__default__` to use `__file_offset__`. To record the inode as well, configure `Tags.FileInodeTagKey` separately. |
| FlushTimeoutSecs | uint | No | 60 | If no new complete log line arrives within this interval, emit the current read buffer as **one record**. |
| EnableExactlyOnce | uint | No | 0 | Experimental concurrency setting for exactly-once delivery. Set to 0 to disable. The default upper limit is 512. Evaluate only with the corresponding SLS delivery pipeline. This option provides no deduplication guarantee for other destinations. |
| ReadDelayAlertThresholdBytes | uint | No | 209715200 | The default threshold is 200 MiB. After a successful read, the collector reports a delay if the unread byte count stays above the threshold for the alarm delay period (60 seconds by default). The alarm may include the first 256 bytes of the data just read. |
| ReadDelaySkipThresholdBytes | uint | No | 0 | 0 disables skipping. If the threshold is positive and the unread byte count after a read exceeds it, the collector immediately jumps to the end of the file and clears the read buffer. **Unprocessed data is lost.** Skipping triggers an immediate alarm that may include the first 256 bytes of the data just read. |
| CloseUnusedReaderIntervalSec | uint | No | 60 | Interval in seconds for closing idle file handles. The actual time can vary. |
| RotatorQueueSize | uint | No | 20 | Capacity of the file rotation queue. If files rotate frequently, check the read rate and file retention period as well. |
| TailingAllMatchedFiles | bool | No | false | Set to `true` to bypass normal checkpoint recovery and the file activity filter on first discovery. This may cause the plugin to reread older data. |
| AllowingIncludedByMultiConfigs | bool | No | false | Allow this pipeline to collect files already matched by other pipelines. |
| Tags | map[string]string | No | Empty | Each key is a tag setting and each value is the output tag name. An empty string removes the tag. Use `__default__` for the default name. For example, `K8sPodNameTagKey: pod` writes the Pod name to the `pod` tag. |

* Table 1 lists the multiline options.

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Mode | string | No | custom | `custom` combines lines using regular expressions, `JSON` detects JSON spanning multiple lines, and `whole_file` reads a file as a unit. Read buffer limits can split large files. |
| IgnoringUnmatchWarning | bool | No | false | Suppress multiline mismatch warnings. This does not affect how unmatched content is handled. |
| StartPattern | string | Conditional | Empty | Regular expression for the first line. In `custom` mode, specify at least one of `StartPattern` and `EndPattern`. |
| ContinuePattern | string | No | Empty | Regular expression for continuation lines. Pair it with either a start or an end pattern. The plugin ignores this option if it is the only pattern or if all three patterns are specified. |
| EndPattern | string | Conditional | Empty | Regular expression for the last line. Can be used with `StartPattern`. |
| FileWriteMode | string | No | append | Applies only to `whole_file` mode. Use `append` for appended data or `overwrite` for files that are truncated and rewritten in place. The latter reads from the beginning. |
| MaxWholeFileBytes | uint | No | 10485760 | Size limit in bytes when both `Mode: whole_file` and `FileWriteMode: overwrite` are set. Defaults to 10 MiB. The plugin skips the current read if the file exceeds the limit. This limit does not apply in `append` mode. |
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

* Table 3 lists the tag names configurable under `Tags`. Container tags are added only when container discovery is enabled.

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

### Collect files from a directory

Read logs from files matching `*.log` in `/home/test-log` and write the results to stdout.

* Input

```json
{"key1": 123456, "key2": "abcd"}
```

* Collection configuration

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

* Output

```json
{
    "message": "{\"key1\": 123456, \"key2\": \"abcd\"}"
}
```

With `Tags: true`, the [stdout flusher](../../flusher/extended/flusher-stdout.md) prints group tags on a separate `[Event]` line. Look there for `__path__`. The output on this page shows only relevant log fields. Run each example separately and avoid enabling pipelines with overlapping paths at the same time.

### Collect matching files recursively

Search up to 10 directory levels below `/home/test-log` for files matching `*.log` and write their logs to stdout.

* Collection configuration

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

### Collect files inside Kubernetes containers with LoongCollector deployed as a DaemonSet

In the `default` namespace, select Pods whose names start with `deploy` and that have the label `version: v1.0`. Exclude containers whose `ID` environment variable is `123`. Collect `/home/test-log/*.log` in the remaining containers and write the logs to stdout.

* Collection configuration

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

### Collect simple multiline logs

Split multiline logs in `/home/test-log/regMulti.log` using a start pattern, then extract fields and write the results to stdout.

* Input

```plain
[2022-07-07T10:43:27.360266763] [INFO] java.lang.Exception: exception happened
    at com.aliyun.sls.devops.logGenerator.type.RegexMultiLog.f2(RegexMultiLog.java:108)
    at java.base/java.lang.Thread.run(Thread.java:833)
```

* Collection configuration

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

* Output

```json
{
    "time": "2022-07-07T10:43:27.360266763",
    "level": "INFO",
    "msg": "java.lang.Exception: exception happened\n    at com.aliyun.sls.devops.logGenerator.type.RegexMultiLog.f2(RegexMultiLog.java:108)\n    at java.base/java.lang.Thread.run(Thread.java:833)"
}
```

### Collect complex multiline logs

Split multiline logs in `/home/test-log/regMulti.log` using start and end patterns, then extract fields and write the results to stdout.

* Input

```plain
[2022-07-07T10:43:27.360266763] [ERROR] java.lang.Exception: exception happened
[2022-07-07T10:43:27.360266763]    at com.aliyun.sls.devops.logGenerator.type.RegexMultiLog.f2(RegexMultiLog.java:108)
[2022-07-07T10:43:27.360266763]    at java.base/java.lang.Thread.run(Thread.java:833)
[2022-07-07T10:43:27.360266763]    ... 23 more
[2022-07-07T10:43:27.360266763] Some user custom log
[2022-07-07T10:43:27.360266763] Some user custom log
```

* Collection configuration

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

* Output

The first stack trace matches the start and end patterns. The remaining two lines do not match the start pattern, so the default policy emits them separately.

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
