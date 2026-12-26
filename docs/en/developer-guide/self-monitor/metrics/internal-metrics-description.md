# Internal metric reference

## Metric categories

LoongCollector groups metrics into six categories by the object they monitor. Set the collection interval for each category independently in [input_internal_metrics](../../../plugins/input/native/input-internal-metrics.md).

| Type | Monitored object |
| --- | --- |
| `agent` | Process resource use and configuration counts. |
| `runner` | Runtime modules that collect files, process events, or schedule delivery. |
| `pipeline` | Throughput and processing time for an individual pipeline. |
| `component` | Internal components such as batchers, compressors, and queues. |
| `plugin` | One input, processor, or output plugin instance. |
| `plugin_source` | A specific source managed by a plugin, such as a file being read. |

## Metric format

Each internal monitoring record can carry multiple metrics. The following excerpt shows selected fields from the native `flusher_file` output. `__name__` is the category, `__labels__` identifies the monitored object, `__time__` is a Unix timestamp in seconds, and `__value__` maps metric names to values.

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

When samples are merged within a reporting interval, counters are added and gauges retain the latest value. Interpret each field by its type. For instance, `monitor_file_total` is the number of files currently monitored. The `_total` suffix alone does not identify a cumulative counter. See [SelfMonitorMetricEvent](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_models/SelfMonitorMetricEvent.cpp).

## Metric definitions

The following tables cover common fields. Availability depends on the platform, plugins, and runtime state. See the [internal metrics and alarm field reference](../selfmonitor-cross-reference.md) for additional names and their corresponding C++ and Go constants.

### Agent metrics

Process-level metrics help identify resource usage, restarts, and configuration changes.

| Tags | Meaning |
| --- | --- |
| `instance_id` | Current collector instance ID. |
| `start_time` | Process start time. |
| `hostname` | Name of the host running the collector. |
| `os` | Operating system type. |
| `os_detail` | Operating system details. |
| `version` | Collector version. |
| `uuid` | Machine identifier. |

| Metric field | Meaning |
| --- | --- |
| `cpu` | CPU usage in units of one logical core. |
| `memory_used_mb` | Resident memory of the process in MiB. |
| `go_routines_total` | Number of goroutines in the Go runtime. |
| `go_memory_used_mb` | Memory occupied by Go heap objects, including objects awaiting reclamation, in MiB. |
| `open_fd_total` | Number of open file descriptors. |
| `pipeline_config_total` | Number of collection configurations. |
| `instance_config_total` | Number of instance configurations. |
| `host_monitor_config_total` | Number of host monitoring configurations. |

### Runner metrics

For example, `file_server` collects files, `processor_runner` schedules processing, and `flusher_runner` schedules delivery. A runner may have several threads.

| Tags | Meaning |
| --- | --- |
| `runner_name` | Runtime module name. |
| `thread_no` | Thread number. |

| Metric field | Meaning |
| --- | --- |
| `in_events_total` | Events received during the reporting interval. |
| `in_size_bytes` | Input bytes during the reporting interval. |
| `last_run_time` | Unix timestamp of the last task execution in seconds. |
| `total_delay_ms` | Total scheduling delay in milliseconds. |

### Pipeline metrics

Use `pipeline_name` to select a [collection configuration](../../../configuration/collection-config.md). An event group can contain several events. Filtering, splitting, and aggregation can change counts between stages.

| Tags | Meaning |
| --- | --- |
| `pipeline_name` | Collection configuration name. |
| `project` | Associated SLS Project. May be empty if unset. |
| `logstore` | Destination store. May be empty if unset. |
| `region` | Associated region. |

