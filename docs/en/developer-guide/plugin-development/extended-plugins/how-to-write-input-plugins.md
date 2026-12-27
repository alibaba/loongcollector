# Write a Go input

Go inputs submit events through `PipelineContext.Collector()`. Implement `MetricInput` for periodic polling or `ServiceInput` for connections and push-based sources. These interfaces describe scheduling. Both can emit multiple event types. See [input.go](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/input.go) for their definitions.

## MetricInput

```go
type MetricInput interface {
    Init(Context) (int, error)
    Description() string
    Read(PipelineContext) error
}
```

`Init` validates configuration and returns the collection interval in milliseconds. A positive value takes precedence. For 0, the scheduler uses the plugin's `IntervalMs` or, if unset, `global.InputIntervalMs`. Each scheduled call to `Read` submits events through `ctx.Collector().Collect(group, events...)` or `CollectList`. Set timeouts on external requests so that one read cannot block future collection indefinitely.

The [timer](https://github.com/alibaba/loongcollector/blob/main/pluginmanager/plugin_runner_helper.go) subtracts the time spent in `Read` from the interval. If the call takes at least one full interval, the next cycle starts immediately. If the timer receives a stop signal during the initial random delay or between cycles, it calls `Read` once more before exiting. Make sure repeated calls cannot cause duplicate writes or other side effects. Allow time for the final request during shutdown.

## Develop a MetricInput

1. Define the source, interval, event types, and timestamp units. See how [metric_mock](https://github.com/alibaba/loongcollector/blob/main/plugins/input/mock/input_mock.go) implements `Read` and creates metrics with nanosecond timestamps. For logs, see [InputContainer](https://github.com/alibaba/loongcollector/blob/main/pluginmanager/self_telemetry_container_config.go).
2. In `init`, call [pipeline.AddMetricCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go) or register a constructor in `pipeline.MetricInputs` that returns a fresh instance. Prefix the plugin name with `metric_` and set `Type` to the registered name.
3. Test initial scheduling, empty results, request timeouts, and repeated reads. Compare output and tags with the [metric_mock configuration](../../../plugins/input/extended/metric-mock.md).
4. Add the package to the [plugin manifest](how-to-custom-builtin-plugins.md), run `make import_plugins`, and check the generated imports. Run the [unit tests](../../test/unit-test.md), [end-to-end tests](../../test/e2e-test.md), and `make lint`. In the pull request, describe when to use the plugin, how to configure it, and what you verified.

## ServiceInput

```go
type ServiceInput interface {
    Init(Context) (int, error)
    Description() string
    StartService(PipelineContext) error
    Stop() error
}
```

The scheduler ignores the interval returned by `Init`. The framework calls `StartService` in a separate goroutine. The plugin can run there or start its own goroutines. On a quick reload, `Stop` may run before `StartService`. Synchronize the start and stop state so a stopped instance cannot start later. See the [external plugin example](how-to-write-external-plugins.md). In `Stop`, signal tasks to exit, unblock reads and writes, close connections, and wait for background goroutines to finish. Do not submit events to the old pipeline after returning.

## Develop a ServiceInput

1. Use [service_example.go](https://github.com/alibaba/loongcollector/blob/main/plugins/input/example/service_example.go) as a reference. If startup fails, release any resources already acquired and return an error.
2. In `init`, call [pipeline.AddServiceCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go) or register a constructor in `pipeline.ServiceInputs` that returns a fresh instance. Prefix the plugin name with `service_` and set `Type` to the registered name.
3. Test startup, normal input, disconnects and reconnects, shutdown while idle, and configuration reloads. If you use checkpoints, verify the resume position after a restart. See [Develop a private plugin outside the repository](how-to-write-external-plugins.md) for a complete implementation.
4. Add the package to the [plugin manifest](how-to-custom-builtin-plugins.md), run `make import_plugins`, and check the generated imports. Run the [unit tests](../../test/unit-test.md), [end-to-end tests](../../test/e2e-test.md), and `make lint`. In the pull request, describe when to use the plugin, how to configure it, and what you verified.

## Dependency and repository names

The code is hosted at `alibaba/loongcollector`. Continue importing Go packages by their module paths, such as `github.com/alibaba/ilogtail/pkg/pipeline` and `github.com/alibaba/ilogtail/pkg/models`.
