# 输出插件

输出插件（Flusher）位于采集配置末端，负责将聚合后的 **Event / EventGroup** 写出到下游：日志服务、消息队列、时序库、搜索与分析引擎、本地文件或标准输出等。**每个采集配置**必须至少配置 **一个** Flusher；也可配置 **多个** Flusher，实现**一条数据**多路投递。

LoongCollector 提供两类输出插件：

- **原生输出插件（C++）**：在采集器核心中运行，支持原生路由。
- **扩展输出插件（Golang）**：由插件运行时加载，易于对接开源与自建系统，功能覆盖面广。

## 插件类型介绍

### 原生插件

原生 Flusher 采用 C++ 实现，常见特点：

- 与主进程共享运行时，可直接发送原生流水线中的数据。
- 适合云上默认写入（如 `flusher_sls`）、调试丢弃（`flusher_blackhole`）、本地落盘（`flusher_file`）、Kafka C++ 实现（`flusher_kafka_native`）等
- 全原生流程可使用[多 Flusher 路由](native/router.md)。在输出插件中设置 `Match`，无需注册名为 `router` 的插件。

| 名称 | 提供方 | 功能简介 |
| --- | --- | --- |
| `flusher_blackhole`<br>[黑洞](native/flusher-blackhole.md) | SLS 官方 | 丢弃事件，常用于压测或占位。 |
| `flusher_file`<br>[本地文件](native/flusher-file.md) | SLS 官方 | 将数据写入本地文件（如自监控指标落盘）。 |
| `flusher_kafka_native`<br>[Kafka](native/flusher-kafka.md) | [ChaoEcho](https://github.com/ChaoEcho) | 使用 C++ 实现将数据输出到 Kafka。 |
| `flusher_sls`<br>[SLS](native/flusher-sls.md) | SLS 官方 | 将数据写入阿里云日志服务（SLS）。 |

上表按插件 **Type** 字典序排列。

### 扩展插件

扩展 Flusher 基于 Golang 实现，特点包括：

- 支持 HTTP、ClickHouse、Doris、Elasticsearch、Kafka、Loki、OTLP、Prometheus Remote Write 和 Pulsar 等。
- 参数与批处理、重试、认证等多在各篇文档中单独说明，需按目标系统调优
- 与 **扩展机制**（如 `ext_basicauth`、`ext_request_breaker` 等）组合使用时，见 [插件概览 - 扩展](../overview.md#扩展)

| 名称 | 提供方 | 功能简介 |
| --- | --- | --- |
| `flusher_aliyun_datahub`<br>[DataHub](extended/flusher-aliyun-datahub.md) | 社区<br>[panjx](https://github.com/panjxhhhhh) | 将采集到的数据写入阿里云数据总线 DataHub。 |
| `flusher_aliyun_odps`<br>[ODPS](extended/flusher-aliyun-odps.md) | 社区<br>[panjx](https://github.com/panjxhhhhh) | 将采集到的数据写入阿里云 MaxCompute（ODPS）。 |
| `flusher_clickhouse`<br>[ClickHouse](extended/flusher-clickhouse.md) | 社区<br>[kl7sn](https://github.com/kl7sn) | 写入 ClickHouse。 |
| `flusher_doris`<br>[Apache Doris](extended/flusher-doris.md) | 社区 | Stream Load 写入 Apache Doris。 |
| `flusher_elasticsearch`<br>[ElasticSearch](extended/flusher-elasticsearch.md) | 社区<br>[joeCarf](https://github.com/joeCarf) | 写入 Elasticsearch。 |
| `flusher_http`<br>[HTTP](extended/flusher-http.md) | 社区<br>[snakorse](https://github.com/snakorse) | 以 HTTP 方式推送到自定义后端。 |
| `flusher_kafka_v2`<br>[Kafka V2](extended/flusher-kafka-v2.md) | 社区<br>[shalousun](https://github.com/shalousun) | 输出到 Kafka，优先推荐。 |
| `flusher_loki`<br>[Loki](extended/flusher-loki.md) | 社区<br>[abingcbc](https://github.com/abingcbc) | 推送到 Grafana Loki。 |
| `flusher_otlp`<br>[OTLP](extended/flusher-otlp.md) | 社区<br>[liuhaoyang](https://github.com/liuhaoyang) | 将日志、指标和链路发送到 OTLP 后端。 |
| `flusher_prometheus`<br>[Prometheus](extended/flusher-prometheus.md) | 社区 | Remote Write 写入 Prometheus 兼容时序库。 |
| `flusher_pulsar`<br>[Pulsar](extended/flusher-pulsar.md) | 社区<br>[shalousun](https://github.com/shalousun) | 写入 Apache Pulsar。 |
| `flusher_stdout`<br>[标准输出/文件](extended/flusher-stdout.md) | SLS 官方 | 标准输出或文件，便于本地调试与排障。 |

上表按插件 **Type** 字典序排列。完整稳定性等级与其他交叉引用仍以 [插件概览](../overview.md) 为准。

## 插件特性对比

| 特性 | 原生 Flusher | 扩展 Flusher |
| --- | --- | --- |
| 实现语言 | C++ | Golang |
| 典型用途 | 默认上云、路由、本地文件/黑洞、C++ Kafka | 开源栈与自定义 HTTP/SDK 对接 |
| 加载方式 | 核心内建 | 插件运行时动态加载 |
| 按 `Match` 分流 | 仅限全原生流程 | 不支持 |

## 使用说明

- 每条[采集配置](../../configuration/collection-config.md)的 `flushers` 列表至少包含一项。投递前请核对事件类型和目标端支持的编码。
- 使用 Go 输入、Go 处理插件或 Go 输出插件时，原生输出只允许一个 `flusher_sls`。例如 `service_mock` 可以接 `flusher_stdout`，不能直接接 `flusher_file`。
- 同一条 Go 发送链路配置了多个输出时，框架会先等待所有输出就绪，再依次调用。一个输出长期未就绪可能阻塞同一链路的其他输出。插件的 `Export` 返回错误时，框架不会自动重发整个批次。请逐个核对插件的重试和队列设置。
- 全原生流程可通过各输出插件的 [`Match`](native/router.md) 按事件类型或组标签分流。
- 写入 SLS 前请配置凭证。HTTP 类输出的认证和熔断选项见[扩展](../overview.md#扩展)。

## 选型建议

1. **写入阿里云 SLS**：优先使用原生 `flusher_sls`，并正确配置 Endpoint、Project、Logstore（及 `TelemetryType` 等）。
2. **本地调试或 CI**：使用 `flusher_stdout` 观察序列化结果；仅需吞吐压测、不需下游时使用 `flusher_blackhole`。
3. **Kafka**：新部署优先评估 `flusher_kafka_v2`。纯原生流水线可选用 C++ 插件 `flusher_kafka_native`。
4. **ClickHouse / Doris / ES / Loki / Pulsar / HTTP / OTLP / Prometheus**：选用对应扩展 Flusher，并按目标系统的批大小、重试、TLS、认证段落逐项配置。
5. **多路投递**。核对每个输出插件的匹配条件，避免多个规则同时命中造成意外重复写入。旧 Kafka 配置见[迁移说明](extended/flusher-kafka.md)。
