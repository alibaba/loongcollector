# 扩展

扩展插件为 Go 插件提供鉴权、编解码、筛选或熔断能力。纯原生流水线应省略 `extensions`。根据使用方支持的参数，选择下面一种方式配置扩展。

* **内联配置**。在使用方填写 `Type`，将参数放入同级的 `Options` 对象。例如，`FlushInterceptor.Type` 为 `ext_groupinfo_filter` 时，在 `FlushInterceptor.Options` 中设置过滤条件。
* **命名引用**。在顶层 `extensions` 数组中声明 `Type: 类型/名称`，参数与 `Type` 同级。在使用方引用相同的全名。找不到命名实例会报错，找到后直接使用该实例，不合并引用处的 `Options`。

仅在顶层声明扩展不会改变投递行为。请勿用未命名的类型引用顶层配置，使用方可能另行创建一个没有预期参数的实例。以[组信息筛选](ext-groupinfo-filter.md)为例，未设置条件的实例会放行所有事件组。

* [Basic Auth](ext-basicauth.md) 为支持该扩展的请求提供身份认证。
* [解码器](ext-default-decoder.md) 与[编码器](ext-default-encoder.md)负责协议转换。
* [数据筛选](ext-groupinfo-filter.md) 按事件组信息选择数据。
* [请求熔断](ext-request-breaker.md) 在连续请求失败时限制后续请求。

配置前请核对[插件概览](../overview.md)和具体输入或输出插件支持的扩展类型。
