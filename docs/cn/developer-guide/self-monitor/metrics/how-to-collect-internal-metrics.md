# 如何收集自监控指标

[input_internal_metrics](../../../plugins/input/native/input-internal-metrics.md) 将采集器自身的状态作为多值指标送入流水线。以下用进程级内存用量演示两种导出方式。每个进程只能有一份启用该输入的配置，请分别验证两种方案。

## 导出到外部系统

| 方式 | 适用场景 | 需要的配置 |
| --- | --- | --- |
| 指标直写 | 目标插件可以处理多值指标 | 一份配置，直接连接输入和输出插件。 |
| 文件中转 | 需要保留 JSON 文件或只转发特定字段 | 两份配置，先输出文件，再读取并构造指标。 |

下面的示例使用 [Prometheus Remote Write](https://prometheus.io/docs/prometheus/latest/querying/api/) 接收端。在本机测试时，请确认 Prometheus 已通过 `--web.enable-remote-write-receiver` 启用接收功能，并能从采集器所在网络访问 `127.0.0.1:9090`。生产环境请使用实际的写入地址、TLS 和鉴权配置。

## 方式一：指标直写（单条采集配置）

### 版本要求

若采集配置中同时使用 `input_internal_metrics` 和 Go 输出插件，请使用高于 v3.3.5 的版本。以下示例适用于 v3.4.4。旧版本请先核对版本支持情况，必要时升级或使用[文件中转](#方式二经文件中转两段采集配置)。

### 支持的 Flusher

#### 扩展 Flusher

* [flusher_prometheus](../../../plugins/flusher/extended/flusher-prometheus.md) 将多值指标展开后通过 Remote Write 发送。
* [flusher_http](../../../plugins/flusher/extended/flusher-http.md) 可使用 InfluxDB 行协议编码指标。选择 JSON 编码时，请确认下游是否接受[转换后的记录](../../log-protocol/protocol-spec/custom-single.md)。

#### 原生 Flusher（C++，无需 Go 桥接）

* [flusher_file](../../../plugins/flusher/native/flusher-file.md) 可将多值指标写为 JSON 行。
* [flusher_kafka_native](../../../plugins/flusher/native/flusher-kafka.md) 可在 Linux 上将多值指标序列化为 JSON 消息发送到 Kafka。使用静态 `Topic` 和默认的 `random` 分区策略。消费消息时按 `__name__` 选择指标类别，再读取 `__value__` 对象中的目标字段。例如，当 `__name__` 为 `agent` 时，可在 `__value__.memory_used_mb` 中查看进程内存用量。
* [flusher_sls](../../../plugins/flusher/native/flusher-sls.md) 写入多值指标存储时，配置 `TelemetryType: metrics_multivalue` 并核对目标存储类型。

### 不支持的 Flusher（指标直写场景）

`flusher_blackhole` 丢弃收到的事件。`flusher_otlp` 的指标转换器不会为这里的 Untyped 多值指标生成数据点。请按输出端实际支持的事件类型选择插件。

### 示例：直连 Prometheus RemoteWrite

将配置保存为 `conf/continuous_pipeline_config/local/self_metrics_prometheus.yaml`。`Interval` 的单位为分钟，发送超时和重试延迟使用整数纳秒。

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

等待至少一个采集周期和发送时间，在 Prometheus 中查询 `agent_memory_used_mb`。如果需要更多维度，请在同一输入插件下增加 `Pipeline`、`Plugin`、`Runner`、`Component` 或 `PluginSource` 规则。

### 指标命名约定（Prometheus）

编码器按 `<事件名>_<字段名>` 生成时间序列，例如 `agent_cpu` 和 `agent_memory_used_mb`。指标标签成为 Prometheus 标签，样本时间用毫秒表示。实际可用的字段和含义见[自监控指标说明](internal-metrics-description.md)。

## 方式二：经文件中转（两段采集配置）

先停用方式一的配置，再同时启用下面两份配置。示例只将进程级 `memory_used_mb` 转成 Gauge 并发送。使用主机上的同一绝对路径，确保采集进程可以写入和读取该文件。测试前清理或更换仅供本例使用的测试文件，避免读到其他数据。

### Pipeline 1：采集并写入本地文件

保存为 `conf/continuous_pipeline_config/local/self_metrics_file.yaml`。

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

约一个采集周期后检查文件。每行是一个 JSON 对象，以下仅列出后续使用的字段。`__time__` 为 Unix 秒时间戳。

```json
{
  "__name__": "agent",
  "__time__": 1780272000,
  "__labels__": {"hostname": "demo-host"},
  "__value__": {"memory_used_mb": 144.0}
}
```

### Pipeline 2：读取指标文件并 Remote Write 到 Prometheus

保存为 `conf/continuous_pipeline_config/local/self_metrics_prometheus_forward.yaml`。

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

`processor_json` 用 `.` 展开嵌套字段。必须设置 `IgnoreFirstConnector: true`，否则顶层键也会带上 `.`，后续插件无法找到 `__time__` 和 `__value__.memory_used_mb`。`processor_rename` 将主机名改为 `host`。`processor_add_fields` 写入指标名，最后由 [processor_log_to_sls_metric](../../../plugins/processor/extended/processor-log-to-sls-metric.md) 将字段转成指标事件。`MetricValues` 的键和值都引用日志字段名。

查询 `collector_memory_used_mb`，核对 `host` 标签、样本值和原始记录的时间。若同一文件包含其他指标类别，请先按 `__name__` 过滤，只转换具有目标字段的记录。保持文件大小和轮转数量有界，并监控两段采集之间的延迟。

## 故障排查

| 现象 | 检查方法 |
| --- | --- |
| 配置未加载 | 核对版本，检查是否重复启用了 `input_internal_metrics`。从运行日志定位参数类型错误。 |
| 文件无输出 | 核对 `Agent.Enable`、分钟级周期和目录写权限，等待第一个周期结束。 |
| 文件有记录，第二段没有指标 | 检查路径、字段展开分隔符、主机名和数值字段。临时用 `flusher_stdout` 查看 `eventType` 是否为 `metric`。 |
| Remote Write 返回错误 | 检查接收端是否已启用、路径和认证信息是否正确。对照服务端日志处理拒收或时间戳异常。 |
| 查询不到预期名称 | 区分直写时的 `agent_memory_used_mb` 和中转时配置的 `collector_memory_used_mb`，并检查查询时间范围。 |

## 参考

* [原生自监控指标直写支持的讨论](https://github.com/alibaba/loongcollector/issues/2568)
* [自监控指标和告警字段对照表](../selfmonitor-cross-reference.md)
