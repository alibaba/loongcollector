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

- The default value of `ForceRerunWhenUpdate` in one-time collection configurations changed to `false`. Enable it explicitly to rerun collection on configuration updates after upgrading.
- Improved stdout collection in host mode. The Go container stdout plugin now uses regexp2 to filter containers. CRI supports `force_release_deleted_file_fd_timeout` to set the timeout for forcibly closing file descriptors.
- Added Redis protocol collection. Fixed concurrency issues in host monitoring and container management, path resolution for legacy checkpoints containing symbolic links, and file descriptor leaks.
- Upgraded SPL to 2.11.6 and the build image to 2.1.14. Added runtime dependencies for Kafka and other integrations to the release image.

See the [v3.3.2 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.3.2) and [full changelog](https://github.com/alibaba/loongcollector/compare/v3.2.6...v3.3.2).

## v3.2.6

**Do not use this release's container image.** The official release notes flag a known issue. For container deployments, choose an image for your target architecture from the [latest stable release](https://github.com/alibaba/loongcollector/releases/latest).

- Added native one-time file collection, timestamp filtering, a forwarding input and MySQL protocol collection.
- Added a native Kafka flusher and a Doris flusher plugin. Kafka supports dynamic topics, routing, TLS, Kerberos and message headers. The SLS flusher now includes retry statistics and additional request headers.
- Moved container metadata matching to C++ and added support for Docker 29 and later and containerd 2.0 and later. Improved host monitoring and introduced GPU metric collection with DCGM.
- Introduced simdjson and improved trace serialization, processing queue byte limits and delivery concurrency control. Fixed issues with checkpoint recovery, file rotation, container handle release and Chinese characters in Windows paths. Upgraded Go to 1.23.12.

See the [v3.2.6 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.2.6) and [full changelog](https://github.com/alibaba/loongcollector/compare/v3.1.4...v3.2.6).

## v3.1.4

- Introduced the first Windows build of the community edition and upgraded Go to 1.23.10. Environment variables and configuration settings now prefer the `LOONG_` prefix and continue to accept `ALIYUN_`.
- Added `input_static_file` and one-time collection configurations. If the input type changes during a hot reload, the collector stops the affected pipeline completely before reloading it.
- Host monitoring now covers load, memory, network, processes, disks and CPU. The collector can send multivalue metrics to SLS.
- Added eBPF file security events and support for multiple network observability configurations. Fixed issues with SPL time parsing, container file handles, checkpoint recovery and self-monitoring snapshots.

See the [v3.1.4 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.1.4) and [full changelog](https://github.com/alibaba/loongcollector/compare/v3.0.11...v3.1.4).

## v3.0.11

- Introduced host monitoring and CPU metrics in `input_host`. Improved Prometheus target label handling, scheduling and authentication.
- Added eBPF inputs for network observability, process security and network security. Improved libbpf and BTF compatibility.
- Added Kafka FlusherV2 and support for CRI v1. Improved file handling on container shutdown, recovery from corrupt buffer segments, multiline log splitting and pipeline shutdown.

See the [v3.0.11 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.0.11) and [full changelog](https://github.com/alibaba/loongcollector/compare/v3.0.5...v3.0.11).

## v3.0.5

This was the first stable LoongCollector release. When upgrading from iLogtail 2.x, review the [directory layout](../loongcollector-dir.md), [self-monitoring metrics](../../developer-guide/self-monitor/metrics/internal-metrics-description.md) and build image.

- Added built-in pipelines and singleton inputs. Self-monitoring data can now go to a custom destination. Prometheus supports streaming scrapes and processing.
- Supported Linux AMD64 and ARM64, with an additional Linux AMD64 build compatible with glibc 2.12. This release had no Windows package.
- The eBPF pipeline in this release required Linux x86-64 with kernel 4.19 or later. Prometheus collection depended on the Operator TargetAllocator, which was not open source at the time.

See the [v3.0.5 release notes](https://github.com/alibaba/loongcollector/releases/tag/v3.0.5) and [full changelog since Alpha 0.2](https://github.com/alibaba/loongcollector/compare/loongcollector-0.2.0...v3.0.5).

## Alpha release (0.2)

[Alpha 0.2](https://github.com/alibaba/loongcollector/releases/tag/loongcollector-0.2.0) extended iLogtail log collection with metrics, network observability and local processing. The status, performance figures and limitations below apply to that preview release. For current capabilities, see the [plugin overview](../../plugins/overview.md).

### New features

1. Expanded data sources

    | Data sources | Data collected | Status at the time |
    | --- | --- | --- |
    | [`input_container_stdio`](../../plugins/input/native/input-container-stdio.md) | Container stdout and stderr | Released |
    | [`service_kubernetes_meta`](../../plugins/input/extended/service-kubernetesmeta-v2.md) | Kubernetes resources such as pods and deployments and their relationships | Released |
    | `input_prometheus` | Prometheus metrics | In development. See the [collection proposal](https://github.com/alibaba/loongcollector/discussions/1920). |
    | `input_file_security`, `input_process_security`, `input_network_security` | eBPF file, process and network security events | In development |
    | `input_network_observer` | eBPF network observability | Released. See the [network observability proposal](https://github.com/alibaba/loongcollector/discussions/1919). |
    | Host metrics | System metrics such as CPU and memory usage, plus host and process metadata | In development. See the [host metrics proposal](https://github.com/alibaba/loongcollector/discussions/1921). |

2. Performance and stability

    * The new container stdout plugin queued rotated log files. At release, single-line log tests averaged 250 MB/s with containerd and 150 MB/s with Docker.
    * Event pooling and zero-copy processing improved file collection. This release reported average rates of 300 MB/s for single-line logs and 125 MB/s for multiline logs. Actual throughput depends on workload, configuration and hardware.
    * Configurations reloaded independently. Each pipeline had its own C++ processing and delivery queues.

3. Programmable pipelines

    * C++ input and delivery interfaces became extensible through plugins. See [Native input plugins](../../developer-guide/plugin-development/native-plugins/how-to-write-native-input-plugins.md) and [Native flusher plugins](../../developer-guide/plugin-development/native-plugins/how-to-write-native-flusher-plugins.md) for development instructions.
    * C++ inputs supported native and Go processors as well as [SPL processing](../../plugins/processor/spl/processor-spl-native.md). Support for using native processors with Go inputs was still [in development](https://github.com/alibaba/loongcollector/issues/1917). For current restrictions, see [Input plugins](../../plugins/input/inputs.md) and [Processor plugins](../../plugins/processor/processors.md).

4. [Management protocol V2](https://github.com/alibaba/loongcollector/blob/main/config_server/protocol/v2/README.en.md)

    The protocol covered registration, heartbeats, configuration retrieval, status reporting and configuration results. It supported continuous, one-time and instance configurations. This release included client support. See the [implementation discussion](https://github.com/alibaba/loongcollector/discussions/1916) for server-side work.

5. [Directory layout changes](../loongcollector-dir.md)

    Configuration, runtime logs and runtime data moved to separate directories.

6. [Self-monitoring improvements](../../developer-guide/self-monitor/metrics/internal-metrics-description.md)

    Built-in collection configurations sent self-monitoring metrics to a user-selected destination.

7. [LoongCollector website and documentation](https://cnops.com.cn/projects/loongcollector)

    The project moved its documentation from GitBook to the CnOps community.

### Limitations

1. The eBPF pipeline supported only Linux x86-64 with kernel 4.19 or later.
2. Prometheus metric collection depended on the Operator TargetAllocator, which was not open source at the time.
3. Alpha 0.2 did not include a Windows package.

### Breaking changes

1. The directory layout and file names changed from iLogtail 2.0. Check scripts and mount paths when upgrading.
2. Self-monitoring metric names and reporting changed. Update queries and alarms accordingly.
3. Building this version required the matching LoongCollector development image. The old iLogtail image lacked required dependencies. To build the current version, see [Build from source](../sources/build.md).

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
