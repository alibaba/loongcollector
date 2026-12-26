# Collection pipelines

A collection configuration defines how data flows from a source to a destination. The simplest pipeline has one input and one output. Add plugins to the same configuration to parse, filter, or batch events.

## Locations and configuration types

| Type | Purpose | Default local directory relative to the installation directory |
| --- | --- | --- |
| Continuous collection | Reads new data continuously and supports hot reload | `conf/continuous_pipeline_config/local/` |
| One-time collection | Runs once and stops when the task finishes or expires | `conf/onetime_pipeline_config/local/` |

Set `LOONG_CONF_DIR` to replace the `conf/` part of these paths. See [Logtail compatibility mode](../installation/logtail-mode.md) for legacy directories. Configure process-wide resource limits, credentials, and scan settings in `conf/instance_config/local/loongcollector_config.json`. See [System parameters](system-config.md).

## Format

Use one configuration per file with the extension `.yaml`, `.yml`, or `.json`. Field names are case-sensitive. Every plugin is an object with a required string field named `Type`. Use the names in the [plugin overview](../plugins/overview.md) and check event compatibility. Omit optional lists that you do not need.

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| enable | bool | No | true | Whether to enable this configuration. |
| global | object | No | Empty | The following global parameters apply only to this pipeline. |
| global.Priority | uint | No | 1 | Processing queue priority. 0 is highest and 2 is lowest. Values above 2 are treated as 2. |
| global.TopicType | string | No | none | Log topic type. Use `custom` for a fixed topic or `machine_group_topic` for the topic assigned to the machine group. File collection also supports `filepath` and `default`. |
| global.TopicFormat | string | Conditional | Empty | For `custom` and `machine_group_topic`, specify a nonempty topic string. The collector adds a topic only if the log group lacks `__topic__`. For `filepath`, specify a regular expression to extract the topic from the path. |
| global.InputIntervalMs | int | No | 1000 | Default interval in milliseconds for periodic Go inputs. The interval returned by the plugin's `Init` takes precedence. If it returns 0, the collector uses the plugin's `IntervalMs` if set, then this default. Use a positive interval. A value of 0 does not disable collection. Service inputs control their own read timing. |
| global.InputMaxFirstCollectDelayMs | int | No | 10000 | Maximum random delay before a periodic Go input starts, in milliseconds. The delay cannot exceed the collection interval. Set to 0 to skip the initial wait. |
| global.AggregatIntervalMs | int | No | 3000 | Flush interval in milliseconds used only if the Go aggregator's `Init` returns 0. Use a positive value and keep the spelling `AggregatIntervalMs`. |
| global.FlushIntervalMs | int | No | 3000 | Compatibility setting in milliseconds. The Go output stage sends aggregated data when it receives it from the queue. This setting does not start a periodic timer. |
| global.DefaultLogQueueSize | int | No | 1000 | Default Go input queue capacity. Use a nonnegative value. When a native input feeds a processing stage with no separate Go input, the default mixed mode fixes this queue's capacity at 10. |
| global.DefaultLogGroupQueueSize | int | No | 4 | Default Go output queue capacity in batches of event groups. Use a nonnegative value. The queue may grow temporarily to accommodate restored batches awaiting delivery. |
| global.EnableTimestampNanosecond | bool | No | false | Preserve nanosecond timestamps in processors and serializers that support them. |
| global.PipelineMetaTagKey | map[string]string | No | Empty | Map logical keys to new group tag names. An empty string removes a tag. Use `__default__` for the default name in Table 1. |
| global.AgentEnvMetaTagKey | map[string]string | No | Unset | Select environment variables from `LOONG_ENV_TAGS` and map them to group tag names. Omitting this setting keeps all listed variables. An empty mapping removes them all. |
| global.UsingOldContentTag | bool | No | false | Compatibility option for container output collected by Go. See below. |
| global.ExcutionTimeout | uint | Required for one-time tasks | None | Use the exact spelling `ExcutionTimeout`. The timeout is in seconds. Values outside 600 to 604800 are clamped to the nearest limit. Omit this field for continuous collection. |
| global.ForceRerunWhenUpdate | bool | No | false | Force a one-time task to run again after a configuration update. By default, the collector reuses the previous state if both the input and timeout are unchanged. Rerunning a task can produce duplicates. |
| inputs | object[] | Yes | None | At least one [input](../plugins/input/inputs.md). |
| processors | object[] | No | Empty | [Processors](../plugins/processor/processors.md) run in the order listed. |
| aggregators | object[] | No | Empty | For pipelines that deliver through Go. Omit this field or specify one [aggregator](../plugins/aggregator/aggregators.md). An empty array is invalid. |
| flushers | object[] | Yes | None | At least one [output](../plugins/flusher/flushers.md). |
| extensions | object[] | No | Empty | For pipelines that deliver through Go. Reference [extensions](../plugins/extension/extensions.md) as required by the plugins. |

