# 如何开发 Aggregator 插件

Go 聚合插件接收 `models.PipelineGroupEvents`，按分组键和刷新条件组织待发送的数据。接口定义见 [aggregator.go](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/aggregator.go)。

## Aggregator 接口定义

```go
type Aggregator interface {
    Init(Context) (int, error)
    Description() string
    Record(*models.PipelineGroupEvents, PipelineContext) error
    GetResult(PipelineContext) error
    Reset()
}
```

* `Init` 校验配置并返回刷新周期，单位为毫秒。返回 0 时沿用 `global.AggregatIntervalMs`。
* `Record` 接收事件组，达到阈值时可以通过 `ctx.Collector().CollectList` 立即提交结果。
* `GetResult` 在定时刷新和停止时提交剩余数据。它可能与 `Record` 并发执行。保护共享状态，并避免在持锁期间进行可能阻塞的提交。
* `Reset` 清除待处理状态。已交给下游的事件和切片仍可能被使用，重置时不要改写其内容。

## Aggregator 开发流程

1. 明确分组键、大小和数量阈值、最大等待时间，以及超大单条事件的处理方式。参考 [aggregator_base](https://github.com/alibaba/loongcollector/blob/main/plugins/aggregator/baseagg/aggregator_base.go)。
2. 在 `init` 中调用 [pipeline.AddAggregatorCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go)，或向 `pipeline.Aggregators` 注册返回新实例的构造函数。使用 `aggregator_` 前缀命名插件，采集配置中的 `Type` 应与注册名一致。
3. 在[经过 Go 的流水线](../../../plugins/aggregator/aggregators.md)中配置一个聚合插件，验证不同分组不会混合、空刷新不会重复发送、停止时尾批可以提交。用 `go test -race` 检查并发访问。
4. 将插件包加入[插件引用文件](how-to-custom-builtin-plugins.md)，执行 `make import_plugins` 并检查生成的导入。完成[单元测试](../../test/unit-test.md)、[E2E 测试](../../test/e2e-test.md)和 `make lint` 后，在 PR 中说明适用场景、配置方法和验证结果。
