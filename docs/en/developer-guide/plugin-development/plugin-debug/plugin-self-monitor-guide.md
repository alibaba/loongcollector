# Self-monitoring API for Go plugins

Go plugins define and register metrics through `pkg/selfmonitor`. See the [interfaces](https://github.com/alibaba/loongcollector/blob/main/pkg/selfmonitor/metrics_type.go) for metric types and the [metric vector implementation](https://github.com/alibaba/loongcollector/blob/main/pkg/selfmonitor/metrics_vector_imp.go) for constructors. The snippets below use the module paths in the repository's `go.mod`.

```go
import "github.com/alibaba/ilogtail/pkg/selfmonitor"
```

## Create metrics

Store metrics in the plugin struct. In `Init`, get the current plugin's metric record with `pipeline.Context.GetMetricRecord()` and register the metrics. For example, a rate limiter needs to count discarded events.

```go
type ProcessorRateLimit struct {
    // Other fields omitted
    limitMetric selfmonitor.CounterMetric
}
```

Place the following code in the plugin's `Init` method. Here, `p` is the receiver and `context` is the `pipeline.Context` argument.

```go
metricsRecord := context.GetMetricRecord()
p.limitMetric = selfmonitor.NewCounterMetricAndRegister(
    metricsRecord, selfmonitor.MetricPluginDiscardedEventsTotal,
)
```

Reuse [plugin metric constants](https://github.com/alibaba/loongcollector/blob/main/pkg/selfmonitor/metrics_constants_plugin.go) where possible. Register each metric once per plugin instance, outside the event processing loop.

## Record measurements

Call `p.limitMetric.Add(1)` for each dropped event. Choose an update method that matches the quantity you want to measure.

| Quantity | Interface | Update method |
| --- | --- | --- |
| Increase during a collection interval | `CounterMetric` | `Add(int64)` |
| Current value | `GaugeMetric` | `Set(float64)` |
| Duration sample | `LatencyMetric` | `Observe(float64)` in the unit specified by the metric definition |
| String status | `StringMetric` | `Set(string)` |

## Export metrics

The self-monitoring module collects registered metrics. Follow [Collect internal metrics](../../self-monitor/metrics/how-to-collect-internal-metrics.md) to configure `input_internal_metrics` and an output. Trigger rate limiting and check `discarded_events_total`, the collection configuration name, and the plugin identifier at the plugin level. The export method determines the output format and metric name prefix.

## Advanced features

### Dynamic labels

Use a `MetricVector` to distinguish series of one metric by a bounded set of label values. For example, declare a field and register a counter grouped by HTTP status code during initialization.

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

Use the same label names you registered. Avoid request IDs, full URLs, or raw logs as label values to prevent the number of series from growing with request volume.

## Example

- The [rate limiter](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/ratelimit/processor_rate_limit.go) counts discarded events.
- The [Canal input](https://github.com/alibaba/loongcollector/blob/main/plugins/input/canal/input_canal.go) counts several binlog event types separately.
