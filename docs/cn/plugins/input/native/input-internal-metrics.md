# 自监控指标数据

## 简介

`input_internal_metrics` 插件收集 LoongCollector 自身运行时的指标数据，并以[多值 MetricEvent](../../../developer-guide/data-model-cpp.md)的格式暴露出去。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

同一进程只允许一份配置使用 `input_internal_metrics`，且它必须是该配置的唯一输入。建议显式写出需要的指标层级和周期。`Enable` 和 `Interval` 的默认值适用于已配置的规则对象，周期单位为分钟。

关于具体指标的详情，请参见[自监控指标说明](../../../developer-guide/self-monitor/metrics/internal-metrics-description.md)。

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型，固定为 `input_internal_metrics`。 |
| Agent | InternalMetricRule | 否 | 见下文 | 进程的基本信息和资源用量。 |
| Runner | InternalMetricRule | 否 | 见下文 | 采集器内部各运行模块的状态。 |
| Pipeline | InternalMetricRule | 否 | 见下文 | 单条采集流水线的状态。 |
| PluginSource | InternalMetricRule | 否 | 见下文 | 各数据源的状态，例如被采集的文件。 |
| Plugin | InternalMetricRule | 否 | 见下文 | 单个插件的状态和吞吐量。 |
| Component | InternalMetricRule | 否 | 见下文 | 队列等内部组件的运行状态。 |

InternalMetricRule 的结构如下：

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Enable | bool | 否 | true | 是否开启。默认开启。 |
| Interval | int | 否 | 10 | 统计间隔，单位为分钟，表示每隔指定时间输出一次该类型的指标。 |

## 导出到外部系统

采集、本地落盘及导出到 Prometheus 等外部系统的说明，见 [如何收集自监控指标](../../../developer-guide/self-monitor/metrics/how-to-collect-internal-metrics.md)。下方样例为**仅写本地文件**的快速参考。

## 样例

采集各层级的自监控指标并写入本地文件。`Agent`、`Runner`、`Pipeline` 每分钟输出一次，其余三个层级每 10 分钟输出一次。可先查找 `agent`，再等待下方示例中的 `component`。

```yaml
enable: true
inputs:
  - Type: input_internal_metrics
    Agent:
      Enable: true
      Interval: 1
    Runner:
      Enable: true
      Interval: 1
    Pipeline:
      Enable: true
      Interval: 1
    Plugin:
      Enable: true
      Interval: 10
    Component:
      Enable: true
      Interval: 10
    PluginSource:
      Enable: true
      Interval: 10
flushers:
  - Type: flusher_file
    FilePath: self_monitor/self_metrics.log
```

输出到 LoongCollector 的 `self_monitor/self_metrics.log` 文件中，每行是一条 JSON 格式的指标。下面是其中一行展开后的参考样例：

```json
{
    "__labels__":{
        "component_name":"process_queue",
        "pipeline_name":"pipeline-demo",
        "project":"",
        "queue_type":"bounded"
    },
    "__name__":"component",
    "__time__":1735127390,
    "__value__":{
        "fetch_times_total":6000.0,
        "in_items_total":0.0,
        "in_size_bytes":0.0,
        "out_items_total":0.0,
        "queue_size":0.0,
        "queue_size_bytes":0.0,
        "total_delay_ms":0.0,
        "valid_fetch_times_total":0.0,
        "valid_to_push_status":1.0
    }
}
```
