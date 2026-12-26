# 开源插件开发引导

## 了解 LoongCollector 插件

LoongCollector 插件的实现原理、整体架构、系统设计等介绍，请参考[插件系统](../../principle/plugin-system.md)。

## 原生插件开发流程（C++ 语言）

1. 参照[贡献指南](../../contributing/CONTRIBUTING.md)说明使用场景、事件类型、配置和平台要求。新插件应先与社区讨论设计。
2. 实现接口并在注册表中注册，参见[原生 Input 插件](native-plugins/how-to-write-native-input-plugins.md)、[原生 Flusher 插件](native-plugins/how-to-write-native-flusher-plugins.md)和[插件配置项基本原则](extended-plugins/principles-of-plugin-configuration.md)。
3. [编译](../../installation/sources/build.md)后完成[单元测试](../test/unit-test.md)与 [E2E 测试](../test/e2e-test.md)。核对启动、更新、停止和错误恢复，再提交 PR。

## 扩展插件开发流程（Go 语言）

1. 根据[事件模型](../data-model-golang.md)和插件职责选择 [pkg/pipeline](https://github.com/alibaba/loongcollector/tree/main/pkg/pipeline) 中对应的接口。
2. 在 `init` 函数中调用 [Add*Creator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go) 注册插件工厂。每次创建实例时独立初始化默认值。
3. 在 [plugins.yml](https://github.com/alibaba/loongcollector/blob/main/plugins.yml) 的 `plugins.common`、`plugins.linux` 或 `plugins.windows` 中添加导入。执行 `make import_plugins` 检查生成的文件，避免直接编辑 `plugins/all` 下的生成代码。
4. 按[开发环境](../development-environment.md)说明构建并联调，补充测试并执行 `make lint`。参考 [Logger 接口](plugin-debug/logger-api.md)和[自监控指标接口](plugin-debug/plugin-self-monitor-guide.md)实现可观测性。
5. 提交 PR 并附上验证方式和结果。

各类接口和构建方法见以下文档。

* [如何开发扩展 Input 插件](extended-plugins/how-to-write-input-plugins.md)
* [如何开发扩展 Processor 插件](extended-plugins/how-to-write-processor-plugins.md)
* [如何开发扩展 Aggregator 插件](extended-plugins/how-to-write-aggregator-plugins.md)
* [如何开发扩展 Flusher 插件](extended-plugins/how-to-write-flusher-plugins.md)
* [如何开发扩展 Extension 插件](extended-plugins/how-to-write-extension-plugins.md)
* [插件配置项基本原则](extended-plugins/principles-of-plugin-configuration.md)
* [如何开发外部私有插件](extended-plugins/how-to-write-external-plugins.md)
* [如何自定义构建产物中默认包含的插件](extended-plugins/how-to-custom-builtin-plugins.md)

## 文档撰写流程

可以参考[如何生成插件文档](plugin-docs/how-to-generate-plugin-docs.md)生成初稿，再按[插件文档规范](plugin-docs/plugin-doc-templete.md)核对参数、默认值、版本和示例输出。在中英文分类页、[插件概览](../../plugins/overview.md)及[文档目录](../../SUMMARY.md)补充对应链接，并检查两种语言的页面路径和顺序。
