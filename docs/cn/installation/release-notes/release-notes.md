# LoongCollector 发布记录

## 最新稳定版从哪里看？

[最新稳定版](https://github.com/alibaba/loongcollector/releases/latest)列出了当前的安装包、校验文件和容器镜像。升级前请阅读源版本与目标版本之间的变更，尤其留意插件接口和运行时要求。详细安装步骤见[下载](../sources/download.md)。

### 容器镜像与 `latest` 标签（避免误用）

以 v3.4.4 为例，可拉取以下任一镜像。

- `ghcr.io/alibaba/loongcollector:3.4.4`
- `sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector:3.4.4`

GHCR 的 `latest` 随发布更新。阿里云镜像请使用明确的版本标签。需要可重复部署时，固定已验证的版本或镜像摘要。

### 稳定版索引（摘自 GitHub，LoongCollector 主产品线）

| 版本 | 发布日期（UTC） | 备注 | Release |
| --- | --- | --- | --- |
| v3.4.4 | 2026-12-18 | Go 插件事件接口迁移，文件与容器日志采集优化 | [发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.4.4) |
| v3.4.1 | 2026-09-20 | 容器运行时要求变更，新增 CPU 性能剖析 | [发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.4.1) |
| v3.3.5 | 2026-06-01 | 新增 AgentSight 和 Windows ETW，恢复 Linux ARM64 发布 | [发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.3.5) |
| v3.3.2 | 2026-03-22 | 未提供 Linux ARM64 安装包和镜像 | [发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.3.2) |
| v3.2.6 | 2025-12-23 | 该版本的容器镜像存在问题，请勿使用 | [发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.2.6) |
| v3.1.4 | 2025-08-28 | 支持 Windows 和一次性采集，增强主机监控 | [发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.1.4) |
| v3.0.11 | 2025-05-28 | 新增主机监控、eBPF 输入和 CRI v1 支持 | [发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.0.11) |
| v3.0.5 | 2025-02-26 | 首个正式版本，调整目录布局和自监控指标 | [发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.0.5) |
| loongcollector-0.2.0 | 2024-11-27 | Alpha 0.2，历史背景见下文 | [发布说明](https://github.com/alibaba/loongcollector/releases/tag/loongcollector-0.2.0) |

更早的 **v2.x / v1.x** 见文末 iLogtail 发布记录或 [Releases 列表](https://github.com/alibaba/loongcollector/releases)。

## v3.4.4

- 开发自定义 Go 插件时，请迁移到[事件接口](../../developer-guide/plugin-development/plugin-development-guide.md)并重新编译。旧的 `LogGroup` 插件接口和独立 Go 运行模式已移除。
- [`input_file`](../../plugins/input/native/input-file.md) 必须是流水线中唯一的输入，`FilePaths` 只允许配置一个路径。近期新建文件的首次尾读范围有所调整。
- [`service_docker_stdout`](../../plugins/input/extended/service-docker-stdout.md) 可通过 `UsePipelineEventTags: true` 将容器字段移到事件组标签。升级前请核对依赖正文的解析、查询和告警，并检查 `global.UsingOldContentTag`。
- 新增 [DataHub](../../plugins/flusher/extended/flusher-aliyun-datahub.md) 和 [MaxCompute](../../plugins/flusher/extended/flusher-aliyun-odps.md) 输出。Prometheus 支持通过 Unix 域套接字抓取指标。Go 发送至 SLS 的超大批次会拆分，单条事件连同组标签仍超限时会丢弃并告警。

详见 [v3.4.4 发布说明和升级指南](https://github.com/alibaba/loongcollector/releases/tag/v3.4.4)。

## v3.4.1

- 此版本源码构建要求 Go 1.25.9 或更高版本。容器采集依赖 CRI v1 或 Docker API 1.40 及以上，请在升级前确认运行时版本。
- 集成 [CPU 性能剖析](../../plugins/input/native/input-cpu-profiling.md)，改进 AgentSight 和自监控事件投递。Windows 可使用 Prometheus 输入。
- 修复容器元数据内存泄漏、Pod 重建后标签未更新以及部分检查点丢失问题。

详见 [v3.4.1 发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.4.1)。

## v3.3.5

- 新增 [AgentSight](../../plugins/input/native/input_agentsight.md) 和 [Windows ETW](../../plugins/input/extended/service-etw.md) 输入。
- 多行采集支持 `whole_file`，Go 插件告警并入 C++ 核心，恢复 Linux ARM64 发布。

详见 [v3.3.5 发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.3.5)。

## v3.3.2

**此版本未提供 Linux ARM64 安装包和容器镜像。** 需要 ARM64 时，请选择 v3.3.5 或后续提供该架构的版本。

- 一次性采集配置中的 `ForceRerunWhenUpdate` 默认值改为 `false`。升级后如需在更新配置时重新执行，请显式启用。
- 优化宿主机模式下的标准输出采集。Go 容器标准输出插件改用 regexp2 做容器过滤。CRI 支持通过 `force_release_deleted_file_fd_timeout` 设置强制释放文件句柄的超时时间。
- 新增 Redis 协议采集。修复主机监控和容器管理的并发问题、旧检查点含符号链接时的路径解析错误，以及文件描述符泄漏。
- SPL 升级至 2.11.6，构建镜像升级至 2.1.14。发行镜像补充了 Kafka 等运行时依赖。

详见 [v3.3.2 发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.3.2)和[完整变更](https://github.com/alibaba/loongcollector/compare/v3.2.6...v3.3.2)。

## v3.2.6

**请勿使用此版本的容器镜像。** 官方发布说明已标明镜像存在问题。容器部署请从[最新稳定版](https://github.com/alibaba/loongcollector/releases/latest)选择适合目标架构的镜像。

- 新增原生一次性文件采集、时间过滤和转发输入，支持 MySQL 协议采集。
- 新增原生 Kafka 输出和扩展 Doris 输出。Kafka 支持动态 Topic、路由、TLS、Kerberos 和消息头。SLS 输出增加了重试统计和额外请求头。
- 容器元数据匹配迁移到 C++，兼容 Docker 29 及以上版本和 containerd 2.0 及以上版本。改进主机监控，新增基于 DCGM 的 GPU 采集。
- 引入 simdjson，改进链路序列化、处理队列的字节数限制和发送并发控制。修复检查点恢复、文件轮转、容器句柄释放、Windows 中文路径等问题。Go 升级至 1.23.12。

详见 [v3.2.6 发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.2.6)和[完整变更](https://github.com/alibaba/loongcollector/compare/v3.1.4...v3.2.6)。

## v3.1.4

- 首次提供社区版 Windows 构建，Go 升级至 1.23.10。环境变量和配置优先使用 `LOONG_` 前缀，同时保留对 `ALIYUN_` 的兼容。
- 新增 `input_static_file` 和一次性采集配置。热更新时，如果输入类型改变，采集器会先完全停止对应流水线再重新加载。
- 主机监控支持负载、内存、网络、进程、磁盘和 CPU 指标，支持向 SLS 发送多值指标。
- 新增 eBPF 文件安全事件采集，网络观测支持多份配置。修复 SPL 时间解析、容器文件句柄、检查点恢复及自监控快照等问题。

详见 [v3.1.4 发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.1.4)和[完整变更](https://github.com/alibaba/loongcollector/compare/v3.0.11...v3.1.4)。

## v3.0.11

- 引入主机监控和 `input_host` 的 CPU 指标。增强 Prometheus 目标标签处理、调度和认证。
- 新增网络观测、进程安全和网络安全等 eBPF 输入，改进 libbpf 和 BTF 兼容性。
- 新增 Kafka FlusherV2，支持 CRI v1。改进容器停止时的文件处理、异常缓冲段跳过、多行日志切分和流水线退出流程。

详见 [v3.0.11 发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.0.11)和[完整变更](https://github.com/alibaba/loongcollector/compare/v3.0.5...v3.0.11)。

## v3.0.5

这是 LoongCollector 的首个正式版本。从 iLogtail 2.x 升级时，请检查[目录布局](../loongcollector-dir.md)、[自监控指标](../../developer-guide/self-monitor/metrics/internal-metrics-description.md)和构建镜像。

- 新增内置流水线和单例输入，支持自定义自监控数据的发送目标。Prometheus 支持流式抓取与处理。
- 支持 Linux AMD64 和 ARM64，另提供兼容 glibc 2.12 的 Linux AMD64 构建。此版本没有 Windows 安装包。
- 此版本的 eBPF 流水线要求 Linux x86-64 和 4.19 及以上内核，Prometheus 采集依赖当时尚未开源的 Operator TargetAllocator。

详见 [v3.0.5 发布说明](https://github.com/alibaba/loongcollector/releases/tag/v3.0.5)和[相对 Alpha 0.2 的完整变更](https://github.com/alibaba/loongcollector/compare/loongcollector-0.2.0...v3.0.5)。

## Alpha 版（0.2）

[Alpha 0.2](https://github.com/alibaba/loongcollector/releases/tag/loongcollector-0.2.0) 在 iLogtail 日志采集的基础上扩展了指标、网络观测和本地处理能力。下列状态、性能数据和限制均对应当时的预览版本。当前能力请查阅[插件概览](../../plugins/overview.md)。

### 新特性

1. 扩展采集范围

    | 数据源 | 采集内容 | 当时的状态 |
    | --- | --- | --- |
    | [`input_container_stdio`](../../plugins/input/native/input-container-stdio.md) | 容器标准输出 | 已发布 |
    | [`service_kubernetes_meta`](../../plugins/input/extended/service-kubernetesmeta-v2.md) | Pod、Deployment 等 Kubernetes 资源及其关系 | 已发布 |
    | `input_prometheus` | Prometheus 指标 | 开发中，见[采集提案](https://github.com/alibaba/loongcollector/discussions/1920) |
    | `input_file_security`、`input_process_security`、`input_network_security` | 基于 eBPF 的文件、进程和网络安全事件 | 开发中 |
    | `input_network_observer` | 基于 eBPF 的网络观测 | 已发布，见[网络观测提案](https://github.com/alibaba/loongcollector/discussions/1919) |
    | 主机指标 | CPU、内存等系统指标以及主机和进程元数据 | 开发中，见[主机指标提案](https://github.com/alibaba/loongcollector/discussions/1921) |

2. 性能与稳定性

    * 新版容器标准输出插件支持日志轮转队列。发布时的单行日志测试中，containerd 和 Docker 环境的平均采集速率分别为 250 MB/s 和 150 MB/s。
    * 使用事件池和零拷贝优化文件采集。该版本报告的单行和多行日志平均速率分别为 300 MB/s 和 125 MB/s。实际吞吐量取决于工作负载、配置和硬件。
    * 配置热加载相互隔离，C++ 处理与发送队列按流水线隔离。

3. 可编程流水线

    * C++ 采集和发送接口插件化。开发方式见[原生输入插件](../../developer-guide/plugin-development/native-plugins/how-to-write-native-input-plugins.md)和[原生输出插件](../../developer-guide/plugin-development/native-plugins/how-to-write-native-flusher-plugins.md)。
    * C++ 输入支持组合原生或扩展处理插件，也支持 [SPL 处理](../../plugins/processor/spl/processor-spl-native.md)。当时 Go 输入接入原生处理插件仍处于[开发阶段](https://github.com/alibaba/loongcollector/issues/1917)。当前组合限制见[输入插件](../../plugins/input/inputs.md)和[处理插件](../../plugins/processor/processors.md)。

4. [管控协议 V2](https://github.com/alibaba/loongcollector/blob/main/config_server/protocol/v2/README.md)

    协议覆盖注册、心跳、配置拉取、状态和配置结果上报，支持管理持续采集配置、一次性采集配置和实例配置。该版本包含客户端支持，服务端工作见[实现讨论](https://github.com/alibaba/loongcollector/discussions/1916)。

5. [目录结构调整](../loongcollector-dir.md)

    将配置、运行日志和运行时数据分开存放。

6. [自监控改进](../../developer-guide/self-monitor/metrics/internal-metrics-description.md)

    通过内置采集配置发送自监控指标，允许用户指定输出目标。

7. [LoongCollector 官网与文档](https://cnops.com.cn/projects/loongcollector)

    项目文档从 GitBook 迁往 CnOps 社区。

### 限制说明

1. eBPF 流水线仅支持 Linux x86-64，要求内核版本不低于 4.19。
2. Prometheus 指标采集依赖当时尚未开源的 Operator TargetAllocator。
3. Alpha 0.2 未提供 Windows 安装包。

### 不兼容变更说明

1. 目录布局和文件名与 iLogtail 2.0 不同，升级时需检查脚本和挂载路径。
2. 自监控指标名称和上报方式有变化，需更新查询和告警。
3. 构建此版本时需使用相应的 LoongCollector 开发镜像，旧版 iLogtail 镜像缺少依赖。构建当前版本请参阅[源码构建](../sources/build.md)。

### 版本发布时间

2024-11-27

### 下载

| 文件名 | 系统 | 架构 | SHA-256 校验值 |
|  ----  | ----  | ----  | ----  |
|[loongcollector-0.2.0.linux-amd64.tar.gz](https://loongcollector-community-edition.oss-cn-shanghai.aliyuncs.com/0.2.0/loongcollector-0.2.0.linux-amd64.tar.gz)|Linux|x86-64|[loongcollector-0.2.0.linux-amd64.tar.gz.sha256](https://loongcollector-community-edition.oss-cn-shanghai.aliyuncs.com/0.2.0/loongcollector-0.2.0.linux-amd64.tar.gz.sha256)|
|[loongcollector-0.2.0.linux-arm64.tar.gz](https://loongcollector-community-edition.oss-cn-shanghai.aliyuncs.com/0.2.0/loongcollector-0.2.0.linux-arm64.tar.gz)|Linux|arm64|[loongcollector-0.2.0.linux-arm64.tar.gz.sha256](https://loongcollector-community-edition.oss-cn-shanghai.aliyuncs.com/0.2.0/loongcollector-0.2.0.linux-arm64.tar.gz.sha256)|

### Docker 镜像

拉取镜像：

``` bash
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector:0.2.0
```

## iLogtail 版本

[iLogtail 2.x 发布记录](release-notes-ilogtail-2x.md)

[iLogtail 1.x 发布记录](release-notes-ilogtail-1x.md)