Follow these rules when combining plugins.

1. Do not mix native and Go inputs in one configuration. Each of `input_file`, `input_container_stdio`, and `input_static_file_onetime` must be the only input in its configuration. Specify exactly one path in `FilePaths`. Singleton inputs also have [per-process limits](../plugins/input/inputs.md#usage).
2. Native inputs can feed native processors followed by Go processors. Go inputs support only Go processors. If you use `processor_spl`, use a native input and list only that plugin in `processors`.
3. If an input, processor, or output uses Go, the pipeline delivers through Go. You can use multiple Go outputs. The only native output allowed is a single `flusher_sls`. You cannot use `Match`.
4. In an all-native pipeline, configure [`Match` routing](../plugins/flusher/native/router.md) on individual outputs as needed. Omit `aggregators` and `extensions` entirely, including empty arrays.

During configuration parsing, the collector replaces `${NAME}` in strings with the process environment variable's value. Use `${NAME:default}` to supply a fallback for an undefined variable. An undefined variable without a fallback becomes an empty string. Use `$$` for a literal `$`. Substitution always returns a string. Enter numbers and booleans directly in fields of those types. Resolved configurations can appear in runtime logs. Environment variable substitution does not conceal secrets. Restrict access to configuration files and logs, and remove credentials from shared examples, tags, and log excerpts.

## File names and hot reload

The collector identifies a configuration by its file name without the last extension. Continuous, one-time, and remotely managed pipeline configurations share a namespace. Use distinct names. Avoid combinations such as `app.yaml` and `app.json` and the reserved names `region_config` and `readable_region_config`.

* **Update a configuration**. Validate the file outside the watched directories, then replace the target atomically on the same file system. The collector detects changes by file size or modification time. If the size stays the same, make sure the modification time changes.
* **Stop collection**. Move the file out of all watched directories or keep a valid configuration in place and set the boolean `enable: false`. Renaming `app.yaml` to `app.bak` can leave the old pipeline running. Keep backups with the same base name outside the watched directories. The [configuration watcher](https://github.com/alibaba/loongcollector/blob/main/core/config/watcher/PipelineConfigWatcher.cpp) records the name before checking the extension, even if it cannot load the backup.

LoongCollector scans the configuration directory periodically. The default `config_scan_interval` is 10 seconds. Parsing and plugin initialization take additional time. Check the [runtime logs](logging.md) for a successful reload and verify the output with a recognizable new record. One-time tasks also follow the [execution and rerun rules](../plugins/input/native/input-static-file-onetime.md).

## Example

The configuration below reads `/home/test-log/reg.log`. Append `2026-01-02 request completed` followed by a newline. The output on stdout should have `time` set to `2026-01-02` and `msg` set to `request completed`.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/reg.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2})\s+(.*)$'
    Keys:
      - time
      - msg
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

For more examples, see [example_config](../../../example_config/README.en.md) in the repository.

Table 1 lists the host tags supported by `PipelineMetaTagKey` in the open source edition.

| Setting | Added by default | Default tag name |
| --- | --- | --- |
| HOST_NAME | Yes | `__hostname__` |
| HOST_IP | Yes | `__host_ip__` |

### Compatibility for Go container output tags

`global.UsingOldContentTag` applies to `service_docker_stdout` and `service_docker_stdout_raw` when you explicitly set `UsePipelineEventTags: true`. The default is `false`, which stores container fields as event group tags, just as the native `input_container_stdio` does. Set it to `true` to write the fields into the log body. If the input omits `UsePipelineEventTags` or sets it to `false`, it always uses the original log body format.

### Go event pipeline

The Go plugin manager works with `PipelineGroupEvents`. C++ inputs enter the processing chain through the `PipelineEventGroup` protobuf message. Existing configurations can still specify `global.StructureType: v2`. Omit this key in new configurations and remove it from configurations that explicitly specify `v1`.

Without an explicit aggregator, a Go pipeline uses the default context aggregator. It batches events by source, metadata, and group tags, then flushes at capacity or on the flush interval. An explicitly configured aggregator takes precedence.

For SLS, C++ checks the size of the final log group against `max_send_log_group_size`. Oversized Go batches are split in order and retried. If a single event with its group tags still exceeds the limit, the collector drops that event, raises an alarm, and continues sending the others.

Collection, processing, aggregation, and delivery all use the event interfaces. The SLS protobuf format is used at the protocol encoding and decoding boundaries.
