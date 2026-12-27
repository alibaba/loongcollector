# 输入插件

输入插件从文件、网络、系统接口或外部服务获取数据，并将事件组交给后续插件。选择时先核对数据源、运行平台和[事件类型](../overview.md#输入)。

## 插件类型介绍

### 原生插件

原生插件由 C++ 核心注册。部分插件需要特定平台、编译选项或实例级开关。

| 名称 | 提供方 | 功能简介 |
| ------------------------------------------------------------------------------ | -------- | ------------------------------------- |
| `input_agentsight`<br>[AgentSight](native/input_agentsight.md) | SLS 官方 | AgentSight 可观测数据采集。 |
| `input_container_stdio`<br>[容器标准输出](native/input-container-stdio.md) | SLS 官方 | 从容器标准输出/标准错误流中采集日志。 |
| `input_cpu_profiling`<br>[CPU 性能剖析数据](native/input-cpu-profiling.md) | SLS 官方 | CPU 性能剖析数据采集。 |
| `input_file`<br>[文本日志](native/input-file.md) | SLS 官方 | 文本采集。 |
| `input_file_security`<br>[文件安全数据](native/input-file-security.md) | SLS 官方 | 文件安全数据采集。 |
| `input_forward`<br>[转发输入](native/input-forward.md) | SLS 官方 | 接收来自其他实例或系统的数据转发。 |
| `input_host_meta`<br>[主机元数据](native/input-host-meta.md) | SLS 官方 | 定时采集主机、进程及关联关系等元数据。 |
| `input_host_monitor`<br>[主机监控数据](native/input-host-monitor.md) | SLS 官方 | 采集主机 CPU/内存/磁盘/网络等指标。 |
| `input_internal_agent_logs_onetime`<br>[本机诊断日志（一次性）](native/input-internal-agent-logs.md) | SLS 官方 | 一次性采集本机运行日志与文本配置。 |
| `input_internal_alarms`<br>[自监控告警数据](native/input-internal-alarms.md) | SLS 官方 | 导出自监控告警数据。 |
| `input_internal_config_container_info`<br>[容器匹配信息](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputInternalMatchedContainerInfo.cpp) | SLS 官方 | 输出容器与采集配置的匹配快照。只需指定 `Type`，无插件专属必填参数。 |
| `input_internal_metrics`<br>[自监控指标数据](native/input-internal-metrics.md) | SLS 官方 | 导出自监控指标数据。 |
| `input_network_observer`<br>[网络可观测数据](native/input-network-observer.md) | SLS 官方 | 网络可观测数据采集。 |
| `input_network_security`<br>[网络安全数据](native/input-network-security.md) | SLS 官方 | 网络安全数据采集。 |
| `input_process_security`<br>[进程安全数据](native/input-process-security.md) | SLS 官方 | 进程安全数据采集。 |
| `input_prometheus`<br>[Prometheus 抓取](native/input-prometheus.md) | SLS 官方 | 按 `ScrapeConfig` 抓取指标。 |
| `input_static_file_onetime`<br>[一次性文件采集](native/input-static-file-onetime.md) | SLS 官方 | 一次性文件采集。 |

上表按插件 **Type** 字典序排列。

### 扩展插件

Go 扩展插件可按间隔采集数据（MetricInput），也可持续监听或订阅数据源（ServiceInput）。

| 名称 | 提供方 | 功能简介 |
| ------------------------------------------------------------------------------------- | ----------------------------------------------------- | -------------------------------------------------------------------------------- |
| `input_command`<br>[脚本输出采集](extended/input-command.md) | 社区<br>[didachuxing](https://github.com/didachuxing) | 定期执行脚本并采集标准输出。默认仅包含在 Linux 构建中。 |
| `metric_debug_file`<br>[文本日志（debug）](extended/metric-debug-file.md) | SLS 官方 | 读取文件内容，用于调试。 |
| `metric_input_example`<br>[MetricInput 示例插件](extended/metric-input-example.md) | SLS 官方 | MetricInput 示例插件。 |
| `metric_input_netping`<br>[网络连通性监控](extended/metric-input-netping.md) | 社区 | 通过 ICMP、TCP 和 HTTP 探测网络连通性并输出指标。 |
| `metric_meta_host`<br>[主机元数据](extended/metric-meta-host.md) | SLS 官方 | 主机元数据。 |
| `metric_mock`<br>[模拟指标（调试）](extended/metric-mock.md) | SLS 官方 | 定时生成单值和多值测试指标。 |
| `metric_system_v2`<br>[主机监控数据](extended/metric-system.md) | SLS 官方 | 主机监控数据。 |
| `service_canal`<br>[MySQL Binlog](extended/service-canal.md) | SLS 官方 | 将 MySQL Binlog 输入到 LoongCollector。 |
| `service_docker_stdout`<br>[容器标准输出](extended/service-docker-stdout.md) | SLS 官方 | 从容器标准输出/标准错误流中采集日志。 |
| `service_etw`<br>[Windows ETW 数据](extended/service-etw.md) | SLS 官方 | 采集 Windows ETW（Event Tracing for Windows）实时事件。 |
| `service_go_profile`<br>[Go 性能剖析](extended/service-goprofile.md) | SLS 官方 | 采集 Go pprof 性能数据。 |
| `service_gpu_metric`<br>[GPU 数据](extended/service-gpu.md) | SLS 官方 | 采集 NVIDIA GPU 指标。 |
| `service_http_server`<br>[HTTP 数据](extended/service-http-server.md) | SLS 官方 | 通过 TCP 或 Unix 域套接字接收 HTTP 请求，支持 SLS、OTLP 等格式。 |
| `service_input_example`<br>[ServiceInput 示例插件](extended/service-input-example.md) | SLS 官方 | ServiceInput 示例插件。 |
| `service_journal`<br>[Journal 数据](extended/service-journal.md) | SLS 官方 | 从 Linux 的二进制日志文件中读取 systemd Journal 日志。 |
| `service_kafka`<br>[Kafka](extended/service-kafka.md) | SLS 官方 | 将 Kafka 数据输入到 LoongCollector。 |
| `service_kubernetes_meta`<br>[Kubernetes 元数据](extended/service-kubernetesmeta-v2.md) | SLS 官方 | 在集群内采集 K8s 资源元数据并提供查询接口（插件 Type：`service_kubernetes_meta`）。 |
| `service_mock`<br>[模拟日志（调试）](extended/service-mock.md) | SLS 官方 | 按指定速率生成测试日志。 |
| `service_mssql`<br>[SQL Server 查询数据](extended/service-mssql.md) | SLS 官方 | 采集 SQL Server 查询结果。 |
| `service_otlp`<br>[OTLP 数据](extended/service-otlp.md) | 社区<br>[Zhu Shunjia](https://github.com/shunjiazhu) | 通过 HTTP 或 gRPC 接收 OTLP 数据。 |
| `service_pgsql`<br>[PostgreSQL 查询数据](extended/service-pgsql.md) | SLS 官方 | 采集 PostgreSQL 查询结果。 |
| `service_snmp`<br>[通过 SNMP 采集设备信息](extended/service-snmp.md) | SLS 官方 | 通过 SNMP 采集设备信息。 |
| `service_syslog`<br>[Syslog 数据](extended/service-syslog.md) | SLS 官方 | 采集 Syslog 消息。 |
| `service_wineventlog`<br>[Windows 事件日志](extended/service-wineventlog.md) | SLS 官方 | 订阅 Windows 事件日志通道。 |

上表按插件 **Type** 字典序排列。

## 插件特性对比

| 特性 | 原生插件 | 扩展插件 |
| --- | --- | --- |
| 实现语言 | C++ | Go |
| 后续处理 | 原生、Go 或独立的 SPL 处理 | Go 处理插件 |
| 常见场景 | 文件、容器、主机监控 | 数据库、消息队列、协议接收 |

## 选型建议

持续跟踪文本文件可使用 [`input_file`](native/input-file.md)。一次性导入历史日志可使用 [`input_static_file_onetime`](native/input-static-file-onetime.md)。接入外部服务时，先核对认证方式、数据格式和重连后的起始位置。

## 使用说明

- 同一采集配置只能使用同一类输入。`input_file`、`input_container_stdio`、`input_static_file_onetime` 各自都必须单独使用。
- `input_internal_metrics`、`input_internal_alarms`、`input_internal_config_container_info`、`input_host_meta`、`input_process_security`、`input_file_security`、`input_network_security` 和 `input_agentsight` 是全局单例。每种插件在一个进程中只允许一个实例，且必须是所属配置的唯一输入。
- 参见[处理插件的组合规则](../processor/processors.md#插件组合规则)和[采集配置](../../configuration/collection-config.md)。

**容器匹配快照**

排查容器筛选时，先单独加载以下采集配置，确认它已启动。快照包含容器标识和配置信息，请限制输出的访问权限。

```yaml
enable: true
inputs:
  - Type: input_internal_config_container_info
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

然后在业务配置的 [`input_container_stdio`](native/input-container-stdio.md#配置参数) 或已启用容器发现的 [`input_file`](native/input-file.md#配置参数) 下设置 `CollectingContainersMeta: true`，与 `ContainerFilters` 同级。加载业务配置后，按 `type=container_config_result` 和 `config_name` 查找快照。配置名中第一个 `$` 后还有字符时，`config_name` 只保留该符号后面的部分。

`input.path_exist_container_ids` 列出映射到已有目录的容器，`input.path_not_exist_container_ids` 列出没有找到对应目录的容器。ID 最多保留前 12 个字符，用分号分隔。刚启动时列表可能为空。目录存在不代表已经读到日志，请再向目标容器写入一条测试记录并核对输出。

容器发现不会在每次轮询时都输出快照。匹配结果更新时会发送快照，缓存的结果每 12 小时重发一次。若错过首次结果，可在测试环境中新建一个符合筛选条件的容器，再查看输出。

[当前实现](https://github.com/alibaba/loongcollector/blob/main/core/container_manager/ContainerManager.cpp)在快照中固定填入 `input.source_addresses=stdout`、`input.type=input_docker_stdout` 和 `flusher.type=flusher_sls`。请从实际采集配置中确认插件类型和发送目标。
