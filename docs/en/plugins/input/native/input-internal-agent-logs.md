# Local diagnostics (one-time)

## Overview

`input_internal_agent_logs_onetime` reads local runtime logs, text configurations, and status files and generates [LogEvent](../../../developer-guide/data-model-cpp.md) records. The paths depend on LoongCollector's runtime directories.

This must be the only input in each one-time collection configuration. Diagnostic tasks covering different time windows can run concurrently. Internally, the plugin uses multiple [input_static_file_onetime](input-static-file-onetime.md) inputs for runtime logs, configurations, and checkpoints and sets `INTERNAL_DATA_TYPE=__agent_log__` in the event group metadata.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.1.9 or later.

## Configuration parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `input_internal_agent_logs_onetime`. |
| Aliuid | string | No | Empty | Write the value to the `aliuid` event group tag. Omit if you do not need to search by this tag. |
| IPList | []string | No | Empty | Collect only when the local IP address (from the same source as the heartbeat IP) matches an entry exactly. An omitted or empty list disables filtering. If the address does not match, initialization succeeds but the plugin reads no files. |
| StartTime | int | No | / | Unix time in seconds. Time filtering applies when both this value and `EndTime` are positive and `StartTime < EndTime`. |
| EndTime | int | No | / | Unix time in seconds. Inclusive upper bound. Time filtering does not apply to configurations or checkpoints. |

Save the configuration in `conf/onetime_pipeline_config/local/` and set `global.ExcutionTimeout` in seconds, using this exact spelling. Set `global.ForceRerunWhenUpdate: true` to rerun the task when the configuration changes. Omit `FilePaths` and do not add `processors`.

Check the scope before distributing the configuration. `IPList` must be an array of strings. A type error triggers a warning and clears the list, so every host that receives the task may run it. Missing, incorrectly typed, nonpositive, or incorrectly ordered time bounds disable time filtering.

This plugin can read configurations and checkpoints containing credentials, application logs, and file paths. Enable it only in an authorized diagnostic environment. Restrict read access to the output files and remove them as appropriate after troubleshooting. The time filter applies only to runtime log lines.

## Collection scope

The plugin locates files in the actual log, configuration, and data directories. Some names and paths differ in [Logtail compatibility mode](../../../installation/logtail-mode.md). Missing files are skipped. See the [source code](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputInternalAgentLogs.cpp) for the full scope.

### Runtime logs with line-by-line parsing and optional time filtering

- C++ logs in `{log}/loongcollector.LOG*` or `{log}/ilogtail.LOG*`
- Go logs in `{log}/go_plugin.LOG*` or `{log}/logtail_plugin.LOG*`
- The plugin also reads uncompressed rotated files with the same name prefixes. It skips `.gz` files and reports their paths and modification times in a `SKIP_READ_LOG_ALARM` alarm.
- The plugin parses C++ and Go logs separately. It extracts `time`, `level`, `__FILE__`, `__THREAD__` for C++, and `function` for Go. It stores the remaining text in `content` and keeps the raw message if parsing fails.
- `microtime` is a Unix timestamp in microseconds. The time filter compares timestamps in seconds.

### Whole files including configurations, status files, and checkpoints

Status and configuration files include `app_info.json`, `inotify_watcher_dirs`, the main configuration, `docker_path_config.json`, `onetime_config_info.json`, `apsara_log_conf.json`, `plugin_logger.xml`, `user_defined_id`, `logger_initialization.log`, `self_metrics.log`, `backtrace.dat`, and the file pointed to by the `ALIYUN_LOG_STATIC_CONTAINER_INFO` environment variable, if present.

The plugin also scans the continuous collection, one-time collection, and instance configuration directories, along with JSON files in `config.d`, `user_config.d`, and `input_static_file` under the data directory.

The file checkpoint is `file_check_point`, or possibly `logtail_check_point` in compatibility mode. The diagnostic plugin looks for the default checkpoint for the active mode. If you changed its path, check the actual file separately. The files above are read in `whole_file` mode. Large files may be split across records. Collection excludes LevelDB checkpoints, send buffers, eBPF shared libraries, and Windows dump files.

The event group tag `artifact` identifies the source, for example `cpp_log`, `app_info`, `file_checkpoint`, or `pipeline_config`. Events for continuous and one-time collection configurations also contain a `pipeline_name` field set to the file name without its extension.

## Examples

The IP address and timestamps are placeholders. Replace `IPList` with the IP reported by the host, and set `StartTime` and `EndTime` to the Unix timestamps in seconds for the diagnostic window. A host whose IP is absent from the list produces no output.

First create the `self_monitor` directory and restrict access to trusted users. After the task runs, check the `self_monitor/agent_logs.log` file for the `artifact` tag and the time range of the runtime logs.

```yaml
enable: true
global:
  ExcutionTimeout: 3600
  ForceRerunWhenUpdate: true
inputs:
  - Type: input_internal_agent_logs_onetime
    IPList:
      - 10.0.1.11
      - 10.0.1.12
    StartTime: 1756032000
    EndTime: 1756035600
flushers:
  - Type: flusher_file
    FilePath: self_monitor/agent_logs.log
```
