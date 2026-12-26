# 如何开发 Input 插件

Go 输入插件通过 `PipelineContext.Collector()` 提交事件。按周期拉取数据时实现 `MetricInput`，持续监听连接或接收推送时实现 `ServiceInput`。接口名称描述调度方式，两者都能产生多种事件。接口定义见 [input.go](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/input.go)。

## MetricInput

```go
type MetricInput interface {
    Init(Context) (int, error)
    Description() string
    Read(PipelineContext) error
}
```

`Init` 负责校验配置并返回采集间隔（毫秒）。返回正数时使用该值，返回 0 时先读取插件的 `IntervalMs`，未设置时使用 `global.InputIntervalMs`。每次调度调用 `Read`，通过 `ctx.Collector().Collect(group, events...)` 或 `CollectList` 提交事件。为外部请求设置超时，避免一次采集长期阻塞后续调度。

当前[定时器](https://github.com/alibaba/loongcollector/blob/main/pluginmanager/plugin_runner_helper.go)会从间隔中扣除本次 `Read` 的耗时，耗时达到或超过间隔时立即开始下一轮。首次随机等待或两轮间等待时收到停止信号，定时器仍会再调用一次 `Read` 后退出。请确保重复调用不会造成重复写入或其他副作用，并为停止时的请求预留时间。

## MetricInput 开发流程

1. 明确数据源、周期、事件类型和时间戳单位。参考 [metric_mock](https://github.com/alibaba/loongcollector/blob/main/plugins/input/mock/input_mock.go) 的 `Read`，用纳秒时间戳构造指标。需要采集日志时也可以参考 [InputContainer](https://github.com/alibaba/loongcollector/blob/main/pluginmanager/self_telemetry_container_config.go)。
2. 在 `init` 中调用 [pipeline.AddMetricCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go)，或向 `pipeline.MetricInputs` 注册返回新实例的构造函数。使用 `metric_` 前缀命名插件，采集配置中的 `Type` 应与注册名一致。
3. 覆盖首次调度、空结果、请求超时和多次采集。用 [metric_mock 配置](../../../plugins/input/extended/metric-mock.md)对照检查输出和标签。
4. 将插件包加入[插件引用文件](how-to-custom-builtin-plugins.md)，执行 `make import_plugins` 并检查生成的导入。完成[单元测试](../../test/unit-test.md)、[E2E 测试](../../test/e2e-test.md)和 `make lint` 后，在 PR 中说明适用场景、配置方法和验证结果。

## ServiceInput

```go
type ServiceInput interface {
    Init(Context) (int, error)
    Description() string
    StartService(PipelineContext) error
    Stop() error
}
```

`Init` 返回的间隔不参与调度。框架在独立协程中调用 `StartService`。插件可以在其中持续工作，也可以启动自己的协程。快速重载时 `Stop` 可能先于 `StartService` 执行。请同步保护启动和停止状态，确保已停止的实例不会再启动，参见[外部插件示例](how-to-write-external-plugins.md)。`Stop` 应通知任务退出、解除阻塞的读写、关闭连接并等待后台协程结束。返回后不要继续向旧流水线提交事件。

## ServiceInput 开发流程

1. 参考 [service_example.go](https://github.com/alibaba/loongcollector/blob/main/plugins/input/example/service_example.go) 实现输入服务。启动失败时，清理已经创建的资源并返回错误。
2. 在 `init` 中调用 [pipeline.AddServiceCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go)，或向 `pipeline.ServiceInputs` 注册返回新实例的构造函数。使用 `service_` 前缀命名插件，采集配置中的 `Type` 应与注册名一致。
3. 验证服务启动、正常输入、断开重连、未收到数据时停止和配置重载。使用检查点时应验证重启后的恢复位置。完整代码参见[如何开发外部私有插件](how-to-write-external-plugins.md)。
4. 将插件包加入[插件引用文件](how-to-custom-builtin-plugins.md)，执行 `make import_plugins` 并检查生成的导入。完成[单元测试](../../test/unit-test.md)、[E2E 测试](../../test/e2e-test.md)和 `make lint` 后，在 PR 中说明适用场景、配置方法和验证结果。

## 依赖与仓库命名

代码托管在 `alibaba/loongcollector`。Go 包仍按模块路径导入，例如 `github.com/alibaba/ilogtail/pkg/pipeline` 和 `github.com/alibaba/ilogtail/pkg/models`。
