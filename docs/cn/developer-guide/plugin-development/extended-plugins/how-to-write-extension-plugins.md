# 如何开发 Extension 插件

扩展插件为同一条 Go 流水线中的其他插件提供可复用的能力，例如 HTTP 客户端鉴权和数据编码。

## Extension 接口定义

```go
type Extension interface {
    Description() string
    Init(Context) error
    Stop() error
}
```

除 [Extension](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extension.go) 外，插件还需实现调用方所需的业务接口。例如 [ext_basicauth](https://github.com/alibaba/loongcollector/blob/main/plugins/extension/basicauth/basicauth.go) 实现了 [ClientAuthenticator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/authenticator.go)。

调用方通过 `ctx.GetExtension(name, cfg)` 获取 `(pipeline.Extension, error)`，先处理错误，再使用带布尔返回值的类型断言检查业务接口。[查找逻辑](https://github.com/alibaba/loongcollector/blob/main/pluginmanager/context_imp.go) 如下。

* 找到已注册的实例时直接返回该实例。
* 若名称包含 `/`，例如 `ext_basicauth/user1`，必须在 `extensions` 下预先声明同名实例。找不到时返回错误。
* 使用不含 `/` 的类型名且没有匹配实例时，插件管理器可根据传入的 `cfg` 创建实例。以 `flusher_http` 为例，内联鉴权参数放在 `Authenticator.Options` 中。

## Extension 开发

1. 在 `Init` 中校验配置并初始化资源，在 `Stop` 中释放资源。为可能被多个调用方共用的状态提供并发保护。
2. 在 `init` 中调用 [pipeline.AddExtensionCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go)，或向 `pipeline.Extensions` 注册返回新实例的构造函数。使用 `ext_` 前缀命名插件，采集配置中的 `Type` 应与注册名一致。
3. 按[基础认证示例](../../../plugins/extension/ext-basicauth.md)分别验证内联配置、引用命名实例、实例名错误和业务接口不匹配的情况。避免将凭证写入日志。
4. 将插件包加入[插件引用文件](how-to-custom-builtin-plugins.md)，执行 `make import_plugins` 并检查生成的导入。完成[单元测试](../../test/unit-test.md)、[E2E 测试](../../test/e2e-test.md)和 `make lint` 后，在 PR 中说明适用场景、配置方法和验证结果。
