# LoongCollector release history

## Where can I find the latest stable release?

The [latest stable release](https://github.com/alibaba/loongcollector/releases/latest) lists current packages, checksum files and container images. Before upgrading, review the changes between your installed version and the target version. Pay particular attention to plugin interfaces and runtime requirements. See [Downloads](../sources/download.md) for installation steps.

### Container images and the `latest` tag

For v3.4.4, pull either of the following images.

- `ghcr.io/alibaba/loongcollector:3.4.4`
- `sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector:3.4.4`

The `latest` tag on GHCR changes with each release. Use an explicit version tag for Alibaba Cloud images. For reproducible deployments, pin a verified version or image digest.

### Stable releases of LoongCollector on GitHub

| Version | Release date (UTC) | Notes | Release |
| --- | --- | --- | --- |
| v3.4.4 | 2026-12-18 | Go plugin event API migration and improvements to file and container log collection | [Release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.4.4) |
| v3.4.1 | 2026-09-20 | New container runtime requirements and CPU profiling | [Release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.4.1) |
| v3.3.5 | 2026-06-01 | AgentSight and Windows ETW support, plus resumed Linux ARM64 releases | [Release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.3.5) |
| v3.3.2 | 2026-03-22 | No Linux ARM64 package or image | [Release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.3.2) |
| v3.2.6 | 2025-12-23 | Known issues with this version's container image. Do not use it. | [Release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.2.6) |
| v3.1.4 | 2025-08-28 | Windows support, one-time collection and improved host monitoring | [Release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.1.4) |
| v3.0.11 | 2025-05-28 | Host monitoring, eBPF inputs and CRI v1 support | [Release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.0.11) |
| v3.0.5 | 2025-02-26 | First stable release, with changes to directory layout and self-monitoring metrics | [Release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.0.5) |
| loongcollector-0.2.0 | 2024-11-27 | Alpha 0.2. See the historical notes below. | [Release notes](https://github.com/alibaba/loongcollector/releases/tag/loongcollector-0.2.0) |

For **v2.x and v1.x**, see the iLogtail release notes at the end of this page or the [list of releases](https://github.com/alibaba/loongcollector/releases).

## v3.4.4

- If you develop custom Go plugins, migrate to the [event API](../../developer-guide/plugin-development/plugin-development-guide.md) and rebuild them. This release removes the legacy `LogGroup` plugin interface and standalone Go mode.
- [`input_file`](../../plugins/input/native/input-file.md) must be the only input in its pipeline. `FilePaths` accepts only one path. The initial tail read window has changed for recently created files.
- With [`service_docker_stdout`](../../plugins/input/extended/service-docker-stdout.md), set `UsePipelineEventTags: true` to move container fields into event group tags. Before upgrading, review parsers, queries and alarms that depend on fields in the log body. Check `global.UsingOldContentTag` as well.
- Added [DataHub](../../plugins/flusher/extended/flusher-aliyun-datahub.md) and [MaxCompute](../../plugins/flusher/extended/flusher-aliyun-odps.md) flushers. Prometheus can scrape metrics over Unix domain sockets. The Go SLS flusher splits oversized batches. If a single event including group tags still exceeds the limit, the flusher drops the event and raises an alarm.

See the [v3.4.4 release notes and upgrade guide](https://github.com/alibaba/loongcollector/releases/tag/v3.4.4).

## v3.4.1

- Building this release from source requires Go 1.25.9 or later. Container collection requires CRI v1 or Docker API 1.40 or later. Check the runtime version before upgrading.
- Integrated [CPU profiling](../../plugins/input/native/input-cpu-profiling.md) and improved AgentSight and self-monitoring event delivery. The Prometheus input is now available on Windows.
- Fixed memory leaks in container metadata handling, stale tags after pod recreation and some cases of lost checkpoints.

See the [v3.4.1 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.4.1).

## v3.3.5

- Added the [AgentSight](../../plugins/input/native/input_agentsight.md) and [Windows ETW](../../plugins/input/extended/service-etw.md) inputs.
- Added `whole_file` support for multiline collection, integrated Go plugin alarms into the C++ core and resumed Linux ARM64 releases.

See the [v3.3.5 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.3.5).

## v3.3.2

**This release has no Linux ARM64 package or container image.** For ARM64, use v3.3.5 or a later release that supports the architecture.

This summary covers **What's Changed** in the [v3.3.2 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.3.2). GitHub lists all changes and the corresponding pull requests.

- Release engineering. The team refactored the automated release workflow, cleaned up tests, and added runtime dependencies for Kafka and other components to the release Dockerfile.
- Configuration. Improved one-time pipeline handling. `ForceRerunWhenUpdate` in `PipelineConfig` now defaults to `false`.
- Hosts and containers. Fixed `host monitor` issues and race conditions, optimized stdout collection in host mode, and switched the Go Docker stdout input to regexp2 for filtering containers. CRI gained `force_release_deleted_file_fd_timeout`. The release also fixed races and file descriptor leaks in `ContainerManager`.
- Networking and plugins. Introduced a delay before retrying authentication after a 401 response and synchronized internal domain changes. Fixed a Go metrics crash, improved GPU detection error handling, added **Redis protocol** support, and enabled the back pipeline for host monitoring.
- Files. Fixed path resolution after upgrades in copy-truncate mode when old checkpoints contained symbolic links.
- SPL and builds. Upgraded `spl` to 2.11.6, including an empty-key fix, and the `loongcollector-build-linux` image from 2.1.13 to 2.1.14.
- Other changes. Updated plugin naming and configuration for the commercial edition, added community meeting details to the README, and corrected the committer description in `developer.md`.

**Full Changelog** <https://github.com/alibaba/loongcollector/compare/v3.2.6...v3.3.2>

## v3.2.6

**Do not use this release's container image.** The official release notes flag a known issue. For container deployments, choose an image for your target architecture from the [latest stable release](https://github.com/alibaba/loongcollector/releases/latest).

This summary covers **New Features** and **What's Changed** in the [v3.2.6 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.2.6). See GitHub for the full list and pull requests.

- **New features highlighted in the release.** Host Monitor, native `input_static_file_onetime` and `processor_timestamp_filter_native`, Kafka and Doris flushers, and compatibility with **Docker v29+** and **containerd v2.0+**.
- **Collection and plugins.** Added native `input_forward` and **MySQL protocol** support. Improved path matching for `input_file`. The current `FilePaths` setting allows exactly one path. The Kafka flusher gained dynamic topics, routing, TLS, Kerberos, and headers. The SLS flusher gained retry counts and extension headers. Container metadata matching **moved to C++**. Host monitoring improvements covered consistency across pipelines, self-monitoring, and reinjection.
- **Performance and data flow.** Integrated **simdjson**, added string_view parsing and span serialization, bounded processing queues by bytes, and reduced group creation. Improved delivery concurrency and backoff, queue retries, and metrics.
- **Stability and edge cases.** Fixed container file descriptor cleanup, checkpoint and symlink reader issues, inode reuse, truncation, and reader cleanup after file deletion. Other fixes covered eBPF plugins and events, GPU metrics, **StaticFileServer** deadlocks, real paths and rotation, crashes on Windows paths with Chinese characters, process collection, and truncated JSON configurations.
- **Engineering and versions.** Upgraded Go to **1.23.12** and `loongcollector-build-linux` to **2.1.13**. Updated release automation, the LoongSuite README section, clangd CompilationDatabase settings, and Copilot instructions.

**Full Changelog** <https://github.com/alibaba/loongcollector/compare/v3.1.4...v3.2.6>

## v3.1.4

This summary covers features, fixes, and documentation for the **v3.1.4** milestone in the [v3.1.4 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.1.4). See GitHub for the full list and pull requests.

- **Platforms and dependencies.** Added Windows builds and runtime support for the **community edition** and Windows builds for the commercial edition. Upgraded **Go to 1.23.10**, **client-go**, and other dependencies.
- **Pipeline configuration and behavior.** Added `input_static_file` and **one-time collection configurations**. Hot reload now stops the entire pipeline if the **input type changes**. Fixed unintended unloading of built-in pipelines.
- **Host Monitor and system metrics.** Added instance tags to host metrics and delivery of **multi-value metrics** to SLS. Expanded collection of **load, memory, network, process, disk, and CPU** information. Fixed several calculation and memory safety issues.
- **eBPF and security.** Reworked out-of-order process events and cache management. Added **file security events**, unified **epoll** handling for several eBPF plugins, and disabled part of the container metadata path for process security.
- **Networking and extension inputs.** Added support for multiple configurations in **networkobserver**, initial **gRPC input runner** support, a processor for nested **PipelineEventGroup Protobuf** data, and **KafkaSerializer** with unit tests.
- **Configuration and integrations.** Adopted **`LOONG_`** as the primary prefix for environment and configuration settings while remaining compatible with **`ALIYUN_`**. Updated APM and CMS integrations, added entity collection on older Kubernetes versions, and improved Kubernetes metadata Protobuf definitions and relationship types.
- **Builds and quality.** Modernized CMake dependency handling, resolved compiler warnings, updated alarm severity levels and the **automated release workflow**, and added documentation and benchmark reports.
- **Stability.** Fixed issues involving a zero `__time__` after SPL time parsing failures, `JsonLogFileReader` buffers, processor lifetimes during pipeline updates, Docker inspection timeouts, self-monitoring snapshot crashes, HashKeys conversion, Windows paths, and CGO.

**Full Changelog** <https://github.com/alibaba/loongcollector/compare/v3.0.11...v3.1.4>

## v3.0.11

This summary covers **What's Changed** in the [v3.0.11 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.0.11). GitHub lists all changes and pull requests.

- **Host Monitor and Prometheus.** Introduced **Host Monitor** and CPU metrics for `input_host`. Updated Prometheus target labels and agent information, **HPA and rebalancing**, metric event labels **from maps to vectors**, token renewal on Prometheus **401** responses, and metric batches across minute boundaries.
- **Flushers and delivery.** Added **FlusherV2 Kafka**, improved Kafka consumer loop error handling, and merged data from old and new pipelines when a flusher was **not ready**. Optimized `flusher_file` and JsonSerializer.
- **eBPF inputs.** Added **InputNetworkObserver**, **InputProcessSecurity**, and **InputNetworkSecurity**. Updated libbpf and BTF compatibility.
- **Containers and CRI.** Added **CRI v1** support and improved concurrent mount path sorting and metadata path handling. Fixed file handle and tail collection issues in the rotator and stdout input when containers stopped. Updated arm64 support and reduced the edge image size.
- **Metrics and self-monitoring.** Registered global metrics for use across modules. Changed the default SLS metric format setting and reorganized self-monitoring directories and `ExportMetricRecords`. The disk buffer can skip damaged segments.
- **Performance and other changes.** Improved multithreaded multiline log splitting, fixed a timed **Flush** deadlock and resource cleanup before pipeline shutdown, and fixed joining paths at the root. Updated the README, benchmarks, and development images, and removed config-server from the project.

**Full Changelog** <https://github.com/alibaba/loongcollector/compare/v3.0.5...v3.0.11>

## v3.0.5

This was the first stable LoongCollector release. When upgrading from iLogtail 2.x, review the [directory layout](../loongcollector-dir.md), [self-monitoring metrics](../../developer-guide/self-monitor/metrics/internal-metrics-description.md) and build image.

- Added built-in pipelines and singleton inputs. Self-monitoring data can now go to a custom destination. Prometheus supports streaming scrapes and processing.
- Supported Linux AMD64 and ARM64, with an additional Linux AMD64 build compatible with glibc 2.12. This release had no Windows package.
- The eBPF pipeline in this release required Linux x86-64 with kernel 4.19 or later. Prometheus collection depended on the Operator TargetAllocator, which was not open source at the time.

See the [v3.0.5 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.0.5) and [full changelog since Alpha 0.2](https://github.com/alibaba/loongcollector/compare/loongcollector-0.2.0...v3.0.5).

## Alpha release (0.2)

[Alpha 0.2](https://github.com/alibaba/loongcollector/releases/tag/loongcollector-0.2.0) extended iLogtail log collection with metrics, network observability and local processing. The status, performance figures and limitations below apply to that preview release. For current capabilities, see the [plugin overview](../../plugins/overview.md).

After several months of work and technical improvements, we are releasing LoongCollector Alpha (0.2). We invite developers to download it, try it out, and tell us about their experience. Thank you for your support!

LoongCollector grew out of iLogtail, an open source project from the Alibaba Cloud observability team. We built on iLogtail's strengths in log collection and processing and expanded its scope to bring telemetry collection, local computation, and service discovery together.

We designed LoongCollector for the next generation of observability pipelines, combining high performance, stability, and flexible programmability. Our vision is to build an industry-leading Unified Observability Agent and an End-to-End Observability Pipeline.

### New features

1. From logs to comprehensive observability

    Building on iLogtail's focus on logs, we plan to expand LoongCollector so that one agent can collect all kinds of observability data.

    | Input plugin and documentation | Description | Status and proposals, where applicable |
    | --- | --- | --- |
    | [input\_container\_stdio](../../plugins/input/native/input-container-stdio.md) | Fast, reliable collection of container standard output. | Released |
    | [service\_kubernetes\_meta](../../plugins/input/extended/service-kubernetesmeta-v2.md) | Periodically collects Kubernetes metadata, including resources such as pods and deployments and the relationships between them. | Released |
    | input\_prometheus | High-performance Prometheus scraping. | In development. [Prometheus collection proposal](https://github.com/alibaba/loongcollector/discussions/1920) |
    | input\_file\_security input\_process\_security input\_network\_security | Collects file, process, and network security events with eBPF. | In development |
    | input\_network\_observer | Collects network telemetry with eBPF. | Released. [Network observability proposal](https://github.com/alibaba/loongcollector/discussions/1919) |
    | Host metrics | Periodically collects CPU, memory, and other host metrics, along with host and process metadata such as working directories and programming languages. | In development. [Host metrics proposal](https://github.com/alibaba/loongcollector/discussions/1921) |

2. Performance and stability

    * Faster, more reliable collection of Kubernetes standard output (released)
        * We redesigned stdout collection and introduced input\_container\_stdio. Its queue for rotated logs significantly improves reliability.
        * In our single-line tests, the new plugin averaged 250 MB/s with containerd and 150 MB/s with Docker. That was an improvement of at least 100% over service\_docker\_stdout.
    * Faster minimal-mode collection and multiline splitting for common log workloads (released)
        * We optimized the framework through event pooling and zero-copy memory handling.
        * Average throughput reached 300 MB/s for single-line logs and 125 MB/s for multiline logs. Single-line throughput improved by 100% over iLogtail.
    * Core stability improvements (released)
        * Configuration hot reload is isolated so that changing one configuration no longer briefly pauses the others.
        * C++ processing and delivery queues are isolated by pipeline.

3. More flexible programmable pipelines

    * C++ plugin architecture (released). We provide reusable components that the community can combine to add high-performance inputs and outputs. See [Developing a native input plugin](../../developer-guide/plugin-development/native-plugins/how-to-write-native-input-plugins.md) and [Developing a native flusher plugin](../../developer-guide/plugin-development/native-plugins/how-to-write-native-flusher-plugins.md).
    * Native processors for C++ inputs (released). C++ inputs work with native and extension processors as well as SPL. You can parse logs with a fast native processor and use extension processors for further transformations. See [Processor plugins](../../plugins/processor/processors.md) and [Input plugins](../../plugins/input/inputs.md).
    * Native processors for Go inputs (in development). Pairing the range of sources available through Go inputs with the speed of native processors will help developers build efficient pipelines for different workloads. See the [issue](https://github.com/alibaba/loongcollector/issues/1917).
    * SPL processing (released). Users can process data with SPL statements without writing plugin code, opening up more use cases for LoongCollector. See [SPL processing](../../plugins/processor/spl/processor-spl-native.md).

4. [New management protocol](../../../../config_server/protocol/v2/README.en.md)

    * The revised protocol defines registration, heartbeats, configuration retrieval, and status reporting.
    * It supports compressed heartbeats, reporting of configuration results, and flags for compatible extensions.
    * Management now covers **continuous collection configurations**, **one-time collection configurations**, and **instance configurations (instance_config)** together.
    * The protocol is complete, client support is available, and server development is in progress. See the [ConfigServer V2 implementation discussion](https://github.com/alibaba/loongcollector/discussions/1916).

5. [Improved directory layout](../loongcollector-dir.md) (released)

    The early open source versions of iLogtail inherited a working directory that was difficult to navigate. LoongCollector separates configuration files, logs, and runtime data.

6. [Expanded self-monitoring](../../developer-guide/self-monitor/metrics/internal-metrics-description.md) for a clearer picture of LoongCollector's runtime status

    We redesigned self-monitoring metrics to make it easier to see changes in real time and identify potential problems. Organizing the metrics by category and level helps users tune the system and manage resources. The metrics now flow through a built-in collection pipeline, so you can choose where to send them.

7. [LoongCollector website and documentation](https://cnops.com.cn/projects/loongcollector)

    To improve access, we moved the documentation from GitBook to the LoongCollector project page in the CnOps observability community. The page includes installation, configuration, and development guides.

### Limitations

1. eBPF pipelines require a Linux kernel of version 4.19 or later and support 64-bit x86 systems.
2. Prometheus collection depends on the Operator's TargetAllocator, which has not yet been open sourced.
3. The Windows version is still to come. Stay tuned.

### Breaking changes

1. Directory layout and file names differ from iLogtail 2.0. Check for dependencies on particular files and directories in your environment.
2. Some self-monitoring metric names differ from iLogtail 2.0. LoongCollector standardizes the names and reporting methods for all self-monitoring metrics.
3. The new development image adds dependencies. Building LoongCollector with the iLogtail development image leads to linker errors. We recommend LoongCollector development image 2.1.2 or later.

### Release date

2024-11-27

### Downloads

| File | Operating system | Architecture | SHA-256 checksum |
|  ----  | ----  | ----  | ----  |
|[loongcollector-0.2.0.linux-amd64.tar.gz](https://loongcollector-community-edition.oss-cn-shanghai.aliyuncs.com/0.2.0/loongcollector-0.2.0.linux-amd64.tar.gz)|Linux|x86-64|[loongcollector-0.2.0.linux-amd64.tar.gz.sha256](https://loongcollector-community-edition.oss-cn-shanghai.aliyuncs.com/0.2.0/loongcollector-0.2.0.linux-amd64.tar.gz.sha256)|
|[loongcollector-0.2.0.linux-arm64.tar.gz](https://loongcollector-community-edition.oss-cn-shanghai.aliyuncs.com/0.2.0/loongcollector-0.2.0.linux-arm64.tar.gz)|Linux|arm64|[loongcollector-0.2.0.linux-arm64.tar.gz.sha256](https://loongcollector-community-edition.oss-cn-shanghai.aliyuncs.com/0.2.0/loongcollector-0.2.0.linux-arm64.tar.gz.sha256)|

### Docker images

Pull the image with the following command.

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector:0.2.0
```

## iLogtail releases

[iLogtail 2.x release notes](release-notes-ilogtail-2x.md)

[iLogtail 1.x release notes](release-notes-ilogtail-1x.md)
