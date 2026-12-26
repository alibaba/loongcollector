# LoongCollector - High-Performance Observability Data Collector

<div align="center">

![LoongCollector Logo](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/logo/jpg/black-blue.jpg)

**Fast, Lightweight, and Battle-Tested Observability Agent**

[![GitHub contributors](https://img.shields.io/github/contributors/alibaba/loongcollector)](https://github.com/alibaba/loongcollector/contributors)
[![GitHub stars](https://img.shields.io/github/stars/alibaba/loongcollector)](https://github.com/alibaba/loongcollector)
[![GitHub issues](https://img.shields.io/github/issues/alibaba/loongcollector)](https://github.com/alibaba/loongcollector/issues)
[![GitHub license](https://img.shields.io/github/license/alibaba/loongcollector)](https://github.com/alibaba/loongcollector/blob/main/LICENSE)
[![Coverity Scan Build Status](https://img.shields.io/coverity/scan/28764.svg)](https://scan.coverity.com/projects/alibaba-ilogtail)
[![Coverage Status](https://codecov.io/gh/alibaba/loongcollector/branch/main/graph/badge.svg)](https://codecov.io/gh/alibaba/loongcollector)
[![Go Report Card](https://goreportcard.com/badge/github.com/alibaba/loongcollector)](https://goreportcard.com/report/github.com/alibaba/loongcollector)

[English manual](docs/en/README.md) • [中文手册](docs/cn/README.md) • [Quick Start](#-quick-start) • [Documentation](#-documentation) • [Performance Benchmarks](#-performance-benchmarks) • [Contributing](#-contributing)

</div>

---

## Why LoongCollector?

LoongCollector collects logs, metrics, traces, and profiles from hosts, containers, and applications. It parses and filters events before forwarding them to one or more destinations. To try it without a backend, [collect a single line from a local file](docs/en/installation/quick-start.md).

LoongCollector is the node agent in LoongSuite, Alibaba's observability suite. Choose the components that match your data sources.

* [LoongCollector](https://github.com/alibaba/loongcollector) collects node and container data, scrapes Prometheus metrics, and supports eBPF network and security monitoring on compatible hosts.
* [LoongSuite Python Agent](https://github.com/alibaba/loongsuite-python-agent) instruments Python applications.
* [LoongSuite Go Agent](https://github.com/alibaba/loongsuite-go-agent) instruments Go applications at compile time.
* [LoongSuite Java Agent](https://github.com/alibaba/loongsuite-java-agent) instruments Java applications.

Check [GitHub Discussions](https://github.com/alibaba/loongcollector/discussions) for community meetings and [Bilibili](https://space.bilibili.com/630680534/lists/1530630) for past recordings.

### 🚀 Core Advantages

- **⚡ Performance**. Native inputs and processors handle file reading, parsing, and batching in C++. Measure throughput with your own data using the [performance test guide](docs/en/developer-guide/test/benchmark.md).
- **🛡️ Recovery**. File checkpoints track read positions. Persist the [data directory](docs/en/installation/loongcollector-dir.md) across restarts and test your log rotation policy.
- **🔧 Data sources**. Collect multiple types of telemetry with one agent. Use [Kubernetes discovery](docs/en/installation/start-with-k8s.md) to select workloads by namespace and labels.
- **🎯 Plugins**. Combine [native and Go plugins](docs/en/plugins/overview.md), or use [SPL](docs/en/plugins/processor/spl/processor-spl-native.md) on supported Linux builds.
- **⚙️ Management**. Manage configurations locally or through [ConfigServer](docs/en/config-server/usage-instructions.md). Collect internal metrics and alarms to monitor the agent itself.

### 📊 Performance Benchmarks

The following tables summarize a [benchmark on a 32-vCPU instance with 64 GB of RAM](test/benchmark/e2e/README.md). Results depend on the tested versions, record sizes, parsing rules, and destinations. A dash means the report lists no result for that scenario.

**Maximum Throughput Comparison**

| Log Type | LoongCollector | Fluent Bit | Vector | Filebeat |
|----------|----------------|-----------|--------|----------|
| Single Line | **546 MB/s** | 36 MB/s | 38 MB/s | 9 MB/s |
| Multi-line | **238 MB/s** | 24 MB/s | 22 MB/s | 6 MB/s |
| Regex Parsing | **68 MB/s** | 19 MB/s | 12 MB/s | — |

**Resource Efficiency at 10 MB/s Processing Load**

| Scenario | LoongCollector | Fluent Bit | Vector | Filebeat |
|----------|----------------|-----------|--------|----------|
| Single line (512 B) | 3.40% CPU<br>29.01 MB RAM | 12.29% CPU<br>46.84 MB RAM | 35.80% CPU<br>83.24 MB RAM | Below target rate |
| Multi-line (512 B) | 5.82% CPU<br>29.39 MB RAM | 28.35% CPU<br>46.39 MB RAM | 55.99% CPU<br>85.17 MB RAM | Below target rate |
| Regex (512 B) | 14.20% CPU<br>34.02 MB RAM | 37.32% CPU<br>46.44 MB RAM | 43.90% CPU<br>90.51 MB RAM | — |

## 🏗️ Performance and Reliability Architecture Highlights

**1. Memory management**

A [source buffer](core/common/memory/SourceBuffer.h) stores data shared by an event group. String views can refer to parts of the buffer without copying the bytes.

**2. Event reuse**

The [event pool](core/models/EventPool.h) reuses objects. Thread-local pools can avoid locking, while shared pools use locks to coordinate access.

**3. Serialization**

The [SLS serializer](core/collection_pipeline/serializer/SLSSerializer.cpp) can encode log groups in the Protobuf wire format for delivery.

**4. Pipeline backpressure**

[Bounded queues](core/collection_pipeline/queue/BoundedQueueInterface.h) stop accepting work at the high watermark and resume at the low watermark. Pipelines still share process and host resources.

**5. Scheduling**

The processing queue manager uses pipeline priorities to select work. Test competing workloads together when setting priorities.

**6. Network recovery**

The [concurrency limiter](core/collection_pipeline/limiter/ConcurrencyLimiter.cpp) adjusts concurrent sends based on successes and failures. Delivery during outages depends on the flusher, available buffer space, retry limits, and source retention.

## 🏭 Production Validation at Scale

LoongCollector grew out of the log collector used in Alibaba's Apsara clusters. The [project history](docs/en/about/brief-history.md) describes how the team handled file rotation, network interruptions, bursts of traffic, and the move to containerized workloads. For deployment planning, compare [benchmark results](https://alibaba.github.io/loongcollector/dev/bench/record.html) with measurements under your own workload.

## 🚀 Quick Start

### Prerequisites

For a prebuilt Linux package, follow the [host quick start](docs/en/installation/quick-start.md). To use a published image, skip to [Docker Quick Start](#docker-quick-start).

For a Linux source build, use Git, GNU Make, Docker Engine, and a host Go toolchain that meets the version in [go.mod](go.mod). Use a fresh checkout. The build cleans `output/` and `core/build/`. See [Build from source](docs/en/installation/sources/build.md) for dependencies and build options.

### Build and Run

```bash
git clone --recurse-submodules https://github.com/alibaba/loongcollector.git
cd loongcollector
go version
docker version
make all DOCKER_BUILD_EXPORT_GO_ENVS=false DOCKER_BUILD_COPY_GIT_CONFIGS=false DOCKER_BUILD_USE_BUILDKIT=false
```

After a successful build, check [runtime dependencies](docs/en/installation/os.md) and run the following commands from the repository root. The example reads one file and prints matching events to standard output.

```bash
cd output
mkdir -p conf/continuous_pipeline_config/local
cat >conf/continuous_pipeline_config/local/quickstart.yaml <<'YAML'
enable: true
inputs:
  - Type: input_file
    FilePaths: ["./simple.log"]
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(.*)$'
    Keys: [message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
YAML
touch simple.log
./loongcollector >stdout.log 2>stderr.log &
collector_pid=$!
printf '%s\n' 'Hello, LoongCollector!' >>simple.log
```

Allow a few seconds for collection and batching, then run `grep -F 'Hello, LoongCollector!' stdout.log`. If the message is missing, check `stderr.log` and `log/loongcollector.LOG`. To stop the test, run `kill "$collector_pid"` followed by `wait "$collector_pid"` in the same terminal.

### Docker Quick Start

This independent example runs on Linux with a local Docker daemon. It mounts only a temporary configuration directory and reads a file inside the container.

```bash
IMAGE=ghcr.io/alibaba/loongcollector:3.4.4
CONFIG_DIR=$(mktemp -d)
cat >"${CONFIG_DIR:?Create a temporary directory first}/quickstart.yaml" <<'YAML'
enable: true
inputs:
  - Type: input_file
    FilePaths: ["/usr/local/loongcollector/simple.log"]
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(.*)$'
    Keys: [message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
YAML
container_id=$(docker run -d -e LOONG_SEND_RUNNING_STATUS=false \
  --mount "type=bind,src=${CONFIG_DIR:?Create a temporary directory first},dst=/usr/local/loongcollector/conf/continuous_pipeline_config/local,readonly" \
  "$IMAGE") &&
  docker exec "$container_id" sh -c 'echo hello-from-file >>simple.log'
```

In the same terminal, wait a few seconds, check the output and remove the test container and its configuration.

```bash
docker logs "$container_id" 2>&1 | grep -F hello-from-file
docker stop "$container_id" && docker rm "$container_id"
rm "${CONFIG_DIR:?Use the original terminal}/quickstart.yaml" && rmdir "$CONFIG_DIR"
```

To collect logs from another container, follow [Running with Docker](docs/en/installation/start-with-container.md).

## 📚 Documentation

- Browse the [English manual](docs/en/SUMMARY.md) or [中文手册](docs/cn/SUMMARY.md).
- [Installation guide](docs/en/installation/quick-start.md) covers a first run on Linux.
- [Configuration reference](docs/en/configuration/collection-config.md) explains pipeline structure and hot reloads.
- [Plugin directory](docs/en/plugins/overview.md) lists inputs, processors, aggregators, and flushers.
- [Developer guide](docs/en/developer-guide/development-environment.md) covers the build environment and incremental builds.

## 🤝 Contributing

Read the [contribution guide](docs/en/contributing/CONTRIBUTING.md) to get started.

- [Report a bug](https://github.com/alibaba/loongcollector/issues) with the version, sanitized configuration, sample input, and expected output.
- [Improve the documentation](https://github.com/alibaba/loongcollector/labels/documentation) and keep both language versions in sync.
- [Review pull requests](https://github.com/alibaba/loongcollector/pulls) or [develop a plugin](docs/en/developer-guide/plugin-development/plugin-development-guide.md).

## 📞 Contact Us

- [Report bugs and feature requests on GitHub](https://github.com/alibaba/loongcollector/issues)
- [Join GitHub Discussions](https://github.com/alibaba/loongcollector/discussions)

### Community Channels

- [阿里云 SLS on Bilibili](https://space.bilibili.com/630680534)
- [LoongCollector on Zhihu](https://www.zhihu.com/column/c_1533139823409270785)
- Scan the code for the LoongCollector community on WeChat or DingTalk.

<div align="center">
<img src="https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/chatgroup/chatgroup_20260203.png" alt="Community QR Code" width="80%"/>
</div>

### Other LoongSuite communities

Scan the QR code for the language community you want to join.

| LoongSuite Python SIG | LoongSuite Go SIG | LoongSuite Java SIG |
|----|----|----|
| <img src="https://github.com/alibaba/loongsuite-python-agent/blob/main/docs/_assets/img/loongsuite-python-sig-dingtalk.jpg" height="150"> | <img src="https://github.com/alibaba/loongsuite-python-agent/blob/main/docs/_assets/img/loongsuite-go-sig-dingtalk.png" height="150"> | <img src="https://github.com/alibaba/loongsuite-python-agent/blob/main/docs/_assets/img/loongsuite-java-sig-dingtalk.jpg" height="150"> |

## 📄 License

LoongCollector is licensed under the [Apache 2.0 License](./LICENSE).

---

<div align="center">

**Built with ❤️ by the Alibaba Cloud Observability Team**

*Empowering developers to build better observability solutions*

</div>
