# What is LoongCollector?

![logo](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/loongcollector-icon.png)

LoongCollector is a fast, reliable, and programmable data collector designed for the next generation of observability pipelines. It grew out of iLogtail, an open source project from the Alibaba Cloud observability team. Building on iLogtail's log collection and processing capabilities, LoongCollector now brings telemetry collection, local computation, and service discovery together.

[Quick start](installation/quick-start.md) · [Table of contents](SUMMARY.md)

## The meaning behind the name

The Chinese dragon of Eastern mythology inspired the name LoongCollector. The two O's in the logo are its bright, expressive eyes.

The dragon's keen sight represents the precision with which LoongCollector collects and interprets telemetry. Its flexible body evokes the ability to adapt to changing surroundings, just as LoongCollector can run on many systems and be programmed to meet complex business needs. The dragon's strength and wisdom symbolize performance and stability under heavy loads. Like a Chinese dragon soaring through the heavens, we hope LoongCollector will keep pushing the limits of what observability data collection can do.

## Core advantages

Our community is working toward a long-term vision. We want to reduce resource costs and improve stability, connect more data sources and destinations, and make data more useful through automatic tagging and flexible processing. Easier configuration and fleet management help reduce the work of deploying and operating collectors.

### Uncompromised Performance and Reliability

Performance and reliability have always come first for LoongCollector. They are the foundation of our long-term work on a unified observability agent and an end-to-end pipeline for large distributed systems. We keep improving the collector so that it uses resources efficiently and stays stable even under extreme workloads.

![uncompromised_performance_and_reliability](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/uncompromised_performance_and_reliability.png>)

