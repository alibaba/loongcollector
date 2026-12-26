# 产品优势

LoongCollector 将 C++ 采集核心、Go 扩展插件和 SPL 处理能力组合在同一条流水线中。选型时，可以用一条有代表性的日志或一组真实的指标，在相同输入和输出条件下检查以下能力。

| 大类 | 检查项 | LoongCollector 的实现与验证方法 |
| --- | --- | --- |
| 采集能力 | 日志 | [文件输入](../plugins/input/native/input-file.md)支持文件轮转、多行合并和容器发现。`FilePaths` 只允许配置一个路径，可用通配符匹配多个文件。 |
| 采集能力 | 容器 | [容器标准输出](../plugins/input/native/input-container-stdio.md)可按命名空间、Pod、容器名或标签筛选，在组标签中保留所需的元数据。 |
| 采集能力 | 指标与链路 | 通过 [Prometheus](../plugins/input/native/input-prometheus.md) 抓取指标，也可通过 [OTLP](../plugins/input/extended/service-otlp.md) 接收遥测数据。请检查输出插件支持的事件类型。 |
| 性能与可靠性 | 吞吐量与资源 | 在目标主机上测量 CPU、内存、积压和实际写入量。对比方法见[容器采集性能测试](../benchmark/performance-compare-with-filebeat.md)。 |
| 性能与可靠性 | 重启恢复 | 给检查点提供可写且持久的[数据目录](../installation/loongcollector-dir.md)，用带序号的测试日志检查重启和轮转前后的采集连续性。 |
| 可编程能力 | 插件与处理语法 | 可开发 [C++ 或 Go 插件](../developer-guide/plugin-development/plugin-development-guide.md)，也可用 [SPL](../plugins/processor/spl/processor-spl-native.md) 配置日志处理规则。 |
| 管控 | 本地与集中管理 | 持续采集配置支持本地热加载。可对接 [ConfigServer](../config-server/usage-instructions.md) 集中分发配置。 |
| 管控 | Kubernetes 部署 | 通过 [DaemonSet](../installation/start-with-k8s.md) 在节点上部署，用 ConfigMap 分发配置。可先验证测试容器的输出，再放宽筛选条件。 |

其他采集工具使用不同的配置模型。对照 [Fluent Bit 的数据流水线](https://docs.fluentbit.io/manual/concepts/data-pipeline)、[OpenTelemetry Collector 的组件](https://opentelemetry.io/docs/collector/)和 [Vector 的数据流模型](https://vector.dev/docs/introduction/concepts/)时，建议逐项核对协议、字段类型、过滤规则、重试与持久化方式。
