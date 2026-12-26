# Internal metrics and alarm field reference

The tables map [C++ metric constants](https://github.com/alibaba/loongcollector/tree/main/core/monitor/metric_constants), [categories](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_models/MetricRecord.cpp), [alarm enums](https://github.com/alibaba/loongcollector/blob/main/core/monitor/AlarmManager.h), and [Go self-monitoring constants](https://github.com/alibaba/loongcollector/tree/main/pkg/selfmonitor). Names are case-sensitive. Whether a given version or plugin emits a field depends on the environment, enabled plugins, and collection rules.

> When changing constants, check the field values, these tables, protocol conversions, and related unit tests together. See [Collect internal metrics](metrics/how-to-collect-internal-metrics.md) for examples.

---

## 1. Metric categories

| C++ category constant | `__name__` value | Meaning | C++ metric definitions | Go metric definitions |
| --- | --- | --- | --- | --- |
| `METRIC_CATEGORY_AGENT` | `agent` | Process state, including CPU, memory, and file descriptors | `AgentMetrics.cpp` | `metrics_constants_agent.go` |
| `METRIC_CATEGORY_PIPELINE` | `pipeline` | Throughput and processing status of one pipeline | `PipelineMetrics.cpp` | `metrics_constants_pipeline.go` |
| `METRIC_CATEGORY_PLUGIN` | `plugin` | Status of a single plugin instance | `PluginMetrics.cpp` | `metrics_constants_plugin.go` |
| `METRIC_CATEGORY_PLUGIN_SOURCE` | `plugin_source` | Size, read offset, and other details of one source | `PluginMetrics.cpp` | `metrics_constants_plugin.go` |
| `METRIC_CATEGORY_COMPONENT` | `component` | Status of queues, batchers, and other internal components | `ComponentMetrics.cpp` | — |
| `METRIC_CATEGORY_RUNNER` | `runner` | Status of runtime modules such as file collection and delivery | `RunnerMetrics.cpp` | `metrics_constants_runner.go` |

`METRIC_CATEGORY_UNKNOWN` has the string value `unknown` for unrecognized categories. The `input_internal_metrics` input provides collection rules for the six categories above.

---

## 2. Label reference

### 2.1 Common labels

| C++ constant | Go constant | String value | Meaning | Applies to |
|----------|---------|----------|------|----------|
| `METRIC_LABEL_KEY_PROJECT` | `MetricLabelKeyProject` | `project` | SLS Project name | agent, plugin |
| `METRIC_LABEL_KEY_PIPELINE_NAME` | `MetricLabelKeyPipelineName` | `pipeline_name` | Collection pipeline name | pipeline, plugin, component |
| `METRIC_LABEL_KEY_LOGSTORE` | `MetricLabelKeyLogstore` | `logstore` | SLS Logstore name | pipeline, plugin |
| `METRIC_LABEL_KEY_REGION` | — | `region` | SLS region | pipeline |

### 2.2 Agent labels

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_LABEL_KEY_INSTANCE_ID` | — | `instance_id` | Unique agent instance ID |
| `METRIC_LABEL_KEY_START_TIME` | — | `start_time` | Agent start time |
| `METRIC_LABEL_KEY_HOSTNAME` | — | `hostname` | Hostname |
| `METRIC_LABEL_KEY_OS` | — | `os` | Operating system name |
| `METRIC_LABEL_KEY_OS_DETAIL` | — | `os_detail` | Operating system details such as version and kernel |
| `METRIC_LABEL_KEY_VERSION` | — | `version` | Agent version |
| `METRIC_LABEL_KEY_UUID` | — | `uuid` | Agent UUID |
| `METRIC_LABEL_KEY_USER_DEFINED_ID` | — | `user_defined_id` | User-defined agent ID |
| `METRIC_LABEL_KEY_ALIUIDS` | — | `aliuids` | List of associated Alibaba Cloud account UIDs |
| `METRIC_LABEL_KEY_ECS_INSTANCE_ID` | — | `ecs_instance_id` | ECS instance ID |
| `METRIC_LABEL_KEY_ECS_REGION_ID` | — | `ecs_region_id` | ECS region ID |
| `METRIC_LABEL_KEY_ECS_USER_ID` | — | `ecs_user_id` | User ID of the ECS owner |
| `METRIC_LABEL_KEY_HOST_ID` | — | `host_id` | Host ID |

### 2.3 Plugin labels

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_LABEL_KEY_PLUGIN_TYPE` | `MetricLabelKeyPluginType` | `plugin_type` | Plugin type name, such as `input_file` |
| `METRIC_LABEL_KEY_PLUGIN_ID` | `MetricLabelKeyPluginID` | `plugin_id` | Plugin instance ID |
| — | `MetricLabelKeyMetricCategory` | `metric_category` | Metric category, such as pipeline, plugin, plugin_source, or runner |

### 2.4 Plugin source labels for file collection

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_LABEL_KEY_FILE_DEV` | `MetricLabelKeyFileDev` | `file_dev` | Device number of the collected file |
| `METRIC_LABEL_KEY_FILE_INODE` | `MetricLabelKeyFileInode` | `file_inode` | Inode number of the collected file |
| `METRIC_LABEL_KEY_FILE_NAME` | `MetricLabelKeyFileName` | `file_name` | Collected file name |

Container and Kubernetes labels have no separate `METRIC_LABEL_KEY_*` constants. Their runtime keys are the log tag names selected by `FileTagOptions::GetFileTagKeyName`. The `DEFAULT_LOG_TAG_*` defaults are `_namespace_`, `_pod_name_`, `_pod_uid_`, `_container_name_`, `_container_ip_`, and `_image_name_`. Tags mapped through `ExternalK8sLabelTag` and `ExternalEnvTag` also use their log tag names directly.

### 2.5 Prometheus labels

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_LABEL_KEY_JOB` | — | `job` | Prometheus scrape job name |
| `METRIC_LABEL_KEY_POD_NAME` | — | `pod_name` | Kubernetes Pod name |
| `METRIC_LABEL_KEY_SERVICE_HOST` | — | `service_host` | Prometheus scrape target host |
| `METRIC_LABEL_KEY_SERVICE_PORT` | — | `service_port` | Prometheus scrape target port |
| `METRIC_LABEL_KEY_STATUS` | — | `status` | Scrape result |
| `METRIC_LABEL_KEY_INSTANCE` | — | `instance` | Prometheus instance ID |

### 2.6 eBPF labels

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_LABEL_KEY_RECV_EVENT_STAGE` | — | `recv_event_stage` | Stage at which the pipeline received an eBPF event |
| `METRIC_LABEL_KEY_EVENT_TYPE` | — | `event_type` | eBPF event type |
| `METRIC_LABEL_KEY_PARSER_PROTOCOL` | — | `parser_protocol` | Protocol used by the parser |
| `METRIC_LABEL_KEY_PARSE_STATUS` | — | `parser_status` | Protocol parsing status |
| `METRIC_LABEL_KEY_EVENT_SOURCE` | — | `event_source` | Event source |
| `METRIC_LABEL_KEY_META_TYPE` | — | `meta_type` | Metadata enrichment type |
| `METRIC_LABEL_KEY_RECORD_TYPE` | — | `record_type` | Record type at the application or network layer. AgentSight uses this label to distinguish raw HTTP and GenAI streams.|

### 2.7 Component labels

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_LABEL_KEY_COMPONENT_NAME` | — | `component_name` | Pipeline component name |
| `METRIC_LABEL_KEY_FLUSHER_PLUGIN_ID` | — | `flusher_plugin_id` | Associated flusher plugin ID |
| `METRIC_LABEL_KEY_QUEUE_TYPE` | — | `queue_type` | Queue type |
| `METRIC_LABEL_KEY_TARGET` | — | `target` | Destination address |
| `METRIC_LABEL_KEY_EXACTLY_ONCE_ENABLED` | — | `exactly_once_enabled` | Whether exactly-once delivery is enabled |
| `METRIC_LABEL_KEY_GROUP_BATCH_ENABLED` | — | `group_batch_enabled` | Whether group batching is enabled |
| `METRIC_LABEL_KEY_SERVICE_ADDRESS` | — | `service_address` | Service address, such as the HTTP sink endpoint |

### 2.8 Runner labels

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_LABEL_KEY_RUNNER_NAME` | `MetricLabelKeyRunnerName` | `runner_name` | Runner name |
| `METRIC_LABEL_KEY_THREAD_NO` | — | `thread_no` | Thread number |
| — | `MetricLabelKeyClusterID` | `cluster_id` | Kubernetes cluster ID |

---

## 3. Label value reference

### 3.1 Component Name

| C++ constant | String value | Meaning |
|----------|----------|------|
| `METRIC_LABEL_VALUE_COMPONENT_NAME_BATCHER` | `batcher` | Event batcher |
| `METRIC_LABEL_VALUE_COMPONENT_NAME_COMPRESSOR` | `compressor` | Data compressor |
| `METRIC_LABEL_VALUE_COMPONENT_NAME_PROCESS_QUEUE` | `process_queue` | Processing queue |
| `METRIC_LABEL_VALUE_COMPONENT_NAME_ROUTER` | `router` | Event router |
| `METRIC_LABEL_VALUE_COMPONENT_NAME_SENDER_QUEUE` | `sender_queue` | Send queue |
| `METRIC_LABEL_VALUE_COMPONENT_NAME_SERIALIZER` | `serializer` | Data serializer |

### 3.2 Runner Name

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_LABEL_VALUE_RUNNER_NAME_FILE_SERVER` | — | `file_server` | File collection service for discovery and reading |
| `METRIC_LABEL_VALUE_RUNNER_NAME_FLUSHER` | — | `flusher_runner` | Delivery runner |
| `METRIC_LABEL_VALUE_RUNNER_NAME_HTTP_SINK` | — | `http_sink` | HTTP Sink Runner |
| `METRIC_LABEL_VALUE_RUNNER_NAME_PROCESSOR` | — | `processor_runner` | Processing runner |
| `METRIC_LABEL_VALUE_RUNNER_NAME_PROMETHEUS` | — | `prometheus_runner` | Prometheus scrape runner |
| `METRIC_LABEL_VALUE_RUNNER_NAME_EBPF_SERVER` | — | `ebpf_runner` | eBPF collection runner |
| `METRIC_LABEL_VALUE_RUNNER_NAME_K8S_METADATA` | — | `k8s_metadata_runner` | Kubernetes metadata enrichment runner |
| `METRIC_LABEL_VALUE_RUNNER_NAME_STATIC_FILE_SERVER` | — | `static_file_server` | Static file collection service |
| — | `MetricLabelValueRunnerNameK8sMeta` | `k8s_meta` | Kubernetes resource metadata runner |

### 3.3 Metric Category

| Go constant | String value | Meaning |
|---------|----------|------|
| `MetricLabelValueMetricCategoryPipeline` | `pipeline` | Pipeline metric |
| `MetricLabelValueMetricCategoryPluginSource` | `plugin_source` | Source metric |
| `MetricLabelValueMetricCategoryPlugin` | `plugin` | Plugin metric |
| `MetricLabelValueMetricCategoryRunner` | `runner` | Runner metric |

### 3.4 eBPF Label Values

| C++ constant | String value | Meaning |
|----------|----------|------|
| `METRIC_LABEL_VALUE_RECV_EVENT_STAGE_POLL_KERNEL` | `poll_kernel` | Polling events from the kernel |
| `METRIC_LABEL_VALUE_RECV_EVENT_STAGE_AFTER_PERF_WORKER` | `after_perf_worker` | After perf worker processing |
| `METRIC_LABEL_VALUE_RECV_EVENT_STAGE_REPORT_TO_LC` | `report_to_lc` | Reporting to LoongCollector |
| `METRIC_LABEL_VALUE_EVENT_SOURCE_EBPF` | `ebpf` | Events from the eBPF subsystem |
| `METRIC_LABEL_VALUE_RECORD_TYPE_APP` | `app` | Application-layer record |
| `METRIC_LABEL_VALUE_RECORD_TYPE_NET` | `net` | Network-layer record |
| `METRIC_LABEL_VALUE_RECORD_TYPE_RAW_HTTP` | `raw_http` | Raw AgentSight HTTP event (`RawHttpsFallback`)|
| `METRIC_LABEL_VALUE_RECORD_TYPE_GEN_AI` | `gen_ai` | AgentSight GenAI semantic event |
| `METRIC_LABEL_VALUE_EVENT_TYPE_CONN_STATS` | `conn_stats` | Connection statistics event |
| `METRIC_LABEL_VALUE_EVENT_TYPE_DATA_EVENT` | `data_event` | Data event |
| `METRIC_LABEL_VALUE_EVENT_TYPE_CTRL_EVENT` | `ctrl_event` | Control event |
| `METRIC_LABEL_VALUE_EVENT_TYPE_LOG` | `log` | Log event |
| `METRIC_LABEL_VALUE_EVENT_TYPE_METRIC` | `metric` | Metric event |
| `METRIC_LABEL_VALUE_EVENT_TYPE_TRACE` | `trace` | Trace event |
| `METRIC_LABEL_VALUE_PARSER_PROTOCOL_HTTP` | `http` | HTTP parsing |
| `METRIC_LABEL_VALUE_PARSE_STATUS_SUCCESS` | `success` | Parsing succeeded |
| `METRIC_LABEL_VALUE_PARSE_STATUS_FAILED` | `failed` | Parsing failed |
| `METRIC_LABEL_VALUE_PLUGIN_TYPE_NETWORK_OBSERVER` | `network_observer` | Network observability plugin |
| `METRIC_LABEL_VALUE_PLUGIN_TYPE_NETWORK_SECURITY` | `network_security` | Network security plugin |
| `METRIC_LABEL_VALUE_PLUGIN_TYPE_FILE_OBSERVER` | `file_observer` | File observability plugin |
| `METRIC_LABEL_VALUE_PLUGIN_TYPE_FILE_SECURITY` | `file_security` | File security plugin |
| `METRIC_LABEL_VALUE_PLUGIN_TYPE_PROCESS_OBSERVER` | `process_observer` | Process observability plugin |
| `METRIC_LABEL_VALUE_PLUGIN_TYPE_PROCESS_SECURITY` | `process_security` | Process security plugin |
| `METRIC_LABEL_VALUE_META_TYPE_NET` | `net` | Network-layer metadata |
| `METRIC_LABEL_VALUE_META_TYPE_L7` | `l7` | Application protocol (L7) metadata |
| `METRIC_LABEL_VALUE_META_TYPE_K8S_SELF` | `k8s_self` | Kubernetes metadata for the local Pod |
| `METRIC_LABEL_VALUE_META_TYPE_K8S_PEER` | `k8s_peer` | Kubernetes metadata for the peer Pod |

---

## 4. Metric reference

### 4.1 Metrics shared across categories

The plugin, component, and runner categories use the same string values for these metrics by referencing `MetricCommonConstants`.

| Base C++ constant | String value | Meaning | Plugin alias | Component alias | Runner alias |
|-------------|----------|------|-------------|----------------|-------------|
| `METRIC_IN_EVENTS_TOTAL` | `in_events_total` | Total events received | `METRIC_PLUGIN_IN_EVENTS_TOTAL` | `METRIC_COMPONENT_IN_EVENTS_TOTAL` | `METRIC_RUNNER_IN_EVENTS_TOTAL` |
| `METRIC_IN_EVENT_GROUPS_TOTAL` | `in_event_groups_total` | Total event groups received | `METRIC_PLUGIN_IN_EVENT_GROUPS_TOTAL` | — | `METRIC_RUNNER_IN_EVENT_GROUPS_TOTAL` |
| `METRIC_IN_SIZE_BYTES` | `in_size_bytes` | Total bytes received | `METRIC_PLUGIN_IN_SIZE_BYTES` | `METRIC_COMPONENT_IN_SIZE_BYTES` | `METRIC_RUNNER_IN_SIZE_BYTES` |
| `METRIC_IN_ITEMS_TOTAL` | `in_items_total` | Total items received | — | `METRIC_COMPONENT_IN_ITEMS_TOTAL` | `METRIC_RUNNER_IN_ITEMS_TOTAL` |
| `METRIC_OUT_EVENTS_TOTAL` | `out_events_total` | Total events emitted | `METRIC_PLUGIN_OUT_EVENTS_TOTAL` | `METRIC_COMPONENT_OUT_EVENTS_TOTAL` | — |
| `METRIC_OUT_EVENT_GROUPS_TOTAL` | `out_event_groups_total` | Total event groups emitted | `METRIC_PLUGIN_OUT_EVENT_GROUPS_TOTAL` | — | — |
| `METRIC_OUT_SIZE_BYTES` | `out_size_bytes` | Total bytes emitted | `METRIC_PLUGIN_OUT_SIZE_BYTES` | `METRIC_COMPONENT_OUT_SIZE_BYTES` | `METRIC_RUNNER_OUT_SIZE_BYTES` |
| `METRIC_OUT_ITEMS_TOTAL` | `out_items_total` | Total items emitted | — | `METRIC_COMPONENT_OUT_ITEMS_TOTAL` | `METRIC_RUNNER_OUT_ITEMS_TOTAL` |
| `METRIC_TOTAL_DELAY_MS` | `total_delay_ms` | Total delay in milliseconds | `METRIC_PLUGIN_TOTAL_DELAY_MS` | `METRIC_COMPONENT_TOTAL_DELAY_MS` | `METRIC_RUNNER_TOTAL_DELAY_MS` |
| `METRIC_TOTAL_PROCESS_TIME_MS` | `total_process_time_ms` | Total processing time in milliseconds | `METRIC_PLUGIN_TOTAL_PROCESS_TIME_MS` | `METRIC_COMPONENT_TOTAL_PROCESS_TIME_MS` | — |
| `METRIC_DISCARDED_EVENTS_TOTAL` | `discarded_events_total` | Total events discarded | `METRIC_PLUGIN_DISCARDED_EVENTS_TOTAL` | — | — |
| `METRIC_DISCARDED_ITEMS_TOTAL` | `discarded_items_total` | Total items discarded | — | `METRIC_COMPONENT_DISCARDED_ITEMS_TOTAL` | — |
| `METRIC_DISCARDED_SIZE_BYTES` | `discarded_size_bytes` | Total bytes discarded | — | `METRIC_COMPONENT_DISCARDED_SIZE_BYTES` | — |

### 4.2 Agent metrics

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_AGENT_CPU` | — | `cpu` | Agent process CPU usage |
| `METRIC_AGENT_MEMORY` | — | `memory_used_mb` | Agent process resident memory in MiB |
| `METRIC_AGENT_MEMORY_GO` | `MetricAgentMemoryGo` | `go_memory_used_mb` | Memory occupied by Go heap objects in MiB |
| `METRIC_AGENT_GO_ROUTINES_TOTAL` | `MetricAgentGoRoutinesTotal` | `go_routines_total` | Goroutine count |
| `METRIC_AGENT_OPEN_FD_TOTAL` | — | `open_fd_total` | Open file descriptors |
| `METRIC_AGENT_PIPELINE_CONFIG_TOTAL` | — | `pipeline_config_total` | Loaded pipeline configurations |
| `METRIC_AGENT_INSTANCE_CONFIG_TOTAL` | — | `instance_config_total` | Loaded instance configurations |
| `METRIC_AGENT_HOST_MONITOR_TOTAL` | — | `host_monitor_config_total` | Loaded host monitoring configurations |

### 4.3 Pipeline metrics

The stage that receives input data counts processor ingress. Native file inputs count raw blocks before splitting lines. Flusher ingress is counted once per batch before dispatch to the outputs. Go counters are merged with C++ metrics that have the same pipeline labels.

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PIPELINE_PROCESSORS_IN_EVENTS_TOTAL` | `MetricPipelineProcessorInEventsTotal` | `processor_in_events_total` | Events entering the processor stage |
| `METRIC_PIPELINE_PROCESSORS_IN_EVENT_GROUPS_TOTAL` | `MetricPipelineProcessorInEventGroupsTotal` | `processor_in_event_groups_total` | Event groups entering the processor stage |
| `METRIC_PIPELINE_PROCESSORS_IN_SIZE_BYTES` | `MetricPipelineProcessorInSizeBytes` | `processor_in_size_bytes` | Bytes entering the processor stage |
| `METRIC_PIPELINE_PROCESSORS_TOTAL_PROCESS_TIME_MS` | — | `processor_total_process_time_ms` | Total processing time in milliseconds |
| `METRIC_PIPELINE_FLUSHERS_IN_EVENTS_TOTAL` | `MetricPipelineFlusherInEventsTotal` | `flusher_in_events_total` | Events entering the flusher stage |
| `METRIC_PIPELINE_FLUSHERS_IN_EVENT_GROUPS_TOTAL` | `MetricPipelineFlusherInEventGroupsTotal` | `flusher_in_event_groups_total` | Event groups entering the flusher stage |
| `METRIC_PIPELINE_FLUSHERS_IN_SIZE_BYTES` | `MetricPipelineFlusherInSizeBytes` | `flusher_in_size_bytes` | Bytes entering the flusher stage |
| `METRIC_PIPELINE_FLUSHERS_TOTAL_PACKAGE_TIME_MS` | — | `flusher_total_package_time_ms` | Total packaging time in the flusher stage in milliseconds |
| `METRIC_PIPELINE_START_TIME` | — | `start_time` | Pipeline start time |

### 4.4 Common plugin metrics

#### All plugins

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_IN_EVENTS_TOTAL` | `MetricPluginInEventsTotal` | `in_events_total` | Events received by the plugin |
| `METRIC_PLUGIN_IN_EVENT_GROUPS_TOTAL` | `MetricPluginInEventGroupsTotal` | `in_event_groups_total` | Event groups received by the plugin |
| `METRIC_PLUGIN_IN_SIZE_BYTES` | `MetricPluginInSizeBytes` | `in_size_bytes` | Bytes received by the plugin |
| `METRIC_PLUGIN_OUT_EVENTS_TOTAL` | `MetricPluginOutEventsTotal` | `out_events_total` | Events emitted by the plugin |
| `METRIC_PLUGIN_OUT_EVENT_GROUPS_TOTAL` | `MetricPluginOutEventGroupsTotal` | `out_event_groups_total` | Event groups emitted by the plugin |
| `METRIC_PLUGIN_OUT_SIZE_BYTES` | `MetricPluginOutSizeBytes` | `out_size_bytes` | Bytes emitted by the plugin |
| `METRIC_PLUGIN_TOTAL_DELAY_MS` | `MetricPluginTotalDelayMs` | `total_delay_ms` | Total plugin delay in milliseconds |
| `METRIC_PLUGIN_TOTAL_PROCESS_TIME_MS` | `MetricPluginTotalProcessTimeMs` | `total_process_time_ms` | Total plugin processing time in milliseconds |

#### Common processor metrics

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_DISCARDED_EVENTS_TOTAL` | `MetricPluginDiscardedEventsTotal` | `discarded_events_total` | Events discarded by the processor |
| `METRIC_PLUGIN_OUT_FAILED_EVENTS_TOTAL` | `MetricPluginOutFailedEventsTotal` | `out_failed_events_total` | Events the processor failed to emit |
| `METRIC_PLUGIN_OUT_KEY_NOT_FOUND_EVENTS_TOTAL` | `MetricPluginOutKeyNotFoundEventsTotal` | `out_key_not_found_events_total` | Events missing the target key |
| `METRIC_PLUGIN_OUT_SUCCESSFUL_EVENTS_TOTAL` | `MetricPluginOutSuccessfulEventsTotal` | `out_successful_events_total` | Events the processor emitted successfully |
| `METRIC_PLUGIN_OUT_FAILED_EVENT_GROUPS_TOTAL` | — | `out_failed_event_groups_total` | Event groups the processor failed to emit |
| `METRIC_PLUGIN_OUT_SUCCESSFUL_EVENT_GROUPS_TOTAL` | — | `out_successful_event_groups_total` | Event groups the processor emitted successfully |

#### Common flusher metrics

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_FLUSHER_TOTAL_PACKAGE_TIME_MS` | — | `total_package_time_ms` | Total packaging time in milliseconds |
| `METRIC_PLUGIN_FLUSHER_OUT_EVENT_GROUPS_TOTAL` | — | `send_total` | Send requests |
| `METRIC_PLUGIN_FLUSHER_SEND_DONE_TOTAL` | — | `send_done_total` | Completed send attempts, including successes and failures |
| `METRIC_PLUGIN_FLUSHER_SUCCESS_TOTAL` | — | `success_total` | Successful sends |
| `METRIC_PLUGIN_FLUSHER_RETRY_TOTAL` | — | `retry_total` | Send retries |
| `METRIC_PLUGIN_FLUSHER_DISCARD_TOTAL` | — | `discard_total` | Sends discarded after exhausting retries |
| `METRIC_PLUGIN_FLUSHER_NETWORK_ERROR_TOTAL` | — | `network_error_total` | Network errors during delivery |
| `METRIC_PLUGIN_FLUSHER_SERVER_ERROR_TOTAL` | — | `server_error_total` | Server errors during delivery |
| `METRIC_PLUGIN_FLUSHER_UNAUTH_ERROR_TOTAL` | — | `unauth_error_total` | Authentication errors during delivery |
| `METRIC_PLUGIN_FLUSHER_PARAMS_ERROR_TOTAL` | — | `params_error_total` | Parameter errors during delivery |
| `METRIC_PLUGIN_FLUSHER_OTHER_ERROR_TOTAL` | — | `other_error_total` | Other delivery errors |

### 4.5 Plugin-specific metrics

#### input_file / input_container_stdio

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_MONITOR_FILE_TOTAL` | — | `monitor_file_total` | Files currently monitored |
| `METRIC_PLUGIN_SOURCE_READ_OFFSET_BYTES` | `MetricPluginSourceReadOffsetBytes` | `read_offset_bytes` | Current source file read offset in bytes |
| `METRIC_PLUGIN_SOURCE_SIZE_BYTES` | `MetricPluginSourceSizeBytes` | `size_bytes` | Source file size in bytes |

#### input_prometheus

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_PROM_SUBSCRIBE_TARGETS` | — | `prom_subscribe_targets` | Prometheus subscription targets |
| `METRIC_PLUGIN_PROM_SUBSCRIBE_TOTAL` | — | `prom_subscribe_total` | Prometheus subscription attempts |
| `METRIC_PLUGIN_PROM_SUBSCRIBE_TIME_MS` | — | `prom_subscribe_time_ms` | Total Prometheus subscription time in milliseconds |
| `METRIC_PLUGIN_PROM_SCRAPE_TIME_MS` | — | `prom_scrape_time_ms` | Total Prometheus scrape time in milliseconds |
| `METRIC_PLUGIN_PROM_SCRAPE_DELAY_TOTAL` | — | `prom_scrape_delay_total` | Delayed Prometheus scrapes |

#### eBPF and network observability

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_EBPF_LOSS_KERNEL_EVENTS_TOTAL` | — | `ebpf_loss_kernel_events_total` | Lost eBPF kernel events |
| `METRIC_PLUGIN_EBPF_NETWORK_OBSERVER_CONNECTION_NUM` | — | `connection_num` | Currently tracked connections |
| `METRIC_PLUGIN_EBPF_NETWORK_OBSERVER_WORKER_HANDLE_EVENTS_TOTAL` | — | `handle_events_total` | Events processed by worker threads |
| `METRIC_PLUGIN_EBPF_NETWORK_OBSERVER_PROTOCOL_PARSE_RECORDS_TOTAL` | — | `parse_records_total` | Records processed by protocol parsers |
| `METRIC_PLUGIN_EBPF_NETWORK_OBSERVER_AGGREGATE_EVENTS_TOTAL` | — | `aggregate_events_total` | Aggregated events |
| `METRIC_PLUGIN_EBPF_NETWORK_OBSERVER_AGGREGATE_KEY_NUM` | — | `aggregate_key_num` | Aggregation keys |
| `METRIC_PLUGIN_EBPF_PROCESS_CACHE_ENTRIES_NUM` | — | `process_cache_entries_num` | Process cache entries |
| `METRIC_PLUGIN_EBPF_PROCESS_CACHE_MISS_TOTAL` | — | `process_cache_miss_total` | Process cache misses |
| `METRIC_PLUGIN_EBPF_META_ATTACH_SUCCESS_TOTAL` | — | `meta_attach_success_total` | Successful metadata lookups |
| `METRIC_PLUGIN_EBPF_META_ATTACH_FAILED_TOTAL` | — | `meta_attach_failed_total` | Failed metadata lookups |
| `METRIC_PLUGIN_EBPF_META_ATTACH_ROLLBACK_TOTAL` | — | `meta_attach_rollback_total` | Metadata lookup fallbacks |

#### processor_parse_apsara_native / processor_parse_timestamp_native

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_HISTORY_FAILURE_TOTAL` | — | `history_failure_total` | Failed parses of historical timestamps |

#### processor_split_multiline_log_string_native

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_MATCHED_EVENTS_TOTAL` | — | `matched_events_total` | Events matching a multiline pattern |
| `METRIC_PLUGIN_MATCHED_LINES_TOTAL` | — | `matched_lines_total` | Lines matching a multiline pattern |
| `METRIC_PLUGIN_UNMATCHED_LINES_TOTAL` | — | `unmatched_lines_total` | Lines that did not match a multiline pattern |

#### processor_merge_multiline_log_native

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_MERGED_EVENTS_TOTAL` | — | `merged_events_total` | Events after multiline aggregation |
| `METRIC_PLUGIN_UNMATCHED_EVENTS_TOTAL` | — | `unmatched_events_total` | Unmatched events during multiline aggregation |

#### processor_parse_container_log_native

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_PARSE_STDERR_TOTAL` | — | `parse_stderr_total` | Parsed container stderr lines |
| `METRIC_PLUGIN_PARSE_STDOUT_TOTAL` | — | `parse_stdout_total` | Parsed container stdout lines |

#### flusher_sls

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_FLUSHER_SLS_SHARD_WRITE_QUOTA_ERROR_TOTAL` | — | `shard_write_quota_error_total` | SLS shard write quota errors |
| `METRIC_PLUGIN_FLUSHER_SLS_PROJECT_QUOTA_ERROR_TOTAL` | — | `project_quota_error_total` | SLS Project quota errors |
| `METRIC_PLUGIN_FLUSHER_SLS_SEQUENCE_ID_ERROR_TOTAL` | — | `sequence_id_error_total` | SLS sequence ID errors |
| `METRIC_PLUGIN_FLUSHER_SLS_REQUEST_EXPRIRED_ERROR_TOTAL` | — | `request_exprired_error_total` | Expired SLS requests |

#### service_canal (Go)

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| — | `MetricPluginBinlogRotate` | `binlog_rotate` | Binlog rotations |
| — | `MetricPluginBinlogSync` | `binlog_sync` | Binlog synchronizations |
| — | `MetricPluginBinlogDdl` | `binlog_ddl` | Binlog DDL events |
| — | `MetricPluginBinlogRow` | `binlog_row` | Binlog row events |
| — | `MetricPluginBinlogXgid` | `binlog_xgid` | Binlog GTID events |
| — | `MetricPluginBinlogCheckpoint` | `binlog_checkpoint` | Binlog checkpoint position |
| — | `MetricPluginBinlogFilename` | `binlog_filename` | Current binlog file name |
| — | `MetricPluginBinlogGtid` | `binlog_gtid` | Current binlog GTID |

#### Container metadata and stdout (Go)

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| — | `MetricPluginContainerTotal` | `container_total` | Containers currently monitored |
| — | `MetricPluginAddContainerTotal` | `add_container_total` | Containers added |
| — | `MetricPluginRemoveContainerTotal` | `remove_container_total` | Containers removed |
| — | `MetricPluginUpdateContainerTotal` | `update_container_total` | Containers updated |

#### Database queries (Go)

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| — | `MetricPluginCollectAvgCostTimeMs` | `collect_avg_cost_time_ms` | Average collection time in milliseconds |
| — | `MetricPluginCollectTotal` | `collect_total` | Collection attempts |

#### Kubernetes metadata collection (Go)

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| — | `MetricCollectEntityTotal` | `collect_entity_total` | Entities collected |
| — | `MetricCollectLinkTotal` | `collect_link_total` | Relationships collected |

#### processor_anchor / processor_regex / processor_string_replace (Go)

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| — | `PluginPairsPerLogTotal` | `pairs_per_log_total` | Key-value pairs extracted per log |

#### Host monitoring failures

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_PLUGIN_CPU_FAIL_TOTAL` | — | `cpu_fail_total` | Failed CPU metric collections |
| `METRIC_PLUGIN_SYSTEM_FAIL_TOTAL` | — | `system_fail_total` | Failed system metric collections |
| `METRIC_PLUGIN_MEM_FAIL_TOTAL` | — | `mem_fail_total` | Failed memory metric collections |
| `METRIC_PLUGIN_NET_FAIL_TOTAL` | — | `net_fail_total` | Failed network metric collections |
| `METRIC_PLUGIN_PROCESS_FAIL_TOTAL` | — | `process_fail_total` | Failed process metric collections |
| `METRIC_PLUGIN_DISK_FAIL_TOTAL` | — | `disk_fail_total` | Failed disk metric collections |

### 4.6 Component metrics

#### Batcher

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_COMPONENT_BATCHER_EVENT_BATCHES_TOTAL` | — | `event_batches_total` | Event batches created |
| `METRIC_COMPONENT_BATCHER_BUFFERED_GROUPS_TOTAL` | — | `buffered_groups_total` | Event groups currently buffered |
| `METRIC_COMPONENT_BATCHER_BUFFERED_EVENTS_TOTAL` | — | `buffered_events_total` | Events currently buffered |
| `METRIC_COMPONENT_BATCHER_BUFFERED_SIZE_BYTES` | — | `buffered_size_bytes` | Bytes currently buffered |
| `METRIC_COMPONENT_BATCHER_TOTAL_ADD_TIME_MS` | — | `total_add_time_ms` | Total time spent adding to batches in milliseconds |

#### Queue

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_COMPONENT_QUEUE_SIZE` | — | `queue_size` | Current queue size in items |
| `METRIC_COMPONENT_QUEUE_SIZE_BYTES` | — | `queue_size_bytes` | Current queue size in bytes |
| `METRIC_COMPONENT_QUEUE_VALID_TO_PUSH_FLAG` | — | `valid_to_push_status` | Whether the queue accepts new data |
| `METRIC_COMPONENT_QUEUE_EXTRA_BUFFER_SIZE` | — | `extra_buffer_size` | Extra buffer size in items |
| `METRIC_COMPONENT_QUEUE_EXTRA_BUFFER_SIZE_BYTES` | — | `extra_buffer_size_bytes` | Extra buffer size in bytes |
| `METRIC_COMPONENT_QUEUE_DISCARDED_EVENTS_TOTAL` | — | `discarded_events_total` | Events dropped by the queue |
| `METRIC_COMPONENT_QUEUE_FETCHED_ITEMS_TOTAL` | — | `fetched_items_total` | Items dequeued |
| `METRIC_COMPONENT_QUEUE_FETCH_TIMES_TOTAL` | — | `fetch_times_total` | Dequeue attempts |
| `METRIC_COMPONENT_QUEUE_VALID_FETCH_TIMES_TOTAL` | — | `valid_fetch_times_total` | Successful dequeue attempts |
| `METRIC_COMPONENT_QUEUE_FETCH_REJECTED_BY_REGION_LIMITER_TIMES_TOTAL` | — | `region_reject_times_total` | Dequeue attempts rejected by the regional rate limiter |
| `METRIC_COMPONENT_QUEUE_FETCH_REJECTED_BY_PROJECT_LIMITER_TIMES_TOTAL` | — | `project_reject_times_total` | Dequeue attempts rejected by the Project rate limiter |
| `METRIC_COMPONENT_QUEUE_FETCH_REJECTED_BY_LOGSTORE_LIMITER_TIMES_TOTAL` | — | `logstore_reject_times_total` | Dequeue attempts rejected by the Logstore rate limiter |
| `METRIC_COMPONENT_QUEUE_FETCH_REJECTED_BY_RATE_LIMITER_TIMES_TOTAL` | — | `rate_reject_times_total` | Dequeue attempts rejected by the general rate limiter |

### 4.7 Runner metrics

#### Common runner metrics

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_RUNNER_LAST_RUN_TIME` | — | `last_run_time` | Last runner execution time |
| `METRIC_RUNNER_CLIENT_REGISTER_STATE` | — | `client_register_state` | Client registration status |
| `METRIC_RUNNER_CLIENT_REGISTER_RETRY_TOTAL` | — | `client_register_retry_total` | Client registration retries |
| `METRIC_RUNNER_JOBS_TOTAL` | — | `jobs_total` | Tasks processed by the runner |

#### Common sink metrics

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_RUNNER_SINK_OUT_SUCCESSFUL_ITEMS_TOTAL` | — | `out_successful_items_total` | Items sent successfully |
| `METRIC_RUNNER_SINK_OUT_FAILED_ITEMS_TOTAL` | — | `out_failed_items_total` | Items that failed to send |
| `METRIC_RUNNER_SINK_SUCCESSFUL_ITEM_TOTAL_RESPONSE_TIME_MS` | — | `successful_response_time_ms` | Total response time for successful sends in milliseconds |
| `METRIC_RUNNER_SINK_FAILED_ITEM_TOTAL_RESPONSE_TIME_MS` | — | `failed_response_time_ms` | Total response time for failed sends in milliseconds |
| `METRIC_RUNNER_SINK_SENDING_ITEMS_TOTAL` | — | `sending_items_total` | Items currently in flight |
| `METRIC_RUNNER_SINK_SEND_CONCURRENCY` | — | `send_concurrency` | Current send concurrency |

#### Flusher Runner

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_RUNNER_FLUSHER_IN_RAW_SIZE_BYTES` | — | `in_raw_size_bytes` | Uncompressed bytes received |
| `METRIC_RUNNER_FLUSHER_OUT_RAW_SIZE_BYTES` | — | `out_raw_size_bytes` | Uncompressed bytes emitted |
| `METRIC_RUNNER_FLUSHER_WAITING_ITEMS_TOTAL` | — | `waiting_items_total` | Items awaiting delivery |

#### File Server

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_RUNNER_FILE_WATCHED_DIRS_TOTAL` | — | `watched_dirs_total` | Directories currently monitored |
| `METRIC_RUNNER_FILE_ACTIVE_READERS_TOTAL` | — | `active_readers_total` | Active file readers |
| `METRIC_RUNNER_FILE_ENABLE_FILE_INCLUDED_BY_MULTI_CONFIGS_FLAG` | — | `enable_multi_configs` | Whether multiple configurations can collect the same file |
| `METRIC_RUNNER_FILE_POLLING_MODIFY_CACHE_SIZE` | — | `polling_modify_cache_size` | Size of the polled modification event cache |
| `METRIC_RUNNER_FILE_POLLING_DIR_CACHE_SIZE` | — | `polling_dir_cache_size` | Size of the directory polling cache |
| `METRIC_RUNNER_FILE_POLLING_FILE_CACHE_SIZE` | — | `polling_file_cache_size` | Size of the file polling cache |

#### Static File Server

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_RUNNER_STATIC_FILE_SERVER_ACTIVE_INPUTS_COUNT` | — | `active_inputs_count` | Active static file inputs |

#### eBPF Server

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_RUNNER_EBPF_POLL_PROCESS_EVENTS_TOTAL` | — | `poll_process_events_total` | Process events polled |
| `METRIC_RUNNER_EBPF_LOSS_PROCESS_EVENTS_TOTAL` | — | `loss_process_events_total` | Process events lost |
| `METRIC_RUNNER_EBPF_PROCESS_CACHE_MISS_TOTAL` | — | `process_cache_miss_total` | Process cache misses |
| `METRIC_RUNNER_EBPF_PROCESS_CACHE_SIZE` | — | `process_cache_size` | Process cache size |
| `METRIC_RUNNER_EBPF_PROCESS_DATA_MAP_SIZE` | — | `process_data_map_size` | Process data map size |
| `METRIC_RUNNER_EBPF_RETRYABLE_EVENT_CACHE_SIZE` | — | `retryable_event_cache_size` | Retryable event cache size |
| `METRIC_RUNNER_EBPF_POLL_KERNEL_EVENTS_TOTAL` | — | `poll_kernel_event_total` | Kernel events polled |
| `METRIC_RUNNER_EBPF_LOST_KERNEL_EVENTS_TOTAL` | — | `lost_kernel_event_total` | Kernel events lost |
| `METRIC_RUNNER_EBPF_CONNECTION_CACHE_SIZE` | — | `connection_cache_size` | Connection cache size |
| `METRIC_RUNNER_EBPF_LOST_LOG_EVENTS_TOTAL` | — | `lost_log_event_total` | Log events lost |
| `METRIC_RUNNER_EBPF_CPU_PROFILING_PID_MATCH_CACHE_SIZE` | — | `cpu_profiling_pid_match_cache_size` | CPU profiling PID match cache size |

#### K8s Metadata

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_RUNNER_METADATA_CID_CACHE_SIZE` | — | `cid_cache_size` | Container ID cache size |
| `METRIC_RUNNER_METADATA_IP_CACHE_SIZE` | — | `ip_cache_size` | IP address cache size |
| `METRIC_RUNNER_METADATA_EXTERNAL_IP_CACHE_SIZE` | — | `external_ip_cache_size` | External IP cache size |
| `METRIC_RUNNER_METADATA_REQUEST_REMOTE_TOTAL` | — | `request_metadata_server_total` | Requests to the metadata service |
| `METRIC_RUNNER_METADATA_REQUEST_REMOTE_FAILED_TOTAL` | — | `request_metadata_server_failed_total` | Failed requests to the metadata service |

#### K8s Meta (Go)

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| — | `MetricRunnerK8sMetaAddEventTotal` | `add_event_total` | Kubernetes resource add events |
| — | `MetricRunnerK8sMetaUpdateEventTotal` | `update_event_total` | Kubernetes resource update events |
| — | `MetricRunnerK8sMetaDeleteEventTotal` | `delete_event_total` | Kubernetes resource delete events |
| — | `MetricRunnerK8sMetaCacheSize` | `cache_size` | Kubernetes metadata cache size |
| — | `MetricRunnerK8sMetaQueueSize` | `queue_size` | Kubernetes event queue size |
| — | `MetricRunnerK8sMetaHTTPRequestTotal` | `http_request_total` | HTTP requests to the Kubernetes API |
| — | `MetricRunnerK8sMetaHTTPAvgDelayMs` | `avg_delay_ms` | Average Kubernetes API request latency in milliseconds |
| — | `MetricRunnerK8sMetaHTTPMaxDelayMs` | `max_delay_ms` | Maximum Kubernetes API request latency in milliseconds |

#### Timer

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_RUNNER_TIMER_OUT_ITEMS_TOTAL` | — | `out_items_total` | Items emitted by the timer |
| `METRIC_RUNNER_TIMER_IN_ITEMS_TOTAL` | — | `in_items_total` | Items received by the timer |
| `METRIC_RUNNER_TIMER_LATENCY_TIME_MS` | — | `latency_time_ms` | Timer delay in milliseconds |
| `METRIC_RUNNER_TIMER_QUEUE_ITEMS_TOTAL` | — | `queue_items_total` | Items in the timer queue |

#### Host Monitor Runner

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_RUNNER_HOST_MONITOR_OUT_ITEMS_TOTAL` | — | `out_items_total` | Items emitted by host monitoring |
| `METRIC_RUNNER_HOST_MONITOR_OUT_ITEMS_SIZE` | — | `out_items_size` | Size of items emitted by host monitoring |
| `METRIC_RUNNER_HOST_MONITOR_DROP_ITEMS_TOTAL` | — | `drop_items_total` | Items dropped by host monitoring |
| `METRIC_RUNNER_HOST_MONITOR_LATENCY_TIME_MS` | — | `latency_time_ms` | Host metric collection delay in milliseconds |

#### System Interface

| C++ constant | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `METRIC_RUNNER_SYSTEM_OP_TOTAL` | — | `system_op_total` | System operations |
| `METRIC_RUNNER_SYSTEM_OP_FAIL_TOTAL` | — | `system_op_fail_total` | Failed system operations |
| `METRIC_RUNNER_SYSTEM_CACHE_HIT_TOTAL` | — | `cache_hit_total` | System cache hits |
| `METRIC_RUNNER_SYSTEM_CACHE_ITEMS_SIZE` | — | `cache_items_size` | System cache entries |

---

## 5. Alarm reference

### 5.1 Alarm severity

| C++ enum | Go constant | String value | Meaning |
|----------|---------|----------|------|
| `ALARM_LEVEL_WARNING` (1) | `AlarmLevelWaring` | `1` | An isolated error with no impact on the overall pipeline |
| `ALARM_LEVEL_ERROR` (2) | `AlarmLevelError` | `2` | An error affecting the main workflow that may lead to further problems if left unresolved |
| `ALARM_LEVEL_CRITICAL` (3) | `AlarmLevelCritical` | `3` | An unavailable configuration or critical module, agent instability, or financial loss |

### 5.2 C++ alarm types

This table lists all C++ `AlarmType` enum values defined in `core/monitor/AlarmManager.h`.

| Enum name | Enum value | Message type string | Meaning |
|--------|--------|----------------|------|
| `USER_CONFIG_ALARM` | 0 | `USER_CONFIG_ALARM` | Invalid user configuration |
| `GLOBAL_CONFIG_ALARM` | 1 | `GLOBAL_CONFIG_ALARM` | Invalid global configuration |
| `DOMAIN_SOCKET_BIND_ALARM` | 2 | `DOMAIN_SOCKET_BIND_ALARM` | Domain socket bind failure |
| `SECONDARY_READ_WRITE_ALARM` | 3 | `SECONDARY_READ_WRITE_ALARM` | Local secondary storage read or write failure |
| `LOGFILE_PERMINSSION_ALARM` | 4 | `LOGFILE_PERMINSSION_ALARM` | Insufficient log file permissions |
| `SEND_QUOTA_EXCEED_ALARM` | 5 | `SEND_QUOTA_EXCEED_ALARM` | Send quota exceeded |
| `LOGTAIL_CRASH_ALARM` | 6 | `LOGTAIL_CRASH_ALARM` | Agent process crash |
| `INOTIFY_DIR_NUM_LIMIT_ALARM` | 7 | `INOTIFY_DIR_NUM_LIMIT_ALARM` | Inotify directory watch limit reached |
| `EPOLL_ERROR_ALARM` | 8 | `EPOLL_ERROR_ALARM` | Epoll error |
| `DISCARD_DATA_ALARM` | 9 | `DISCARD_DATA_ALARM` | Data discarded |
| `READ_LOG_DELAY_ALARM` | 10 | `READ_LOG_DELAY_ALARM` | Log reader falling behind |
| `MULTI_CONFIG_MATCH_ALARM` | 11 | `MULTI_CONFIG_MATCH_ALARM` | Multiple configurations match one file |
| `REGISTER_INOTIFY_FAIL_ALARM` | 12 | `REGISTER_INOTIFY_FAIL_ALARM` | Failed to register an inotify watch |
| `LOGTAIL_CONFIG_ALARM` | 13 | `LOGTAIL_CONFIG_ALARM` | Invalid Logtail configuration |
| `ENCRYPT_DECRYPT_FAIL_ALARM` | 14 | `ENCRYPT_DECRYPT_FAIL_ALARM` | Encryption or decryption failed |
| `LOG_GROUP_PARSE_FAIL_ALARM` | 15 | `LOG_GROUP_PARSE_FAIL_ALARM` | Failed to parse LogGroup |
| `METRIC_GROUP_PARSE_FAIL_ALARM` | 16 | `METRIC_GROUP_PARSE_FAIL_ALARM` | Failed to parse MetricGroup |
| `LOGDIR_PERMISSION_ALARM` | 17 | `LOGDIR_PERMISSION_ALARM` | Insufficient log directory permissions |
| `REGEX_MATCH_ALARM` | 18 | `REGEX_MATCH_ALARM` | Regular expression did not match |
| `DISCARD_SECONDARY_ALARM` | 19 | `DISCARD_SECONDARY_ALARM` | Data discarded from secondary storage |
| `BINARY_UPDATE_ALARM` | 20 | `BINARY_UPDATE_ALARM` | Agent binary update |
| `CONFIG_UPDATE_ALARM` | 21 | `CONFIG_UPDATE_ALARM` | Configuration update event |
| `CHECKPOINT_ALARM` | 22 | `CHECKPOINT_ALARM` | Checkpoint error |
| `CATEGORY_CONFIG_ALARM` | 23 | `CATEGORY_CONFIG_ALARM` | Invalid category configuration |
| `INOTIFY_EVENT_OVERFLOW_ALARM` | 24 | `INOTIFY_EVENT_OVERFLOW_ALARM` | Inotify event queue overflow |
| `INVALID_MEMORY_ACCESS_ALARM` | 25 | `INVALID_MEMORY_ACCESS_ALARM` | Invalid memory access |
| `ENCODING_CONVERT_ALARM` | 26 | `ENCODING_CONVERT_ALARM` | Character encoding conversion failed |
| `SPLIT_LOG_FAIL_ALARM` | 27 | `SPLIT_LOG_FAIL_ALARM` | Log splitting failed |
| `OPEN_LOGFILE_FAIL_ALARM` | 28 | `OPEN_LOGFILE_FAIL_ALARM` | Failed to open a log file |
| `SEND_DATA_FAIL_ALARM` | 29 | `SEND_DATA_FAIL_ALARM` | Data delivery failed |
| `PARSE_TIME_FAIL_ALARM` | 30 | `PARSE_TIME_FAIL_ALARM` | Timestamp parsing failed |
| `OUTDATED_LOG_ALARM` | 31 | `OUTDATED_LOG_ALARM` | Expired logs detected |
| `STREAMLOG_TCP_SOCKET_BIND_ALARM` | 32 | `STREAMLOG_TCP_SOCKET_BIND_ALARM` | StreamLog TCP socket bind failure |
| `SKIP_READ_LOG_ALARM` | 33 | `SKIP_READ_LOG_ALARM` | Skipped reading logs |
| `SEND_COMPRESS_FAIL_ALARM` | 34 | `SEND_COMPRESS_FAIL_ALARM` | Compression failed before delivery |
| `PARSE_LOG_FAIL_ALARM` | 35 | `PARSE_LOG_FAIL_ALARM` | Log parsing failed |
| `LOG_TRUNCATE_ALARM` | 36 | `LOG_TRUNCATE_ALARM` | Log file truncation detected |
| `DIR_EXCEED_LIMIT_ALARM` | 37 | `DIR_EXCEED_LIMIT_ALARM` | Directory count limit exceeded |
| `STAT_LIMIT_ALARM` | 38 | `STAT_LIMIT_ALARM` | Stat operation limit reached |
| `FILE_READER_EXCEED_ALARM` | 39 | `FILE_READER_EXCEED_ALARM` | File reader limit exceeded |
| `LOGTAIL_CRASH_STACK_ALARM` | 40 | `LOGTAIL_CRASH_STACK_ALARM` | Agent crash stack trace |
| `MODIFY_FILE_EXCEED_ALARM` | 41 | `MODIFY_FILE_EXCEED_ALARM` | Modified file count limit exceeded |
| `OPEN_FILE_LIMIT_ALARM` | 42 | `OPEN_FILE_LIMIT_ALARM` | Open file limit reached |
| `TOO_MANY_CONFIG_ALARM` | 43 | `TOO_MANY_CONFIG_ALARM` | Too many configurations |
| `SAME_CONFIG_ALARM` | 44 | `SAME_CONFIG_ALARM` | Duplicate configuration detected |
| `PROCESS_QUEUE_BUSY_ALARM` | 45 | `PROCESS_QUEUE_BUSY_ALARM` | Processing queue busy or full |
| `DROP_LOG_ALARM` | 46 | `DROP_LOG_ALARM` | Logs discarded |
| `CAST_SENSITIVE_WORD_ALARM` | 47 | `CAST_SENSITIVE_WORD_ALARM` | Sensitive terms masked |
| `PROCESS_TOO_SLOW_ALARM` | 48 | `PROCESS_TOO_SLOW_ALARM` | Slow processing |
| `LOAD_LOCAL_EVENT_ALARM` | 49 | `LOAD_LOCAL_EVENT_ALARM` | Failed to load local events |
| `WINDOWS_WORKER_START_HINTS_ALARM` | 50 | `WINDOWS_WORKER_START_HINTS_ALARM` | Windows worker startup notice |
| `HOLD_ON_TOO_SLOW_ALARM` | 51 | `HOLD_ON_TOO_SLOW_ALARM` | Slow hold-on processing |
| `INNER_PROFILE_ALARM` | 52 | `INNER_PROFILE_ALARM` | Internal profile error |
| `FUSE_FILE_TRUNCATE_ALARM` | 53 | `FUSE_FILE_TRUNCATE_ALARM` | FUSE file truncation |
| `SENDING_COSTS_TOO_MUCH_TIME_ALARM` | 54 | `SENDING_COSTS_TOO_MUCH_TIME_ALARM` | Slow delivery |
| `UNEXPECTED_FILE_TYPE_MODE_ALARM` | 55 | `UNEXPECTED_FILE_TYPE_MODE_ALARM` | Unexpected file type or mode |
| `LOG_GROUP_WAIT_TOO_LONG_ALARM` | 56 | `LOG_GROUP_WAIT_TOO_LONG_ALARM` | Excessive LogGroup wait time |
| `CHECKPOINT_V2_ALARM` | 57 | `CHECKPOINT_V2_ALARM` | V2 checkpoint error |
| `EXACTLY_ONCE_ALARM` | 58 | `EXACTLY_ONCE_ALARM` | Exactly-once delivery error |
| `READ_STOPPED_CONTAINER_ALARM` | 59 | `READ_STOPPED_CONTAINER_ALARM` | Attempt to read from a stopped container |
| `INVALID_CONTAINER_PATH_ALARM` | 64 | `INVALID_CONTAINER_PATH_ALARM` | Invalid container path |
| `COMPRESS_FAIL_ALARM` | 65 | `COMPRESS_FAIL_ALARM` | Data compression failed |
| `SERIALIZE_FAIL_ALARM` | 66 | `SERIALIZE_FAIL_ALARM` | Data serialization failed |
| `RELABEL_METRIC_FAIL_ALARM` | 67 | `RELABEL_METRIC_FAIL_ALARM` | Prometheus metric relabeling failed |
| `REGISTER_HANDLERS_TOO_SLOW_ALARM` | 68 | `REGISTER_HANDLERS_TOO_SLOW_ALARM` | Slow file handler registration |
| `HOST_MONITOR_ALARM` | 69 | `HOST_MONITOR_ALARM` | Host monitoring error |

### 5.3 Go alarm types

This table lists all Go `AlarmType` constants defined in `pkg/selfmonitor/alarm_type.go`. Each string value matches the constant's declared value.

<details>
<summary>Show Go alarm types</summary>

| Go constant | String value | Meaning |
|---------|----------|------|
| `AggGroupAlarm` | `AGG_GROUP_ALARM` | Aggregation grouping error |
| `AggShardhashNotFoundKey` | `AGG_SHARDHASH_NOT_FOUND_KEY` | Missing target key for the aggregation shard hash |
| `AggregateOversizeAlarm` | `AGGREGATE_OVERSIZE_ALARM` | Aggregated data exceeds the size limit |
| `AggregatorAddAlarm` | `AGGREGATOR_ADD_ALARM` | Failed to add data to an aggregator |
| `AggregatorInitErrorAlarm` | `AGGREGATOR_INIT_ERROR` | Aggregator initialization failed |
| `AnchorFindAlarm` | `ANCHOR_FIND_ALARM` | Anchor processor could not find a field |
| `AnchorJSONAlarm` | `ANCHOR_JSON_ALARM` | Anchor processor JSON parsing error |
| `AsyncExecFailed` | `ASYNC_EXEC_FAILED` | Asynchronous execution failed |
| `Base64DAlarm` | `BASE64_D_ALARM` | Base64 decoding error |
| `Base64DFindAlarm` | `BASE64_D_FIND_ALARM` | Missing field for Base64 decoding |
| `Base64EFindAlarm` | `BASE64_E_FIND_ALARM` | Missing field for Base64 encoding |
| `BootInitAlarm` | `BOOT_INIT_ALARM` | Startup initialization failed |
| `BootLoadAlarm` | `BOOT_LOAD_ALARM` | Startup loading failed |
| `BootStartAlarm` | `BOOT_START_ALARM` | Startup error |
| `BootStopAlarm` | `BOOT_STOP_ALARM` | Shutdown error |
| `CadvisorComposeAlarm` | `CADVISOR_COMPOSE_ALARM` | cAdvisor Compose error |
| `CanalInvalidAlarm` | `CANAL_INVALID_ALARM` | Invalid Canal input configuration |
| `CanalRuntimeAlarm` | `CANAL_RUNTIME_ALARM` | Canal runtime error |
| `CanalStartAlarm` | `CANAL_START_ALARM` | Canal startup failed |
| `CatchStandardOutputAlarm` | `CATCH_STANDARD_OUTPUT_ALARM` | Failed to capture stdout |
| `CategoryConfigAlarm` | `CATEGORY_CONFIG_ALARM` | Invalid category configuration |
| `CheckpointAlarm` | `CHECKPOINT_ALARM` | Checkpoint error |
| `CheckpointGetAlarm` | `CHECKPOINT_GET_ALARM` | Failed to retrieve a checkpoint |
| `CheckpointInitAlarm` | `CHECKPOINT_INIT_ALARM` | Checkpoint initialization failed |
| `CheckpointInvalidAlarm` | `CHECKPOINT_INVALID_ALARM` | Invalid checkpoint |
| `CheckpointSaveAlarm` | `CHECKPOINT_SAVE_ALARM` | Failed to save a checkpoint |
| `ClickhouseSubscriberAlarm` | `CLICKHOUSE_SUBSCRIBER_ALARM` | ClickHouse subscriber error |
| `CloudMetaAlarm` | `CLOUD_META_ALARM` | Failed to retrieve cloud metadata |
| `CompileRegexpAlarm` | `COMPILE_REGEXP_ALARM` | Regular expression compilation failed |
| `ConditionInitAlarm` | `CONDITION_INIT_ALARM` | Conditional processor initialization failed |
| `ConfigLoadAlarm` | `CONFIG_LOAD_ALARM` | Configuration loading error |
| `ConfigStopTimeoutAlarm` | `CONFIG_STOP_TIMEOUT_ALARM` | Configuration stop timed out |
| `ConnectCriRuntimeAlarm` | `CONNECT_CRI_RUNTIME_ALARM` | Failed to connect to the CRI runtime |
| `ContainerCenterAlarm` | `CONTAINER_CENTER_ALARM` | Container center error |
| `ContainerdClientAlarm` | `CONTAINERD_CLIENT_ALARM` | containerd client error |
| `ConvertAlarm` | `CONVERT_ALARM` | Data conversion error |
| `CopyLogAlarm` | `COPY_LOG_ALARM` | Log copy error |
| `CreateContainerdInfoAlarm` | `CREATE_CONTAINERD_INFO_ALARM` | Failed to create containerd information |
| `DecodeBodyFailAlarm` | `DECODE_BODY_FAIL_ALARM` | Failed to decode the request body |
| `DecodeFindAlarm` | `DECODE_FIND_ALARM` | Missing field during decoding |
| `DecodeLogAlarm` | `DECODE_LOG_ALARM` | Log decoding error |
| `DecodeMessageFailAlarm` | `DECODE_MESSAGE_FAIL_ALARM` | Message decoding failed |
| `DefaultFlusherAlarm` | `DEFAULT_FLUSHER_ALARM` | Default flusher error |
| `DetectContainerAlarm` | `DETECT_CONTAINER_ALARM` | Container detection error |
| `DockerCenterAlarm` | `DOCKER_CENTER_ALARM` | Docker center error |
| `DockerClientAlarm` | `DOCKER_CLIENT_ALARM` | Docker client error |
| `DockerEventAlarm` | `DOCKER_EVENT_ALARM` | Docker event error |
| `DockerExecAlarm` | `DOCKER_EXEC_ALARM` | Docker exec error |
| `DockerMatchAlarm` | `DOCKER_MATCH_ALARM` | Docker matching error |
| `DockerRegexCompileAlarm` | `DOCKER_REGEX_COMPILE_ALARM` | Failed to compile a Docker regular expression |
| `DockerStdoutStartAlarm` | `DOCKER_STDOUT_START_ALARM` | Failed to start Docker stdout collection |
| `DockerStdoutStatAlarm` | `DOCKER_STDOUT_STAT_ALARM` | Docker stdout state error |
| `DockerStdoutStopAlarm` | `DOCKER_STDOUT_STOP_ALARM` | Failed to stop Docker stdout collection |
| `DorisSubscriberAlarm` | `DORIS_SUBSCRIBER_ALARM` | Doris subscriber error |
| `DownDockerComposeError` | `DOWN_DOCKER_COMPOSE_ERROR` | Docker Compose shutdown failed |
| `DropDataAlarm` | `DROP_DATA_ALARM` | Data discarded |
| `DumpFileAlarm` | `DUMP_FILE_ALARM` | File dump error |
| `ECSAlarm` | `ECS_ALARM` | ECS metadata error |
| `ElasticsearchSubscriberAlarm` | `ELASTICSEARCH_SUBSCRIBER_ALARM` | Elasticsearch subscriber error |
| `EnvFlagAlarm` | `ENV_FLAG_ALARM` | Environment variable flag error |
| `ErrorJMXPort` | `ERROR_JMX_PORT` | JMX port error |
| `ExecAlarm` | `EXEC_ALARM` | Command execution error |
| `ExportReqFailAlarm` | `EXPORT_REQ_FAIL_ALARM` | Export request failed |
| `ExtensionFilterAlarm` | `EXTENSION_FILTER_ALARM` | Extension filter error |
| `FailToInitPing` | `FAIL_TO_INIT_PING` | Ping initialization failed |
| `FailToRunHttping` | `FAIL_TO_RUN_HTTPING` | HTTPing failed |
| `FailToRunPing` | `FAIL_TO_RUN_PING` | Ping failed |
| `FailedCollectHostMetadata` | `FAILED_COLLECT_HOST_METADATA` | Failed to collect host metadata |
| `FilenrPatternAlarm` | `FILENR_PATTERN_ALARM` | File descriptor count pattern error |
| `FilterInitAlarm` | `FILTER_INIT_ALARM` | Filter initialization failed |
| `FlushDataAlarm` | `FLUSH_DATA_ALARM` | Data flush error |
| `FlusherFlushAlarm` | `FLUSHER_FLUSH_ALARM` | Flusher failed to flush data |
| `FlusherFlushAlram` | `FLUSHER_FLUSH_ALRAM` | Flusher failed to flush data (legacy spelling) |
| `FlusherInitAlarm` | `FLUSHER_INIT_ALARM` | Flusher initialization error |
| `FlusherQueueFull` | `FLUSHER_QUEUE_FULL` | Flusher queue full |
| `FlusherReadyAlarm` | `FLUSHER_READY_ALARM` | Flusher readiness check error |
| `FlusherStopAlarm` | `FLUSHER_STOP_ALARM` | Flusher shutdown error |
| `GPUNVMLCollectAlarm` | `GPU_NVML_COLLECT_ALARM` | GPU metric collection through NVML failed |
| `GPUNVMLDeviceCountAlarm` | `GPU_NVML_DEVICE_COUNT_ALARM` | NVML device count lookup failed |
| `GPUNVMLDeviceIndexAlarm` | `GPU_NVML_DEVICE_INDEX_ALARM` | NVML device index error |
| `GPUNVMLInitAlarm` | `GPU_NVML_INIT_ALARM` | NVML initialization failed |
| `GRPCFlushAlarm` | `GRPC_FLUSH_ALARM` | gRPC flush error |
| `GRPCFlusherAlarm` | `GRPC_FLUSHER_ALARM` | gRPC flusher error |
| `GRPCServerAlarm` | `GRPC_SERVER_ALARM` | gRPC server error |
| `GeoipAlarm` | `GEOIP_ALARM` | GeoIP lookup error |
| `GetSigmaEnvError` | `GET_SIGMA_ENV_ERROR` | Failed to retrieve Sigma environment variables |
| `GoprofileAlarm` | `GOPROFILE_ALARM` | Go profiling error |
| `GotimeFindAlarm` | `GOTIME_FIND_ALARM` | Go time format lookup failed |
| `GotimeParseAlarm` | `GOTIME_PARSE_ALARM` | Go time parsing failed |
| `GrokFindAlarm` | `GROK_FIND_ALARM` | Grok processor could not find a field |
| `HTTPCollectAlarm` | `HTTP_COLLECT_ALARM` | HTTP collection error |
| `HTTPInitAlarm` | `HTTP_INIT_ALARM` | HTTP initialization error |
| `HTTPLoadAddressAlarm` | `HTTP_LOAD_ADDRESS_ALARM` | HTTP address loading error |
| `HTTPParseAlarm` | `HTTP_PARSE_ALARM` | HTTP parsing error |
| `HTTPServerError` | `HTTP_SERVER_ERROR` | HTTP server error |
| `HoldonLogtailpluginAlarm` | `HOLDON_LOGTAILPLUGIN_ALARM` | Plugin hold-on error |
| `InfluxdbSubscriberAlarm` | `INFLUXDB_SUBSCRIBER_ALARM` | InfluxDB subscriber error |
| `InitAlarm` | `INIT_ALARM` | General initialization error |
| `InitCatchStderrAlarm` | `INIT_CATCH_STDERR_ALARM` | Failed to initialize stderr capture |
| `InitCatchStdoutAlarm` | `INIT_CATCH_STDOUT_ALARM` | Failed to initialize stdout capture |
| `InitCheckpointAlarm` | `INIT_CHECKPOINT_ALARM` | Checkpoint initialization error |
| `InitHTTPServerAlarm` | `INIT_HTTP_SERVER_ALARM` | HTTP server initialization error |
| `InitServerArmar` | `INIT_SERVER_ARMAR` | HTTP server `Serve` returned an error, including on shutdown (legacy alarm name) |
| `InputCanalAlarm` | `INPUT_CANAL_ALARM` | Canal input plugin error |
| `InputCollectAlarm` | `INPUT_COLLECT_ALARM` | Input collection error |
| `InputKafkaAlarm` | `INPUT_KAFKA_ALARM` | Kafka input plugin error |
| `InputSnmpConnectionError` | `INPUT_SNMP_CONNECTION_ERROR` | SNMP input connection error |
| `InvalidAggregatorTypeAlarm` | `INVALID_AGGREGATOR_TYPE` | Invalid aggregator type |
| `InvalidKafkaPartitioner` | `INVALID_KAFKA_PARTITIONER` | Invalid Kafka partitioner |
| `InvalidProcessorTypeAlarm` | `INVALID_PROCESSOR_TYPE` | Invalid processor type |
| `InvalidRegexAlarm` | `INVALID_REGEX_ALARM` | Invalid regular expression |
| `JmxfetchAlarm` | `JMXFETCH_ALARM` | JMXFetch error |
| `JmxfetchRuntimeAlarm` | `JMXFETCH_RUNTIME_ALARM` | JMXFetch runtime error |
| `JournalReadAlarm` | `JOURNAL_READ_ALARM` | Failed to read the systemd journal |
| `JournalSeekAlarm` | `JOURNAL_SEEK_ALARM` | Failed to seek in the systemd journal |
| `K8sMetaCollectorError` | `K8S_META_COLLECTOR_ERROR` | Kubernetes metadata collector error |
| `KafkaSubscriberAlarm` | `KAFKA_SUBSCRIBER_ALARM` | Kafka subscriber error |
| `KubePrometheusAlarm` | `KUBE_PROMETHEUS_ALARM` | Kube Prometheus error |
| `KubernetesLabelSelectorError` | `KUBERNETES_LABEL_SELECTOR_ERROR` | Kubernetes label selector error |
| `KubernetesMetaAlarm` | `KUBERNETES_META_ALARM` | Kubernetes metadata error |
| `KubernetesMetaCollectError` | `KUBERNETES_META_COLLECT_ERROR` | Kubernetes metadata collection error |
| `KubernetesMetaFetchIntervalAlarm` | `KUBERNETES_META_FETCH_INTERVAL_ALARM` | Kubernetes metadata polling interval error |
| `KvSplitterAlarm` | `KV_SPLITTER_ALARM` | Key-value splitter error |
| `ListHistoryDumpAlarm` | `LIST_HISTORY_DUMP_ALARM` | Failed to dump the history list |
| `LoadConfigAlarm` | `LOAD_CONFIG_ALARM` | Failed to load a configuration |
| `LoadPluginAlarm` | `LOAD_PLUGIN_ALARM` | Failed to load a plugin |
| `LogRegexFindAlarm` | `LOG_REGEX_FIND_ALARM` | Log regular expression lookup failed |
| `LoongcollectorComposeAlarm` | `LOONGCOLLECTOR_COMPOSE_ALARM` | LoongCollector Compose error |
| `LumberConnectionAlarm` | `LUMBER_CONNECTION_ALARM` | Lumberjack connection error |
| `LumberListenAlarm` | `LUMBER_LISTEN_ALARM` | Lumberjack listener error |
| `MD5FindAlarm` | `MD5_FIND_ALARM` | MD5 processor could not find a field |
| `MarshalRespFailAlarm` | `MARSHAL_RESP_FAIL_ALARM` | Response serialization failed |
| `MetricInputV2StartFailureAlarm` | `METRIC_INPUT_V2_START_FAILURE` | Metric Input V2 startup failed |
| `MonitorStartAlarm` | `MONITOR_START_ALARM` | Monitor startup error |
| `MonitorTimeoutAlarm` | `MONITOR_TIMEOUT_ALARM` | Monitoring timed out |
| `MqttConnectAlarm` | `MQTT_CONNECT_ALARM` | MQTT connection error |
| `MqttConnectionLostAlarm` | `MQTT_CONNECTION_LOST_ALARM` | MQTT connection lost |
| `MqttSubscribeAlarm` | `MQTT_SUBSCRIBE_ALARM` | MQTT subscription error |
| `MultiHTTPServerAlarm` | `MULTI_HTTP_SERVER_ALARM` | Multiple HTTP server error |
| `MysqlCheckpoingAlarm` | `MYSQL_CHECKPOING_ALARM` | MySQL checkpoint error (legacy spelling) |
| `MysqlCheckpointAlarm` | `MYSQL_CHECKPOINT_ALARM` | MySQL checkpoint error |
| `MysqlInitAlarm` | `MYSQL_INIT_ALARM` | MySQL initialization error |
| `MysqlParseAlarm` | `MYSQL_PARSE_ALARM` | MySQL parsing error |
| `MysqlQueryAlarm` | `MYSQL_QUERY_ALARM` | MySQL query error |
| `MysqlTimeoutAlarm` | `MYSQL_TIMEOUT_ALARM` | MySQL timeout |
| `NginxStatusCollectAlarm` | `NGINX_STATUS_COLLECT_ALARM` | NGINX status collection error |
| `NginxStatusInitAlarm` | `NGINX_STATUS_INIT_ALARM` | NGINX status initialization error |
| `NoMatchRouterAlarm` | `NO_MATCH_ROUTER_ALARM` | No matching route |
| `Open1mountsAlarm` | `OPEN_1MOUNTS_ALARM` | Failed to open /proc/1/mounts |
| `OpenFilenrAlarm` | `OPEN_FILENR_ALARM` | Failed to open file-nr |
| `OpenProcfsAlarm` | `OPEN_PROCFS_ALARM` | Failed to open procfs |
| `PackJSONAlarm` | `PACK_JSON_ALARM` | JSON packing error |
| `ParseDockerLineAlarm` | `PARSE_DOCKER_LINE_ALARM` | Docker log line parsing error |
| `PathAlarm` | `PATH_ALARM` | Path error |
| `PluginAlarm` | `PLUGIN_ALARM` | General plugin error |
| `PluginRunAlarm` | `PLUGIN_RUN_ALARM` | Plugin execution error |
| `PluginRuntimeAlarm` | `PLUGIN_RUNTIME_ALARM` | Plugin runtime error |
| `PluginUnmarshalAlarm` | `PLUGIN_UNMARSHAL_ALARM` | Plugin configuration deserialization error |
| `PprofProfileAlarm` | `PPROF_PROFILE_ALARM` | pprof profiling error |
| `ProcessLabelTooLongAlarm` | `PROCESS_LABEL_TOO_LONG_ALARM` | Process label too long |
| `ProcessListAlarm` | `PROCESS_LIST_ALARM` | Process list error |
| `ProcessorDesensitizeAlarm` | `PROCESSOR_DESENSITIZE_ALARM` | Data masking processor error |
| `ProcessorEncryptAlarm` | `PROCESSOR_ENCRYPT_ALARM` | Encryption processor error |
| `ProcessorInitAlarm` | `PROCESSOR_INIT_ALARM` | Processor initialization error |
| `ProcessorJSONFindAlarm` | `PROCESSOR_JSON_FIND_ALARM` | JSON processor could not find a field |
| `ProcessorJSONParserAlarm` | `PROCESSOR_JSON_PARSER_ALARM` | JSON processor parsing error |
| `ProcessorOTELMetricDataFormat` | `PROCESSOR_OTEL_METRIC_DATA_FORMAT` | OpenTelemetry metric format error |
| `ProcessorOTELMetricFindAlarm` | `PROCESSOR_OTEL_METRIC_FIND_ALARM` | OpenTelemetry metric field lookup error |
| `ProcessorOTELMetricParserAlarm` | `PROCESSOR_OTEL_METRIC_PARSER_ALARM` | OpenTelemetry metric parsing error |
| `ProcessorOTELTraceDataFormat` | `PROCESSOR_OTEL_TRACE_DATA_FORMAT` | OpenTelemetry trace format error |
| `ProcessorOTELTraceFindAlarm` | `PROCESSOR_OTEL_TRACE_FIND_ALARM` | OpenTelemetry trace field lookup error |
| `ProcessorOTELTraceParserAlarm` | `PROCESSOR_OTEL_TRACE_PARSER_ALARM` | OpenTelemetry trace parsing error |
| `ProcessorSplitLogStringFindAlarm` | `PROCESSOR_SPLIT_LOG_STRING_FIND_ALARM` | Log splitting processor lookup failed |
| `ProcessorStringReplaceAlarm` | `PROCESSOR_STRING_REPLACE_ALARM` | String replacement processor error |
| `PrometheusFlusherInitAlarm` | `PROMETHEUS_FLUSHER_INIT_ALARM` | Prometheus flusher initialization error |
| `PyroscopeAlarm` | `PYROSCOPE_ALARM` | Pyroscope error |
| `Read1mountsAlarm` | `READ_1MOUNTS_ALARM` | Failed to read /proc/1/mounts |
| `ReadBodyFailAlarm` | `READ_BODY_FAIL_ALARM` | Failed to read the request body |
| `ReadDiskAlarm` | `READ_DISK_ALARM` | Disk read error |
| `ReadFileAlarm` | `READ_FILE_ALARM` | File read error |
| `ReadFilenrAlarm` | `READ_FILENR_ALARM` | Failed to read file-nr |
| `ReadProcAlarm` | `READ_PROC_ALARM` | Failed to read /proc |
| `ReadPtoctcp6Alarm` | `READ_PTOCTCP6_ALARM` | Failed to read /proc/net/tcp6 |
| `ReadPtoctcpAlarm` | `READ_PTOCTCP_ALARM` | Failed to read /proc/net/tcp |
| `ReadStaticConfigAlarm` | `READ_STATIC_CONFIG_ALARM` | Failed to read static configuration |
| `ReceiveLogGroupAlarm` | `RECEIVE_LOG_GROUP_ALARM` | Failed to receive a LogGroup |
| `ReceiveRawLogAlarm` | `RECEIVE_RAW_LOG_ALARM` | Failed to receive raw logs |
| `RedisCollectAlarm` | `REDIS_COLLECT_ALARM` | Redis collection error |
| `RedisParseAddressAlarm` | `REDIS_PARSE_ADDRESS_ALARM` | Redis address parsing error |
| `RegexCompileAlarm` | `REGEX_COMPILE_ALARM` | Regular expression compilation failed |
| `RegexFindAlarm` | `REGEX_FIND_ALARM` | Regular expression lookup failed |
| `RegexUnmatchedAlarm` | `REGEX_UNMATCHED_ALARM` | Regular expression did not match |
| `RenameFindAlarm` | `RENAME_FIND_ALARM` | Rename processor could not find a field |
| `RuntimeAlarm` | `RUNTIME_ALARM` | Runtime error |
| `SaveCheckpointAlarm` | `SAVE_CHECKPOINT_ALARM` | Checkpoint save error |
| `ServiceOTLPInvalidGRPCServerConfig` | `SERVICE_OTLP_INVALID_GRPC_SERVER_CONFIG` | Invalid OTLP gRPC server configuration |
| `ServiceSyslogCloseAlarm` | `SERVICE_SYSLOG_CLOSE_ALARM` | Syslog server shutdown error |
| `ServiceSyslogInitAlarm` | `SERVICE_SYSLOG_INIT_ALARM` | Syslog server initialization error |
| `ServiceSyslogPacketAlarm` | `SERVICE_SYSLOG_PACKET_ALARM` | Syslog packet error |
| `ServiceSyslogParseAlarm` | `SERVICE_SYSLOG_PARSE_ALARM` | Syslog parsing error |
| `ServiceSyslogRsyslogConfigAlarm` | `SERVICE_SYSLOG_RSYSLOG_CONFIG_ALARM` | Failed to configure rsyslog |
| `ServiceSyslogRsyslogRestartAlarm` | `SERVICE_SYSLOG_RSYSLOG_RESTART_ALARM` | Failed to restart rsyslog |
| `ServiceSyslogStreamAlarm` | `SERVICE_SYSLOG_STREAM_ALARM` | Syslog stream error |
| `ServiceTelegrafOverwriteConfigAlarm` | `SERVICE_TELEGRAF_OVERWRITE_CONFIG_ALARM` | Telegraf configuration override error |
| `ServiceTelegrafRemoveConfigAlarm` | `SERVICE_TELEGRAF_REMOVE_CONFIG_ALARM` | Telegraf configuration removal error |
| `ServiceTelegrafRuntimeAlarm` | `SERVICE_TELEGRAF_RUNTIME_ALARM` | Telegraf runtime error |
| `SkywalkingCollectTraceError` | `SKYWALKING_COLLECT_TRACE_ERROR` | SkyWalking trace collection error |
| `SkywalkingLoadCheckpointFail` | `SKYWALKING_LOAD_CHECKPOINT_FAIL` | Failed to load a SkyWalking checkpoint |
| `SkywalkingMeterGRPCError` | `SKYWALKING_METER_GRPC_ERROR` | SkyWalking Meter gRPC error |
| `SkywalkingResourceNotReady` | `SKYWALKING_RESOURCE_NOT_READY` | SkyWalking resources unavailable |
| `SkywalkingSaveCheckpointFail` | `SKYWALKING_SAVE_CHECKPOINT_FAIL` | Failed to save a SkyWalking checkpoint |
| `SkywalkingToOtTraceErr` | `SKYWALKING_TO_OT_TRACE_ERR` | Failed to convert SkyWalking data to OT traces |
| `SkywalkingTopicNotRecognized` | `SKYWALKING_TOPIC_NOT_RECOGNIZED` | Unrecognized SkyWalking topic |
| `SplitFindAlarm` | `SPLIT_FIND_ALARM` | Split processor could not find a field |
| `SplitLogAlarm` | `SPLIT_LOG_ALARM` | Log splitting error |
| `StartDockerComposeError` | `START_DOCKER_COMPOSE_ERROR` | Docker Compose startup failed |
| `StartPluginAlarm` | `START_PLUGIN_ALARM` | Plugin startup error |
| `StatFileAlarm` | `STAT_FILE_ALARM` | File stat error |
| `StatsdParseAlarm` | `STATSD_PARSE_ALARM` | StatsD parsing error |
| `StderrAlarm` | `STDERR_ALARM` | Warning about stderr output |
| `StopDockerComposeError` | `STOP_DOCKER_COMPOSE_ERROR` | Docker Compose stop failed |
| `StopExtensionAlarm` | `STOP_EXTENSION_ALARM` | Extension shutdown error |
| `StopFlusherAlarm` | `STOP_FLUSHER_ALARM` | Flusher shutdown error |
| `StrptimeParseAlarm` | `STRPTIME_PARSE_ALARM` | Time parsing with strptime failed |
| `SyncContainerdAlarm` | `SYNC_CONTAINERD_ALARM` | Failed to synchronize containerd information |
| `TaskExecuteSlowAlarm` | `TASK_EXECUTE_SLOW` | Slow task execution |
| `TelegrafAlarm` | `TELEGRAF_ALARM` | Telegraf error |
| `UDPServerAlarm` | `UDP_SERVER_ALARM` | UDP service error |
| `WineventlogApiAlarm` | `WINEVENTLOG_API_ALARM` | Windows Event Log API error |
| `WineventlogMainAlarm` | `WINEVENTLOG_MAIN_ALARM` | Windows Event Log main loop error |
| `WineventlogUtilAlarm` | `WINEVENTLOG_UTIL_ALARM` | Windows Event Log utility error |
| `WrongProtobufAlarm` | `WRONG_PROTOBUF_ALARM` | Invalid Protobuf format |

</details>

### 5.4 Alarm types shared by C++ and Go

The following alarms have similar meanings in both implementations. Use the exact string value for the relevant implementation when filtering alarms.

| C++ enum | Go constant | C++ string value | Go string value | Meaning | Notes |
|----------|---------|-------------|------------|------|------|
| `CATEGORY_CONFIG_ALARM` | `CategoryConfigAlarm` | `CATEGORY_CONFIG_ALARM` | `CATEGORY_CONFIG_ALARM` | Invalid category configuration | Same string in both implementations |
| `CHECKPOINT_ALARM` | `CheckpointAlarm` | `CHECKPOINT_ALARM` | `CHECKPOINT_ALARM` | Checkpoint error | Same string in both implementations |
| `DROP_LOG_ALARM` | `DropDataAlarm` | `DROP_LOG_ALARM` | `DROP_DATA_ALARM` | Data discarded | Different strings in each implementation |
