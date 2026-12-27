# Collect internal metrics

[input_internal_metrics](../../../plugins/input/native/input-internal-metrics.md) publishes the collector's own state as multivalue metrics. The following examples use process memory to illustrate two export methods. Only one configuration per process can enable this input. Test each method separately.

## Export to an external system

| Option | Use cases | Configuration needed |
| --- | --- | --- |
| Direct metric delivery | The destination plugin supports multivalue metrics | One pipeline connecting the input directly to the output. |
| File handoff | You need to retain JSON files or forward selected fields | Two pipelines. One writes to a file and the other reads it and builds metrics. |

The examples use a [Prometheus Remote Write](https://prometheus.io/docs/prometheus/latest/querying/api/) receiver. For local tests, start Prometheus with `--web.enable-remote-write-receiver` and make sure `127.0.0.1:9090` is reachable from the collector's network namespace. For production, configure the actual write endpoint, TLS, and authentication.

## Option 1. Send metrics directly with one pipeline

### Version requirements

To combine `input_internal_metrics` and a Go output in the same configuration, use a version newer than v3.3.5. The examples target v3.4.4. For older releases, check support first. Upgrade or use a [file handoff](#option-2-use-two-pipelines-with-a-file-handoff) if necessary.

### Supported flushers

#### Go flushers

* [flusher_prometheus](../../../plugins/flusher/extended/flusher-prometheus.md) expands multivalue metrics and sends them over Remote Write.
* [flusher_http](../../../plugins/flusher/extended/flusher-http.md) can encode metrics in InfluxDB line protocol. For JSON encoding, check whether the destination accepts the [converted records](../../log-protocol/protocol-spec/custom-single.md).

#### Native C++ flushers without the Go bridge

* [flusher_file](../../../plugins/flusher/native/flusher-file.md) can write multivalue metrics as JSON lines.
* On Linux, [flusher_kafka_native](../../../plugins/flusher/native/flusher-kafka.md) can serialize multivalue metrics as JSON messages and send them to Kafka. Use a static `Topic` and the default `random` partition strategy. On the consumer, select the metric category by `__name__` and read the desired field in `__value__`. For example, when `__name__` is `agent`, process memory usage is in `__value__.memory_used_mb`.
* For [flusher_sls](../../../plugins/flusher/native/flusher-sls.md), specify `TelemetryType: metrics_multivalue` and verify that the destination supports multivalue metrics.

### Unsupported flushers for direct delivery

`flusher_blackhole` discards all events it receives. The metric converter in `flusher_otlp` does not produce data points for the untyped multivalue metrics used here. Choose a plugin that supports the event type you need to export.

### Example of direct delivery to Prometheus Remote Write

Save the configuration as `conf/continuous_pipeline_config/local/self_metrics_prometheus.yaml`. Specify `Interval` in minutes and the send timeout and retry delay as integer nanoseconds.

```yaml
enable: true
inputs:
  - Type: input_internal_metrics
    Agent:
      Enable: true
      Interval: 1
flushers:
  - Type: flusher_prometheus
    Endpoint: http://127.0.0.1:9090/api/v1/write
    SeriesLimit: 1000
    QueueCapacity: 4096
    DropEventWhenQueueFull: false
    Timeout: 10000000000
    Retry:
      Enable: true
      MaxRetryTimes: 3
      InitialDelay: 1000000000
      MaxDelay: 30000000000
```

Allow at least one collection interval plus delivery time, then query `agent_memory_used_mb` in Prometheus. To collect additional dimensions, add `Pipeline`, `Plugin`, `Runner`, `Component`, or `PluginSource` rules to the same input.

### Prometheus metric names

The encoder constructs time series names as `<event_name>_<field_name>`, such as `agent_cpu` and `agent_memory_used_mb`. Metric tags become Prometheus labels. Sample timestamps use milliseconds. See the [internal metric reference](internal-metrics-description.md) for field availability and definitions.

## Option 2. Use two pipelines with a file handoff

Disable option 1 before enabling both configurations below. This example converts only the process-level `memory_used_mb` field into a gauge and sends it. Use the same absolute host path in both configurations. Give the collector read and write access. Use a fresh file dedicated to this test to avoid reading unrelated data.

### Pipeline 1. Collect metrics and write a local file

Save the configuration as `conf/continuous_pipeline_config/local/self_metrics_file.yaml`.

```yaml
enable: true
inputs:
  - Type: input_internal_metrics
    Agent:
      Enable: true
      Interval: 1
flushers:
  - Type: flusher_file
    FilePath: /tmp/loongcollector-self-metrics.log
    MaxFileSize: 10485760
    MaxFiles: 3
```

Check the file after about one collection interval. Each line is a JSON object. Only the fields used below are shown. The `__time__` field holds a Unix timestamp in seconds.

```json
{
  "__name__": "agent",
  "__time__": 1780272000,
  "__labels__": {"hostname": "demo-host"},
  "__value__": {"memory_used_mb": 144.0}
}
```

### Pipeline 2. Read the file and send metrics to Prometheus Remote Write

Save the configuration as `conf/continuous_pipeline_config/local/self_metrics_prometheus_forward.yaml`.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-self-metrics.log
processors:
  - Type: processor_json
    SourceKey: content
    ExpandConnector: "."
    IgnoreFirstConnector: true
  - Type: processor_rename
    SourceKeys: ["__labels__.hostname"]
    DestKeys: [host]
  - Type: processor_add_fields
    Fields:
      metric_name: collector_memory_used_mb
  - Type: processor_log_to_sls_metric
    MetricTimeKey: __time__
    MetricLabelKeys: [host]
    MetricValues:
      metric_name: "__value__.memory_used_mb"
flushers:
  - Type: flusher_prometheus
    Endpoint: http://127.0.0.1:9090/api/v1/write
    SeriesLimit: 1000
    QueueCapacity: 4096
    DropEventWhenQueueFull: false
    Timeout: 10000000000
    Retry:
      Enable: true
      MaxRetryTimes: 3
      InitialDelay: 1000000000
      MaxDelay: 30000000000
```

`processor_json` expands nested fields using `.`. Set `IgnoreFirstConnector: true`. Otherwise even top-level keys have a leading `.`, and subsequent plugins cannot find `__time__` or `__value__.memory_used_mb`. The `processor_rename` processor renames the hostname field to `host`. The `processor_add_fields` processor adds the metric name. Finally, [processor_log_to_sls_metric](../../../plugins/processor/extended/processor-log-to-sls-metric.md) converts the fields to a metric event. Both keys and values in `MetricValues` refer to log field names.

Query `collector_memory_used_mb` and compare the `host` label, sample value, and timestamp with the original record. If the file contains other categories, filter by `__name__` first to convert only records that contain the target field. Limit file size and rotation count, and monitor the delay between pipelines.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| Configuration does not load | Check the version and whether more than one configuration enables `input_internal_metrics`. Look for parameter type errors in the runtime logs. |
| No output file data | Check `Agent.Enable`, the interval in minutes, and directory write permissions. Allow the first collection interval to finish. |
| File contains records but the second pipeline produces no metrics | Check the path, field expansion separator, hostname, and numeric field. Temporarily use `flusher_stdout` to verify that `eventType` is `metric`. |
| Remote Write returns an error | Verify that the receiver is enabled and check the path and credentials. Inspect server logs for rejected samples or timestamp errors. |
| Expected metric name missing | Use `agent_memory_used_mb` for direct delivery and `collector_memory_used_mb` for the file handoff example. Check the query time range. |

## References

* [Discussion of direct delivery for native internal metrics](https://github.com/alibaba/loongcollector/issues/2568)
* [Internal metrics and alarm field reference](../selfmonitor-cross-reference.md)
