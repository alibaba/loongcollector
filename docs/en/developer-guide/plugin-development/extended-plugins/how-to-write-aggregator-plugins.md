# Write a Go aggregator

A Go aggregator receives `models.PipelineGroupEvents` and prepares batches for delivery based on grouping keys and flush conditions. See [aggregator.go](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/aggregator.go) for the interface.

## Aggregator interface

```go
type Aggregator interface {
    Init(Context) (int, error)
    Description() string
    Record(*models.PipelineGroupEvents, PipelineContext) error
    GetResult(PipelineContext) error
    Reset()
}
```

* `Init` validates the configuration and returns a flush interval in milliseconds. A return value of 0 selects `global.AggregatIntervalMs`.
* `Record` accepts event groups. On reaching a threshold, it can submit results immediately through `ctx.Collector().CollectList`.
* `GetResult` submits remaining data on scheduled flushes and at shutdown. It can run concurrently with `Record`. Protect shared state and avoid holding locks during potentially blocking submissions.
* `Reset` clears pending state. Downstream components may still be using events and slices you submitted. Leave their contents unchanged during reset.

## Develop an aggregator

1. Define the grouping key, size and count thresholds, maximum wait time, and handling of an oversized individual event. See [aggregator_base](https://github.com/alibaba/loongcollector/blob/main/plugins/aggregator/baseagg/aggregator_base.go).
2. In `init`, call [pipeline.AddAggregatorCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go) or register a constructor in `pipeline.Aggregators` that returns a fresh instance. Prefix the plugin name with `aggregator_`. Use the registered name as the collection configuration's `Type`.
3. Configure one aggregator in a [pipeline that delivers through Go](../../../plugins/aggregator/aggregators.md). Check that groups stay separate, empty flushes do not resend data, and the final batch can be submitted at shutdown. Run `go test -race` to detect data races.
4. Add the package to the [plugin manifest](how-to-custom-builtin-plugins.md), run `make import_plugins`, and check the generated imports. Run the [unit tests](../../test/unit-test.md), [end-to-end tests](../../test/e2e-test.md), and `make lint`. In the pull request, describe when to use the plugin, how to configure it, and what you verified.
