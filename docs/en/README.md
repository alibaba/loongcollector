# What is LoongCollector?

![logo](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/loongcollector-icon.png)

LoongCollector, formerly iLogtail, is an open source telemetry collector. It reads data from hosts, containers, applications, and message queues, then parses, filters, aggregates, and forwards it to your chosen destinations. Start by [collecting one log line on a host](installation/quick-start.md) or browse the [table of contents](SUMMARY.md).

## The name and logo

“Loong” refers to the Chinese dragon. The two letters O in the logo represent its eyes, reflecting how different data sources reveal the state of a system. See the [project history](about/brief-history.md) for more background.

## Key benefits

### Performance and reliability

The C++ core reads files, schedules pipelines, and sends data. Continuous file collection uses checkpoints to track read positions. Recovery after a restart also depends on how you rotate files, where you store checkpoints, and how the destination handles writes.

![uncompromised_performance_and_reliability](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/uncompromised_performance_and_reliability.png>)

The [benchmark results](https://alibaba.github.io/loongcollector/dev/bench/record.html) cover specific versions and workloads. When sizing a deployment, account for log size, parsing rules, the number of configurations, and the throughput of each destination.

![benchmark_record](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/benchmark_records.png)

### Telemetry

![unlimited_telemetry_data](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/unlimited_telemetry_data.png>)

The [plugin overview](plugins/overview.md) lists support for logs, metrics, and spans. For example, use the [Prometheus input](plugins/input/native/input-prometheus.md) to scrape metrics and the [HTTP receiver](plugins/input/extended/service-http-server.md) to accept OTLP requests. In Kubernetes, you can select sources by namespace, container name, and Pod labels.

### Programmable pipelines

Each [collection configuration](configuration/collection-config.md) specifies inputs and outputs. Add processors and aggregators as needed. Check which event types each stage accepts and emits, and which plugins can run together.

![unrestricted_programmable_pipeline](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/unrestricted_programmable_pipeline.png>)

| Option | Use cases | Learn more |
| --- | --- | --- |
| Native C++ plugins | Read files, collect container output, and parse structured data | [Plugin development guide](developer-guide/plugin-development/plugin-development-guide.md) |
| Go plugins | Add data sources, processing logic, and output protocols | [Go data model](developer-guide/data-model-golang.md) |
| SPL | Combine field extraction, transformation, and filtering in an expression | [SPL processor](plugins/processor/spl/processor-spl-native.md) |

### Configuration management and self-monitoring

Manage a single instance with local configuration files. For centralized management, deploy a compatible [ConfigServer](config-server/usage-instructions.md) separately. Collectors fetch updates through heartbeats.

![config_server](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/config_server.png>)

Use [internal metrics](developer-guide/self-monitor/metrics/how-to-collect-internal-metrics.md) to track throughput, backlogs, and resource usage. Check the [runtime logs](configuration/logging.md) to troubleshoot configuration and delivery issues.

![self_monitor](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/self_monitor.png>)

## Common deployments

![not_only_agent](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/not_only_agent.png>)

- **Node agent.** Run a process on a host or use a [Kubernetes DaemonSet](installation/start-with-k8s.md) to run a collector on each target node. This keeps log and metric processing close to the source.
- **Central receiver.** Receive telemetry from other processes on a server. If you run multiple replicas, plan how to distribute requests, assign scrape targets, and store state to avoid collecting data twice.
- **Message queue consumer.** Read messages with the [Kafka input](plugins/input/extended/service-kafka.md), decode them according to their format, process them, and write them to a downstream system.

## Quick start

Follow the [quick start](installation/quick-start.md) to download, verify, and extract the Linux package. In the extracted directory, check the [runtime libraries](installation/os.md) and save the following configuration as `conf/continuous_pipeline_config/local/file_simple.yaml`. Specify exactly one path in `FilePaths`.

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

Write a log line in the same directory, then start the collector.

```bash
printf '%s\n' 'Hello, LoongCollector!' >> simple.log
./loongcollector
```

When you see `"message":"Hello, LoongCollector!"` in the output, press Ctrl+C to stop the process. You can also run LoongCollector in [Docker](installation/start-with-container.md) or [build it from source](installation/sources/build.md).

## Roadmap

See the [release history](installation/release-notes/release-notes.md) for shipped features. Track work in progress and design proposals in [Issues](https://github.com/alibaba/loongcollector/issues) and [Discussions](https://github.com/alibaba/loongcollector/discussions).

## Contributing

- [Contributing](contributing/CONTRIBUTING.md)
- [Developers](contributing/developer.md)
- [Community milestones](contributing/achievement.md)

## Who uses LoongCollector?

Community members share how they use LoongCollector in different environments in [Getting started and case studies](awesome-loongcollector/awesome-loongcollector-getting-started.md).

## License

LoongCollector is licensed under the [Apache License 2.0](about/license.md).

## Contact us

Report bugs in [GitHub Issues](https://github.com/alibaba/loongcollector/issues) and discuss usage and designs in [GitHub Discussions](https://github.com/alibaba/loongcollector/discussions). Include the version, platform, a redacted configuration, and steps to reproduce the problem.

- Alibaba Cloud Observability on WeChat
- [Bilibili](https://space.bilibili.com/630680534)
- [Zhihu column](https://www.zhihu.com/column/c_1533139823409270785)

![chatgroup](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/chatgroup/chatgroup.png)
