# Go 插件自监控接口

Go 插件通过 `pkg/selfmonitor` 定义和注册指标。指标类型见[接口](https://github.com/alibaba/loongcollector/blob/main/pkg/selfmonitor/metrics_type.go)，构造函数见[指标向量实现](https://github.com/alibaba/loongcollector/blob/main/pkg/selfmonitor/metrics_vector_imp.go)。以下片段使用仓库 `go.mod` 中的模块路径。

```go
import "github.com/alibaba/ilogtail/pkg/selfmonitor"
```

## 创建指标

在插件结构体中保存指标，在 `Init` 中通过 `pipeline.Context.GetMetricRecord()` 取得当前插件的指标记录并注册。例如，限流处理器需要统计丢弃的事件数。

```go
type ProcessorRateLimit struct {
    // 其他字段省略
    limitMetric selfmonitor.CounterMetric
}
```

以下代码放在插件的 `Init` 方法中，`p` 为接收者，`context` 为传入的 `pipeline.Context`。

```go
metricsRecord := context.GetMetricRecord()
p.limitMetric = selfmonitor.NewCounterMetricAndRegister(
    metricsRecord, selfmonitor.MetricPluginDiscardedEventsTotal,
)
```

优先复用[插件指标常量](https://github.com/alibaba/loongcollector/blob/main/pkg/selfmonitor/metrics_constants_plugin.go)。同一插件实例只需注册一次，避免在每次处理事件时重复注册。

## 指标打点

每丢弃一条事件调用一次 `p.limitMetric.Add(1)`。请按指标的含义选择更新方法。

| 需要记录的值 | 接口 | 更新方法 |
| --- | --- | --- |
| 采集周期内的增量 | `CounterMetric` | `Add(int64)` |
| 当前数值 | `GaugeMetric` | `Set(float64)` |
| 耗时样本 | `LatencyMetric` | `Observe(float64)`，单位应与指标定义一致 |
| 字符串状态 | `StringMetric` | `Set(string)` |

## 指标上报

指标注册后由自监控模块采集。按[如何收集自监控指标](../../self-monitor/metrics/how-to-collect-internal-metrics.md)配置 `input_internal_metrics` 和输出插件。触发一次限流，在插件维度核对 `discarded_events_total`、采集配置名和插件标识。输出格式及指标名称前缀取决于导出方式。

## 高级功能

### 动态标签

用 `MetricVector` 按有限个标签值区分同一指标。例如，先声明一个字段，再在初始化时注册按 HTTP 状态码分组的计数器。

```go
type RequestStats struct {
    byStatus selfmonitor.CounterMetricVector
}

func (s *RequestStats) Init(record *selfmonitor.MetricsRecord) {
    s.byStatus = selfmonitor.NewCounterMetricVectorAndRegister(
        record, "responses_total", nil, []string{"status_code"},
    )
}

func (s *RequestStats) Record(status string) {
    s.byStatus.WithLabels(selfmonitor.LabelPair{
        Key: "status_code", Value: status,
    }).Add(1)
}
```

传入的标签名应与注册时一致。请避免用请求 ID、完整 URL 或原始日志作为标签值，防止指标序列随请求数增长。

## 示例

- [限流处理器](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/ratelimit/processor_rate_limit.go)统计丢弃的事件。
- [Canal 输入插件](https://github.com/alibaba/loongcollector/blob/main/plugins/input/canal/input_canal.go)分别统计多种 Binlog 事件。
