# 如何编写 Subscriber 插件

订阅器（Subscriber）在端到端测试中读取 LoongCollector 发送的数据，供断言步骤验证。测试新输出插件时，先检查[现有订阅器](https://github.com/alibaba/loongcollector/tree/main/test/engine/setup/subscriber)是否能从目标后端读取数据。

## Subscriber 接口定义

[接口定义](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/subscriber/subscriber.go)如下。

```go
type Subscriber interface {
    doc.Doc
    Name() string
    Stop() error
    GetData(sql string, startTime int32) ([]*Batch, error)
    FlusherConfig() string
}
```

- `doc.Doc` 要求实现 `Description() string`。`Name` 返回订阅器名。
- `GetData` 执行查询并返回观测结果。每个 [`Batch`](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/subscriber/observation.go) 包含标签和多条记录。用 `[]Field` 保存字段顺序和重复键。后端提供时间戳时，将其转换成 Unix 纳秒。gRPC 订阅器还实现了 `GetEventData`，供直接检查事件模型的步骤使用。
- `FlusherConfig` 返回对应的 `flushers` 配置片段。地址必须能从运行 LoongCollector 的容器中访问。
- `Stop` 停止接收数据并释放连接和监听端口。需要主动监听的订阅器可在创建函数中启动服务。

## Subscriber 开发流程

1. 在 `test/engine/setup/subscriber/` 下新建 Go 文件，实现上述接口。参考 [gRPC 订阅器](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/subscriber/grpc.go)的默认值、服务启动和清理逻辑。
2. 在 `init` 中调用 `RegisterCreator(name, creator)`。`Creator` 的签名是 `func(spec map[string]interface{}) (Subscriber, error)`。解析传入的 YAML 配置、检查必填字段并返回可用的实例。通过 `doc.Register` 注册说明。
3. 在测试用例的 `case.feature` 中引用注册名。下例使用内置 gRPC 订阅器，`subcribe` 的拼写与[步骤注册](https://github.com/alibaba/loongcollector/blob/main/test/engine/steps.go)一致。

    ```gherkin
    Given subcribe data from {grpc} with config
    """
    Address: ":9000"
    """
    ```

4. 添加采集配置、数据生成和断言步骤，按 [E2E 测试](e2e-test.md)运行该用例，确认能读到预期字段且测试退出后端口已释放。
