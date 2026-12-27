# Inputs

Inputs collect data from files, networks, system interfaces, or external services and pass event groups to downstream plugins. Check the data source, platform, and [event types](../overview.md#input) before selecting an input.

## Types of inputs

### Native plugins

The C++ core registers native plugins. Some require a particular platform, build option, or instance-level setting.

| Name | Maintainer | Description |
| ------------------------------------------------------------------------------ | -------- | ------------------------------------- |
| `input_agentsight`<br>[AgentSight](native/input_agentsight.md) | SLS team | Collects AgentSight telemetry. |
| `input_container_stdio`<br>[Container stdout and stderr](native/input-container-stdio.md) | SLS team | Collects logs from container stdout and stderr. |
| `input_cpu_profiling`<br>[CPU profiles](native/input-cpu-profiling.md) | SLS team | Collects CPU profiles. |
| `input_file`<br>[Text files](native/input-file.md) | SLS team | Reads text files. |
| `input_file_security`<br>[File security events](native/input-file-security.md) | SLS team | Collects file security events. |
| `input_forward`<br>[Forwarded data](native/input-forward.md) | SLS team | Receives data forwarded by other instances or systems. |
| `input_host_meta`<br>[Host metadata](native/input-host-meta.md) | SLS team | Periodically collects metadata about hosts, processes, and their relationships. |
| `input_host_monitor`<br>[Host metrics](native/input-host-monitor.md) | SLS team | Collects CPU, memory, disk, and network metrics from the host. |
| `input_internal_agent_logs_onetime`<br>[Local diagnostics (one-time)](native/input-internal-agent-logs.md) | SLS team | Collects local runtime logs and text configuration files once. |
| `input_internal_alarms`<br>[Internal alarms](native/input-internal-alarms.md) | SLS team | Exports internal alarms. |
| `input_internal_config_container_info`<br>[Container matches](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputInternalMatchedContainerInfo.cpp) | SLS team | Outputs a snapshot of containers matched to collection configurations. Only `Type` is required. No plugin-specific settings are mandatory. |
| `input_internal_metrics`<br>[Internal metrics](native/input-internal-metrics.md) | SLS team | Exports internal metrics. |
| `input_network_observer`<br>[Network observability](native/input-network-observer.md) | SLS team | Collects network telemetry. |
| `input_network_security`<br>[Network security events](native/input-network-security.md) | SLS team | Collects network security events. |
| `input_process_security`<br>[Process security events](native/input-process-security.md) | SLS team | Collects process security events. |
| `input_prometheus`<br>[Prometheus scraping](native/input-prometheus.md) | SLS team | Scrapes metrics according to `ScrapeConfig`. |
| `input_static_file_onetime`<br>[One-time file collection](native/input-static-file-onetime.md) | SLS team | Reads files once. |

The table is sorted by plugin **Type**.

### Go plugins

Go inputs can collect data at intervals (MetricInput) or continuously listen to or subscribe to a data source (ServiceInput).

| Name | Maintainer | Description |
| ------------------------------------------------------------------------------------- | ----------------------------------------------------- | -------------------------------------------------------------------------------- |
| `input_command`<br>[Collect script output](extended/input-command.md) | Community<br>[didachuxing](https://github.com/didachuxing) | Runs a script periodically and captures stdout. Included by default in Linux builds only. |
| `metric_debug_file`<br>[Text logs for debugging](extended/metric-debug-file.md) | SLS team | Reads file contents for debugging. |
| `metric_input_example`<br>[MetricInput example plugin](extended/metric-input-example.md) | SLS team | Demonstrates how to implement a MetricInput. |
| `metric_input_netping`<br>[Network connectivity](extended/metric-input-netping.md) | Community | Checks connectivity over ICMP, TCP, and HTTP and emits metrics. |
| `metric_meta_host`<br>[Host metadata](extended/metric-meta-host.md) | SLS team | Collects host metadata. |
| `metric_mock`<br>[Mock metrics for debugging](extended/metric-mock.md) | SLS team | Periodically generates single-value and multi-value test metrics. |
| `metric_system_v2`<br>[Host metrics](extended/metric-system.md) | SLS team | Collects host metrics. |
| `service_canal`<br>[MySQL Binlog](extended/service-canal.md) | SLS team | Reads MySQL binary logs into LoongCollector. |
| `service_docker_stdout`<br>[Container stdout and stderr](extended/service-docker-stdout.md) | SLS team | Collects logs from container stdout and stderr. |
| `service_etw`<br>[Windows ETW events](extended/service-etw.md) | SLS team | Collects real-time Event Tracing for Windows (ETW) events. |
| `service_go_profile`<br>[Go profiling](extended/service-goprofile.md) | SLS team | Collects Go pprof profiles. |
| `service_gpu_metric`<br>[GPU metrics](extended/service-gpu.md) | SLS team | Collects NVIDIA GPU metrics. |
| `service_http_server`<br>[HTTP receiver](extended/service-http-server.md) | SLS team | Receives HTTP requests over TCP or Unix domain sockets. Supports formats such as SLS and OTLP. |
| `service_input_example`<br>[ServiceInput example plugin](extended/service-input-example.md) | SLS team | Demonstrates how to implement a ServiceInput. |
| `service_journal`<br>[Journal logs](extended/service-journal.md) | SLS team | Reads Linux systemd journal logs from binary journal files. |
| `service_kafka`<br>[Kafka](extended/service-kafka.md) | SLS team | Consumes Kafka records. |
| `service_kubernetes_meta`<br>[Kubernetes metadata](extended/service-kubernetesmeta-v2.md) | SLS team | Collects Kubernetes resource metadata from inside a cluster and exposes a query interface. The plugin type is `service_kubernetes_meta`. |
| `service_mock`<br>[Mock logs for debugging](extended/service-mock.md) | SLS team | Generates test logs at the specified rate. |
| `service_mssql`<br>[SQL Server queries](extended/service-mssql.md) | SLS team | Collects SQL Server query results. |
| `service_otlp`<br>[OTLP receiver](extended/service-otlp.md) | Community<br>[Zhu Shunjia](https://github.com/shunjiazhu) | Receives OTLP data over HTTP or gRPC. |
| `service_pgsql`<br>[PostgreSQL queries](extended/service-pgsql.md) | SLS team | Collects PostgreSQL query results. |
| `service_snmp`<br>[Collect device information over SNMP](extended/service-snmp.md) | SLS team | Retrieves device information over SNMP. |
| `service_syslog`<br>[Syslog](extended/service-syslog.md) | SLS team | Collects Syslog messages. |
| `service_wineventlog`<br>[Windows Event Log](extended/service-wineventlog.md) | SLS team | Subscribes to Windows event log channels. |

The table is sorted by plugin **Type**.

## Feature comparison

| Feature | Native plugins | Go plugins |
| --- | --- | --- |
| Implementation language | C++ | Go |
| Downstream processing | Native processors, Go processors, or SPL on its own | Go processors |
| Typical use cases | Files, containers, and host monitoring | Databases, message queues, and protocol receivers |

## Choosing an input

Use [`input_file`](native/input-file.md) to tail text files and [`input_static_file_onetime`](native/input-static-file-onetime.md) for a one-time import of historical logs. Before connecting an external service, check authentication, the data format, and where collection resumes after a reconnect.

## Usage

- All inputs in a pipeline must be of the same category. Each of `input_file`, `input_container_stdio`, and `input_static_file_onetime` must be the only input in its pipeline.
- `input_internal_metrics`, `input_internal_alarms`, `input_internal_config_container_info`, `input_host_meta`, `input_process_security`, `input_file_security`, `input_network_security`, and `input_agentsight` are global singletons. Each type allows only one instance per process and must be the only input in its pipeline.
- See [processor combination rules](../processor/processors.md#rules-for-combining-plugins) and [collection configurations](../../configuration/collection-config.md).

**Container matching snapshots**

To troubleshoot container filters, first load the following pipeline separately and confirm that it has started. Restrict access to its output because snapshots contain container IDs and configuration details.

```yaml
enable: true
inputs:
  - Type: input_internal_config_container_info
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

Next, in the application pipeline, set `CollectingContainersMeta: true` alongside `ContainerFilters` under [`input_container_stdio`](native/input-container-stdio.md#configuration-parameters) or under [`input_file`](native/input-file.md#configuration-parameters) with container discovery enabled. After loading the application pipeline, look for snapshots by `type=container_config_result` and `config_name`. If the first `$` in the pipeline name is followed by any characters, `config_name` contains only the part after that character.

`input.path_exist_container_ids` lists containers that map to existing directories. `input.path_not_exist_container_ids` lists containers for which no corresponding directory was found. IDs are truncated to the first 12 characters and separated by semicolons. The lists may be empty at startup. To verify that the collector can read logs from an existing directory, write a test record in the target container and check the output.

Container discovery sends snapshots when matches change and resends cached results every 12 hours. Some polls produce no output. If you miss the initial snapshot, create a matching container in a test environment and check the output again.

The [current implementation](https://github.com/alibaba/loongcollector/blob/main/core/container_manager/ContainerManager.cpp) always reports `input.source_addresses=stdout`, `input.type=input_docker_stdout`, and `flusher.type=flusher_sls` in snapshots. Check the pipeline configuration for the actual plugin types and destination.
