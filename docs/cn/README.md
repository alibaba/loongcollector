# 什么是 LoongCollector

![logo](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/loongcollector-icon.png)

LoongCollector 是一个开源的可观测数据采集器，前身是 iLogtail。它可从主机、容器、应用和消息队列读取数据，经过解析、过滤和聚合后发送到指定目标。首次使用可从[采集一行主机日志](installation/quick-start.md)开始，也可以浏览[完整目录](SUMMARY.md)。

## 品牌寓意

LoongCollector 的名称取意于中国龙。标志中的两个字母 O 代表龙的双眼，寓意从不同的数据源观察系统运行状态。项目沿革见[发展历史](about/brief-history.md)。

## 核心优势

### 性能与可靠性

C++ 核心负责文件读取、流水线调度和发送。持续文件采集通过检查点保存读取进度。实际的重启恢复行为还取决于文件轮转方式、检查点目录和发送目标。

![uncompromised_performance_and_reliability](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/uncompromised_performance_and_reliability.png>)

[性能测试记录](https://alibaba.github.io/loongcollector/dev/bench/record.html)给出了特定版本和场景下的测量结果。估算资源时，请同时考虑日志大小、解析规则、配置数量和输出端的吞吐能力。

![benchmark_record](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/benchmark_records.png)

### 遥测数据

![unlimited_telemetry_data](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/unlimited_telemetry_data.png>)

[插件概览](plugins/overview.md)按日志、指标和 Span 列出插件能力。例如，通过 [Prometheus 输入](plugins/input/native/input-prometheus.md)抓取指标，通过 [HTTP 接收器](plugins/input/extended/service-http-server.md)接收 OTLP 请求。在 Kubernetes 中，还可以根据命名空间、容器名和 Pod 标签选择采集源。

### 可编程流水线

每份[采集配置](configuration/collection-config.md)包含输入和输出，按需添加处理和聚合步骤。选择插件时，需要同时检查上下游的事件类型和插件组合限制。

![unrestricted_programmable_pipeline](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/unrestricted_programmable_pipeline.png>)

| 方式 | 适用场景 | 入口 |
| --- | --- | --- |
| C++ 原生插件 | 文件读取、容器标准输出、结构化解析等 | [插件开发指南](developer-guide/plugin-development/plugin-development-guide.md) |
| Go 扩展插件 | 扩展数据源、处理逻辑和输出协议 | [Go 数据模型](developer-guide/data-model-golang.md) |
| SPL | 用表达式组合字段提取、转换和过滤操作 | [SPL 处理插件](plugins/processor/spl/processor-spl-native.md) |

### 配置管理与自监控

单机可通过本地文件管理采集配置。需要集中管理时，可单独部署兼容的 [ConfigServer](config-server/usage-instructions.md)，由采集器通过心跳获取变更。

![config_server](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/config_server.png>)

通过[自监控指标](developer-guide/self-monitor/metrics/how-to-collect-internal-metrics.md)观察吞吐、积压和资源占用，结合[运行日志](configuration/logging.md)排查配置加载和发送问题。

![self_monitor](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/self_monitor.png>)

## 核心场景

![not_only_agent](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/not_only_agent.png>)

- **节点采集**。在主机上运行进程，或通过 [Kubernetes DaemonSet](installation/start-with-k8s.md) 在每个目标节点运行采集器，就近处理日志和指标。
- **集中接收**。在服务节点上接收其他进程发送的遥测数据。部署多个副本时，需规划请求分发、抓取任务分配和状态存储，避免重复采集。
- **消息队列消费**。通过 [Kafka 输入](plugins/input/extended/service-kafka.md)读取消息，按数据格式解码，处理后写入下游系统。

## 快速开始

按[快速开始](installation/quick-start.md)下载、校验并解压 Linux 安装包。进入解压目录，检查[运行库](installation/os.md)，将以下配置保存为 `conf/continuous_pipeline_config/local/file_simple.yaml`。`FilePaths` 只允许配置一个路径。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./simple.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(.*)$'
    Keys:
      - message
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

在同一目录写入一条日志，再启动采集器。

```bash
printf '%s\n' 'Hello, LoongCollector!' >> simple.log
./loongcollector
```

看到输出字段 `"message":"Hello, LoongCollector!"` 后，按 Ctrl+C 停止进程。也可使用 [Docker](installation/start-with-container.md) 运行，或[从源码编译](installation/sources/build.md)。

## 路线图

查看[发布记录](installation/release-notes/release-notes.md)了解已发布的能力。开发中的需求和设计方案可在 [Issues](https://github.com/alibaba/loongcollector/issues) 和 [Discussions](https://github.com/alibaba/loongcollector/discussions) 跟踪。

## 贡献

- [贡献指南](contributing/CONTRIBUTING.md)
- [开发者](contributing/developer.md)
- [社区成就](contributing/achievement.md)

## 我们的用户

社区成员分享了不同环境下的使用经验，参见[入门与案例](awesome-loongcollector/awesome-loongcollector-getting-started.md)。

## 许可证

LoongCollector 采用 [Apache License 2.0](about/license.md)。

## 联系我们

请通过 [GitHub Issues](https://github.com/alibaba/loongcollector/issues) 反馈缺陷，通过 [GitHub Discussions](https://github.com/alibaba/loongcollector/discussions) 讨论用法和方案。提交问题时请附版本、平台、脱敏配置以及复现步骤。

- 微信公众号「阿里云可观测」
- [哔哩哔哩](https://space.bilibili.com/630680534)
- [知乎专栏](https://www.zhihu.com/column/c_1533139823409270785)

![chatgroup](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/chatgroup/chatgroup.png)