LoongCollector performed well against other collectors in [benchmarks](https://alibaba.github.io/loongcollector/dev/bench/record.html) across several workloads. The following chart shows one test that read text logs and wrote them to a local file. In this test LoongCollector used the least CPU and memory, and its resource usage remained stable.

![benchmark_record](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/benchmark_records.png)

### Unlimited Telemetry Data

![unlimited_telemetry_data](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/unlimited_telemetry_data.png>)

Our goal is a single agent that can collect, process, route, and deliver logs, metrics, traces, events, and profiles. Our plans include improving Prometheus scraping, integrating eBPF (Extended Berkeley Packet Filter) more deeply to collect data without changing applications, and adding native metric collection.

In the spirit of open source, we embrace open standards such as OpenTelemetry and Prometheus. During the first two years after we opened the project, the community contributed integrations such as the OpenTelemetry, ClickHouse, and Kafka flushers. As a building block for observability, LoongCollector continues to improve compatibility across different environments and expand support for major operating systems.

Collecting data in Kubernetes has always been one of LoongCollector's strengths. Metadata such as namespaces, pods, containers, and labels is often essential for analysis. LoongCollector uses the standard Container Runtime Interface (CRI) API and pod definitions to retrieve metadata and tag data automatically at collection time, without changing the application.

### Unrestricted Programmable Pipeline

LoongCollector brings together two programmable engines, SPL and a multilingual plugin system.

* You can combine stages from the two engines to perform the computations you need.
* An extensible event model represents logs, metrics, traces, events, and profiles so processing logic can work across different kinds of telemetry.

![unrestricted_programmable_pipeline](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/unrestricted_programmable_pipeline.png>)

Choose the engine that fits your workload. Use native plugins when execution efficiency is the priority, SPL when complex processing requires a wide range of operators, or Go extension plugins when you want a straightforward way to customize behavior.

| Engine | Type | Characteristics | Development requirements |
| -- | -- | -- | -- |
| Multilingual plugin engine | Native plugins | Implemented in C++<br>High performance and very low overhead<br>Broad range of operators | C++ with a moderate learning curve<br>Flexible customization |
| | Extension plugins | Implemented in Go<br>Good performance and low overhead<br>Broad range of operators | Go with a low barrier to entry<br>Flexible customization |
| SPL engine | SPL engine | Implemented in C++<br>Columnar data model and vectorized execution<br>High performance and low overhead<br>Extensive operators<br>Composable pipelines for complex processing | Write rules in [SPL](plugins/processor/spl/processor-spl-native.md) without developing a plugin. |

### Unburdened Config Management

In a distributed production environment, configuring thousands of nodes is especially difficult without a common management protocol. The LoongCollector community designed a protocol for agents from different projects and with different architectures to work together. A shared protocol makes it easier to automate configuration management.

The community then built [ConfigServer](config-server/usage-instructions.md) to manage any agent that implements the protocol. It helps operators keep configuration policies consistent, distribute changes promptly, and trace updates across large deployments. ConfigServer supports the following operations.

* Organize agents into groups and manage them together.
* Update collection configurations remotely in batches.
* Monitor running agents and consolidate their alerts.

A storage adapter interface lets developers connect the persistent storage system that suits their environment.

![config_server](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/config_server.png>)

We have also expanded LoongCollector's own observability. Metrics cover the agent's runtime status and the individual stages of its collection pipelines. Send these metrics to your observability system to see how LoongCollector is running.

![self_monitor](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/self_monitor.png>)

## Core use cases beyond the agent

![not_only_agent](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/not_only_agent.png>)

As a high-performance pipeline for collecting and processing telemetry, LoongCollector can run in several ways to suit different workloads and architectures.

* As an agent
  * Run LoongCollector on infrastructure nodes such as hosts or Kubernetes nodes. Each instance collects different kinds of telemetry from its own node.
  * Local processing uses resources close to the data source, reducing network traffic and transmission latency so data becomes available sooner.
  * Collection and processing capacity can grow or shrink with the number of nodes in the cluster.
* As a service
  * Run one or more replicas on dedicated processing nodes and scale them as demand changes. They can receive, transform, and aggregate data from other agents and senders that use open protocols.
  * A central service has a broader view of the system. It can correlate cluster metadata to help teams understand system state and data flow.
  * The service can also collect and process cluster-wide data, for example by scraping Prometheus metrics.
* As a stream consumer
  * Run LoongCollector with a message queue. The queue absorbs fluctuations in traffic while LoongCollector reads, processes, and distributes the stream.
  * Use SPL or the multilingual plugin engine for lightweight transformations, streaming aggregation, filtering, and routing.

## Quick start

Follow the [quick start](installation/quick-start.md) to download, verify, and extract the Linux package. Open the extracted directory, check the [runtime dependencies](installation/os.md), and save the following configuration as `conf/continuous_pipeline_config/local/file_simple.yaml`. Specify exactly one path in `FilePaths`.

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

From the same directory, write one log record and start the collector.

```bash
printf '%s\n' 'Hello, LoongCollector!' >> simple.log
./loongcollector
```

When you see `"message":"Hello, LoongCollector!"` in the output, press Ctrl+C to stop the process. You can also [run with Docker](installation/start-with-container.md) or [build from source](installation/sources/build.md).

## Roadmap

> This section preserves the community's roadmap at the time of writing. See the [release notes](installation/release-notes/release-notes.md) for the features available in each release.

The LoongCollector community is committed to improving the project over the long term. We welcome everyone who wants to contribute.

![roadmap](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/roadmap.png>)

* Strengthen the framework to improve performance and reliability.
  * Redesign the common delivery framework.
  * Connect Go and C++ throughout the pipeline.
  * Fan out data to multiple destinations.
  * Load each collection configuration independently.
  * Isolate failures between pipelines that send to different destinations.
  * Schedule pipelines for different input types by priority.
  * Control overall memory use to avoid out-of-memory failures and further system instability.
* Expand collection capabilities to build an all-in-one agent.
  * Release a C++ input for standard output logs.
  * Support multiple paths in the file input as a future enhancement. The current `FilePaths` setting allows exactly one path.
  * Monitor network and HTTP activity with eBPF.
  * Collect process fingerprints with eBPF.
  * Support profiling with eBPF.
  * Collect node metrics natively.
  * Improve scraping of metrics from Prometheus exporters.
* Make processing more programmable.
  * Add tag processing.
  * Support event pipelines for Go plugins.
  * Provide a general-purpose log-to-metric plugin.
  * Add more general-purpose SPL operators, including aggregation.
* Make management and monitoring easier.
  * Introduce a new ConfigServer management protocol.
  * Offer a managed ConfigServer.
  * Expand support for distributed operation in the open source ConfigServer.
  * Improve framework metrics such as queue resource usage and thread counts.
  * Expose observability data through a Prometheus exporter.
* Integrate with more open source message queues, storage systems, and analytics platforms.

## Contributing

* [Contribution guide](contributing/CONTRIBUTING.md)
* [Developers](contributing/developer.md)
* [Achievements](contributing/achievement.md)

## Our users

Contributors to the LoongCollector community include colleagues from Alibaba Cloud, Shimo, Tongcheng Travel, Xiaohongshu, ByteDance, Bilibili, and Dida Chuxing.

## License

[Apache License 2.0](about/license.md)

## Contact us

You can report bugs, suggest improvements, or join conversations in [GitHub Issues](https://github.com/alibaba/loongcollector/issues) and [GitHub Discussions](https://github.com/alibaba/loongcollector/discussions). You can also find us through these channels.

* WeChat official account for Alibaba Cloud Observability
* [Alibaba Cloud Observability on Bilibili](https://space.bilibili.com/630680534)
* [iLogtail community on Zhihu](https://www.zhihu.com/column/c_1533139823409270785)
* Scan the QR code to join our WeChat or DingTalk group.

![chatgroup](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/chatgroup/chatgroup.png)
