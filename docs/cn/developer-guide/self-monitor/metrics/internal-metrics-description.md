# 自监控指标说明

## 指标类型

LoongCollector 按监控对象将指标分为六类。每类指标可以在 [input_internal_metrics](../../../plugins/input/native/input-internal-metrics.md) 中独立设置采集周期。

| 类别 | 监控对象 |
| --- | --- |
| `agent` | 进程的资源占用和配置数量。 |
| `runner` | 文件采集、处理和发送等运行模块。 |
| `pipeline` | 单条采集配置的吞吐量和处理耗时。 |
| `component` | 批处理器、压缩器、队列等内部组件。 |
| `plugin` | 单个输入、处理或输出插件实例。 |
| `plugin_source` | 插件管理的具体数据源，例如正在采集的文件。 |

## 指标格式

每条自监控记录可以携带多个指标。以下是原生 `flusher_file` 输出的部分字段。`__name__` 是指标类别，`__labels__` 标识监控对象，`__time__` 为 Unix 秒时间戳，`__value__` 是指标名到数值的映射。

```json
{
  "__labels__": {
    "component_name": "process_queue",
    "pipeline_name": "pipeline-demo",
    "queue_type": "bounded"
  },
  "__name__": "component",
  "__time__": 1780272000,
  "__value__": {
    "in_items_total": 100,
    "out_items_total": 98,
    "queue_size": 2,
    "valid_to_push_status": 1
  }
}
```

在同一统计周期内合并采样时，计数器累加，Gauge 保留最新值。请依据指标类型解读数据。例如 `monitor_file_total` 是当前监控的文件数，不能仅凭 `_total` 后缀将它视为累计计数器。实现见 [SelfMonitorMetricEvent](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_models/SelfMonitorMetricEvent.cpp)。

## 指标解释

以下列出常用字段。字段是否出现取决于平台、插件和运行状态。更多名称及其对应的 C++ 和 Go 常量见[自监控指标和告警字段对照表](../selfmonitor-cross-reference.md)。

### Agent 级指标

进程级指标可以帮助判断资源占用、重启和配置变更。

| 标签 | 含义 |
| --- | --- |
| `instance_id` | 当前采集器实例标识。 |
| `start_time` | 进程启动时间。 |
| `hostname` | 采集器所在主机的名称。 |
| `os` | 操作系统类型。 |
| `os_detail` | 操作系统详细信息。 |
| `version` | 采集器版本。 |
| `uuid` | 机器标识。 |

| 指标字段 | 含义 |
| --- | --- |
| `cpu` | CPU 使用量，以一个逻辑核为 1。 |
| `memory_used_mb` | 进程常驻内存，单位为 MiB。 |
| `go_routines_total` | Go 运行时的 goroutine 数量。 |
| `go_memory_used_mb` | Go 运行时上报的堆对象占用量，包含尚未回收的对象，单位为 MiB。 |
| `open_fd_total` | 已打开的文件描述符数量。 |
| `pipeline_config_total` | 采集配置数量。 |
| `instance_config_total` | 实例配置数量。 |
| `host_monitor_config_total` | 主机监控配置数量。 |

### Runner 级指标

例如 `file_server` 负责文件采集，`processor_runner` 负责调度处理，`flusher_runner` 负责调度发送。一个 Runner 可以包含多个线程。

| 标签 | 含义 |
| --- | --- |
| `runner_name` | 运行模块名称。 |
| `thread_no` | 线程编号。 |

| 指标字段 | 含义 |
| --- | --- |
| `in_events_total` | 统计周期内接收的事件数。 |
| `in_size_bytes` | 统计周期内的输入数据量，单位为字节。 |
| `last_run_time` | 上次执行任务的 Unix 秒时间戳。 |
| `total_delay_ms` | 累计调度延迟，单位为毫秒。 |

### 采集配置级指标

用 `pipeline_name` 选择单条[采集配置](../../../configuration/collection-config.md)。一个事件组可能包含多条事件。过滤、拆分或聚合都会影响各阶段的数量。

| 标签 | 含义 |
| --- | --- |
| `pipeline_name` | 采集配置名称。 |
| `project` | 关联的 SLS Project，未配置时可能为空。 |
| `logstore` | 关联的目标存储，未配置时可能为空。 |
| `region` | 关联的地域。 |

