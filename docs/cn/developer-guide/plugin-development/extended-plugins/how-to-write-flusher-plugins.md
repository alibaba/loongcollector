# 如何开发 Flusher 插件

Go 输出插件接收聚合后的事件组，并负责按目标协议编码和发送。接口定义见 [flusher.go](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/flusher.go)。

## Flusher 接口定义

```go
type Flusher interface {
    Init(Context) error
    Description() string
    IsReady(projectName string, logstoreName string, logstoreKey int64) bool
    SetUrgent(flag bool)
    Stop() error
    Export([]*models.PipelineGroupEvents, PipelineContext) error
}
```

* `Init` 校验目标地址和配置，初始化连接、编码器和鉴权扩展。`Description` 返回简短说明。
* `IsReady` 检查能否接收下一批数据。正常运行时，[插件管理器](https://github.com/alibaba/loongcollector/blob/main/pluginmanager/plugin_runner_runtime.go) 等待同一流程中的所有 Go 输出都就绪，才依次调用各自的 `Export`。一个输出长期未就绪会阻塞其他输出。
* `Export` 可能收到多个事件组。请遍历所有事件，避免改写其他输出也会读取的数据。返回错误会触发错误日志，框架不会仅凭这个错误自动重发整批数据。需要重试时，请明确超时、退避、次数上限和重复写入处理方式。
* `SetUrgent` 表示当前实例即将停止。停止单条流水线时，参数 `true` 表示移除，`false` 可用于重载。停止全部流水线也可能传入 `true`，请勿据此判断进程是否退出。框架之后仍可能调用 `IsReady` 和 `Export` 发送剩余数据，请在 `Stop` 中完成刷新，再释放连接、计时器和后台协程。

## Flusher 开发

1. 选择[转换协议](../../log-protocol/converter.md)，说明支持的事件类型及不支持的类型如何处理。参考 [flusher_stdout](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/stdout/flusher_stdout.go) 和 [flusher_http](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/http/flusher_http.go)。
2. 在 `init` 中调用 [pipeline.AddFlusherCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go)，或向 `pipeline.Flushers` 注册返回新实例的构造函数。使用 `flusher_` 前缀命名插件，采集配置中的 `Type` 应与注册名一致。
3. 用本地接收端核对请求头、编码、批次大小和数据内容，覆盖超时、部分失败、持续未就绪、停止和重启等情况。
4. 将插件包加入[插件引用文件](how-to-custom-builtin-plugins.md)，执行 `make import_plugins` 并检查生成的导入。完成[单元测试](../../test/unit-test.md)、[E2E 测试](../../test/e2e-test.md)和 `make lint` 后，在 PR 中说明适用场景、配置方法和验证结果。