| Metric field | Meaning |
| --- | --- |
| `processor_in_events_total` | Events entering the processing stage. |
| `processor_in_event_groups_total` | Event groups entering the processing stage. |
| `processor_in_size_bytes` | Bytes entering the processing stage. |
| `processor_total_process_time_ms` | Total time spent processing in milliseconds. |
| `flusher_in_events_total` | Events entering the delivery stage. |
| `flusher_in_event_groups_total` | Event groups entering the delivery stage. |
| `flusher_in_size_bytes` | Bytes entering the delivery stage. |
| `flusher_total_package_time_ms` | Total time spent packaging data for delivery in milliseconds. |
| `start_time` | Unix timestamp in seconds when this configuration started. |

### Component metrics

A pipeline can have several components. An item is a unit handled by the component, such as a queue entry or batch. Encoding, batching, and compression can change both the item count and the byte count.

| Tags | Meaning |
| --- | --- |
| `component_name` | Component name, such as batcher, compressor, process_queue, router, sender_queue, or serializer. |
| `pipeline_name` | Pipeline that owns this component. |
| `flusher_plugin_id` | Associated output plugin ID. Present only for components associated with an output. |
| `queue_type` | Queue type, such as bounded or circular. |

| Metric field | Meaning |
| --- | --- |
| `in_events_total` | Events received. |
| `out_events_total` | Events emitted. |
| `discarded_events_total` | Events discarded. |
| `in_size_bytes` | Input bytes. |
| `out_size_bytes` | Output bytes. |
| `total_delay_ms` | Total wait time in milliseconds. |
| `total_process_time_ms` | Total processing time in milliseconds. |
| `in_items_total` | Items received. |
| `out_items_total` | Items emitted. |
| `discarded_items_total` | Items discarded. |
| `discarded_size_bytes` | Bytes discarded. |
| `queue_size` | Items in the queue. |
| `queue_size_bytes` | Size of queued data in bytes. |
| `valid_to_push_status` | Whether the queue accepts writes. 1 means yes and 0 means no. |

### Plugin metrics

Identify an instance by pipeline name, plugin type, and plugin ID. The number of events the plugin receives can differ from the number acknowledged by the destination. Also check successful sends, retries, and drops.

| Tags | Meaning |
| --- | --- |
| `plugin_type` | Registered plugin name. |
| `plugin_id` | Plugin ID within the configuration. Check it again after an update. |
| `pipeline_name` | Pipeline that owns this component. |

| Metric field | Meaning |
| --- | --- |
| `in_events_total` | Events received. |
| `out_events_total` | Events emitted. |
| `discarded_events_total` | Events discarded. |
| `in_size_bytes` | Input bytes. |
| `out_size_bytes` | Output bytes. |
| `total_delay_ms` | Total wait time in milliseconds. |
| `total_process_time_ms` | Total processing time in milliseconds. |
| `in_event_groups_total` | Event groups received. |
| `out_event_groups_total` | Event groups emitted. |
| `monitor_file_total` | Number of files currently monitored. Applies only to file inputs. |

### Plugin source metrics

For file collection, check size and read progress per source. Identify rotated files by device number and inode. A read offset does not indicate how much data the destination has acknowledged.

| Tags | Meaning |
| --- | --- |
| `file_dev` | Device number of the file. |
| `file_inode` | File inode number. |
| `file_name` | Path of the file being collected. |
| `_namespace_` | Kubernetes namespace. |
| `_pod_name_` | Pod name. |
| `_pod_uid_` | Pod UID. |
| `_container_name_` | Container name. |
| `_container_ip_` | Container IP address. |
| `_image_name_` | Container image name. |

| Metric field | Meaning |
| --- | --- |
| `read_offset_bytes` | Current read offset in bytes. |
| `size_bytes` | Current file size in bytes. |

Container tags appear only when container discovery is enabled and the data is available. The table lists default names. `FileTagOptions`, `ExternalK8sLabelTag`, and `ExternalEnvTag` can change the tags. See the [file input](../../../plugins/input/native/input-file.md).

## Collect internal metrics

See [Collect internal metrics](how-to-collect-internal-metrics.md).

## Add internal metrics

See [Add internal metrics](how-to-add-internal-metrics.md).
