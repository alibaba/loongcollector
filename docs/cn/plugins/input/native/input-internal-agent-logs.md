# 本机诊断日志（一次性）

## 简介

`input_internal_agent_logs_onetime` 读取本机运行日志、文本配置和状态文件，生成 [LogEvent](../../../developer-guide/data-model-cpp.md)。采集路径由 LoongCollector 的运行目录决定。

每份一次性采集配置只能包含这一个输入插件。不同时间窗口的诊断任务可以并行执行。插件内部通过多组 [input_static_file_onetime](input-static-file-onetime.md) 分别处理运行日志、配置和检查点，在事件组元数据中设置 `INTERNAL_DATA_TYPE=__agent_log__`。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.1.9 及以上

## 配置参数

| 参数 | 类型 | 是否必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 固定为 `input_internal_agent_logs_onetime`。 |
| Aliuid | string | 否 | 空 | 写入事件组标签 `aliuid`。无检索需求时可省略。 |
| IPList | []string | 否 | 空 | 本机 IP 精确匹配（与心跳 IP 同源）才采集。缺省或空表示不过滤。未命中时插件初始化成功，但不读取文件。 |
| StartTime | int | 否 | / | Unix 秒。与 `EndTime` 均为正数且 `StartTime < EndTime` 时启用时间过滤。 |
| EndTime | int | 否 | / | Unix 秒。闭区间上界。时间过滤不适用于配置和检查点文件。 |

将配置保存到 `conf/onetime_pipeline_config/local/`，设置 `global.ExcutionTimeout`（秒，沿用配置项拼写）。如果希望更新配置后重新执行，设置 `global.ForceRerunWhenUpdate: true`。无需填写 `FilePaths`，也不要添加 `processors`。

下发前请核对范围。`IPList` 必须是字符串数组。类型错误时插件会告警并清空列表，所有收到任务的主机都可能执行采集。时间参数缺失、类型错误、非正数或起止顺序错误时，插件不会启用时间过滤。

本插件可能读取含有凭证、业务日志和路径信息的配置文件及检查点。只在获授权的诊断环境中启用，限制结果文件的读取权限，并在排查结束后按需清理。时间过滤只作用于运行日志行。

## 采集范围

插件按实际的日志、配置和数据目录定位文件。在 [Logtail 兼容模式](../../../installation/logtail-mode.md) 下，部分文件名和路径不同。不存在的文件会被跳过。具体范围见[源代码](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputInternalAgentLogs.cpp)。

### 运行日志（按行解析 + 可选时间过滤）

- C++：`{log}/loongcollector.LOG*` 或 `{log}/ilogtail.LOG*`
- Go：`{log}/go_plugin.LOG*` 或 `{log}/logtail_plugin.LOG*`
- 文件名以前述日志名开头的未压缩轮转文件也会被采集。插件跳过 `.gz` 文件，并以 `SKIP_READ_LOG_ALARM` 报告文件路径和修改时间。
- C++ 和 Go 日志分别解析。插件提取 `time`、`level`、`__FILE__`、C++ 的 `__THREAD__` 和 Go 的 `function`，其余内容保存在 `content` 中。解析失败时保留原文。
- `microtime` 为 Unix 微秒时间戳。时间过滤按秒判断。

### 整文件（配置、状态文件和检查点）

插件读取的状态文件和配置文件包括 `app_info.json`、`inotify_watcher_dirs`、主配置、`docker_path_config.json`、`onetime_config_info.json`、`apsara_log_conf.json`、`plugin_logger.xml`、`user_defined_id`、`logger_initialization.log`、`self_metrics.log`、`backtrace.dat`，以及环境变量 `ALIYUN_LOG_STATIC_CONTAINER_INFO` 指向的文件（若存在）。

插件还会扫描持续采集、一次性采集和实例配置目录，以及 `config.d`、`user_config.d` 和数据目录下的 `input_static_file` 中的 JSON 文件。

文件检查点为 `file_check_point`，在兼容模式下可为 `logtail_check_point`。诊断插件按模式查找默认检查点。如果修改过检查点路径，请另行核对实际文件。以上文件按 `whole_file` 模式读取。大文件可能分段输出。采集范围不包含 LevelDB 检查点、发送缓存、eBPF 动态库和 Windows 转储文件。

事件组标签 `artifact` 标识来源，例如 `cpp_log`、`app_info`、`file_checkpoint` 或 `pipeline_config`。持续采集和一次性采集配置的事件还带有 `pipeline_name` 字段，其值为去掉扩展名的文件名。

## 样例

示例中的 IP 和时间戳是占位值。将 `IPList` 换成本机上报的 IP，并将 `StartTime` 和 `EndTime` 替换为排查时段的 Unix 秒时间戳。若本机未命中 IP 列表，不会产生输出。

先创建仅允许受信任用户访问的 `self_monitor` 目录。任务执行后，在 `self_monitor/agent_logs.log` 中核对 `artifact` 标签和运行日志的时间范围。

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
