# 聚合

聚合插件将事件组成批次，减少发送请求数。只有经过 Go 发送链路的采集配置才能设置 `aggregators`，要么省略此项，要么指定一个聚合插件。显式设置 `aggregators: []` 会导致配置加载失败。

* 使用 Go 输入、处理或输出插件时，可以配置聚合插件。未配置时，默认使用[上下文聚合](aggregator-context.md)。
* 全部使用原生插件时，批处理由输出插件负责。请省略 `aggregators`，即使空数组也会导致配置加载失败。原生输出支持的批处理选项见各[输出插件](../flusher/flushers.md)。
* Go 链路可以连接一个原生 [`flusher_sls`](../flusher/native/flusher-sls.md)。其他原生输出不能接在 Go 链路之后。

例如，`input_file` 直接写入 `flusher_sls` 时应使用 SLS 的批处理配置。在两者之间加入 Go 处理插件 `processor_regex` 后，才可以配置 Go 聚合插件。