| 指标字段 | 含义 |
| --- | --- |
| `processor_in_events_total` | 进入处理阶段的事件数。 |
| `processor_in_event_groups_total` | 进入处理阶段的事件组数。 |
| `processor_in_size_bytes` | 进入处理阶段的数据量，单位为字节。 |
| `processor_total_process_time_ms` | 处理阶段的累计耗时，单位为毫秒。 |
| `flusher_in_events_total` | 进入发送阶段的事件数。 |
| `flusher_in_event_groups_total` | 进入发送阶段的事件组数。 |
| `flusher_in_size_bytes` | 进入发送阶段的数据量，单位为字节。 |
| `flusher_total_package_time_ms` | 发送阶段的累计打包耗时，单位为毫秒。 |
| `start_time` | 本次配置启动的 Unix 秒时间戳。 |

### Component 级指标

同一配置可以使用多个组件。表中的条目是相应组件处理的对象，例如队列项或批次。编码、组批和压缩都会改变条目数与字节数。

| 标签 | 含义 |
| --- | --- |
| `component_name` | 组件名称，例如 batcher、compressor、process_queue、router、sender_queue 或 serializer。 |
| `pipeline_name` | 所属的采集配置。 |
| `flusher_plugin_id` | 组件关联的输出插件 ID，仅适用于关联输出插件的组件。 |
| `queue_type` | 队列类型，例如 bounded 或 circular。 |

| 指标字段 | 含义 |
| --- | --- |
| `in_events_total` | 收到的事件数。 |
| `out_events_total` | 输出的事件数。 |
| `discarded_events_total` | 丢弃的事件数。 |
| `in_size_bytes` | 输入数据量，单位为字节。 |
| `out_size_bytes` | 输出数据量，单位为字节。 |
| `total_delay_ms` | 累计等待时间，单位为毫秒。 |
| `total_process_time_ms` | 累计处理耗时，单位为毫秒。 |
| `in_items_total` | 收到的条目数。 |
| `out_items_total` | 输出的条目数。 |
| `discarded_items_total` | 丢弃的条目数。 |
| `discarded_size_bytes` | 丢弃的数据量，单位为字节。 |
| `queue_size` | 队列中的条目数。 |
| `queue_size_bytes` | 队列中数据的大小，单位为字节。 |
| `valid_to_push_status` | 队列是否允许写入，1 表示允许，0 表示不允许。 |

### Plugin 级指标

用采集配置名称、插件类型和插件 ID 定位具体实例。插件接收事件的数量与远端确认写入的数量可能不同，请同时检查发送成功、重试和丢弃指标。

| 标签 | 含义 |
| --- | --- |
| `plugin_type` | 插件的注册名。 |
| `plugin_id` | 配置内的插件标识。配置更新后请重新核对。 |
| `pipeline_name` | 所属的采集配置。 |

| 指标字段 | 含义 |
| --- | --- |
| `in_events_total` | 收到的事件数。 |
| `out_events_total` | 输出的事件数。 |
| `discarded_events_total` | 丢弃的事件数。 |
| `in_size_bytes` | 输入数据量，单位为字节。 |
| `out_size_bytes` | 输出数据量，单位为字节。 |
| `total_delay_ms` | 累计等待时间，单位为毫秒。 |
| `total_process_time_ms` | 累计处理耗时，单位为毫秒。 |
| `in_event_groups_total` | 收到的事件组数。 |
| `out_event_groups_total` | 输出的事件组数。 |
| `monitor_file_total` | 当前监控的文件数，仅用于文件相关输入。 |

### PluginSource 级指标

文件采集可以按数据源查看文件大小与读取进度。请结合设备号和 inode 识别轮转后的文件。读取位置不代表下游已确认写入的位置。

| 标签 | 含义 |
| --- | --- |
| `file_dev` | 文件所在设备的编号。 |
| `file_inode` | 文件的 inode 编号。 |
| `file_name` | 采集文件的路径。 |
| `_namespace_` | Kubernetes 命名空间。 |
| `_pod_name_` | Pod 名称。 |
| `_pod_uid_` | Pod UID。 |
| `_container_name_` | 容器名。 |
| `_container_ip_` | 容器 IP 地址。 |
| `_image_name_` | 容器镜像名。 |

| 指标字段 | 含义 |
| --- | --- |
| `read_offset_bytes` | 当前读取偏移量，单位为字节。 |
| `size_bytes` | 当前文件大小，单位为字节。 |

容器标签仅在启用容器发现并获得相应信息时出现。表中列出默认名称。`FileTagOptions`、`ExternalK8sLabelTag` 和 `ExternalEnvTag` 可影响实际标签，详见[文件输入](../../../plugins/input/native/input-file.md)。

## 获取自监控指标

请参见[如何收集自监控指标](how-to-collect-internal-metrics.md)。

## 添加自监控指标

请参见[如何添加自监控指标](how-to-add-internal-metrics.md)。
