# 处理插件

## 概述

处理插件按配置顺序解析、过滤或转换事件。选择处理插件时，先看输入产生的事件类型，再核对插件读写的字段。

### 原生插件

使用 C++ 实现，包含正则表达式、JSON、分隔符解析、时间处理和脱敏等常用操作。

### 扩展插件

[扩展插件](extended/README.md)使用 Go 实现，可处理原生输入或 Go 输入。各插件对日志、指标和链路的处理方式见[插件概览](../overview.md)。

### SPL 处理

[`processor_spl`](spl/processor-spl-native.md) 在一条 SPL 语句中串联多个操作。需要支持 SPL 的 Linux 构建，并启用 `enable_processor_spl`。

## 特性对比

| 类型 | 输入要求 | 组合方式 |
| --- | --- | --- |
| 原生插件 | 原生输入 | 可串联多个原生插件，再接 Go 插件 |
| 扩展插件 | 原生或 Go 输入 | 后续只能使用 Go 处理插件 |
| SPL 处理 | 原生输入 | 独占 `processors` 列表 |

## 使用约束与限制

### 原生处理插件支持的输入插件

以下原生输入可进入原生处理链。每种处理插件只处理其支持的事件类型，例如文本解析插件需要含有源字段的日志事件。

| 输入插件 | 说明 |
|---------|------|
| [`input_agentsight`](../input/native/input_agentsight.md) | AgentSight 事件 |
| [`input_container_stdio`](../input/native/input-container-stdio.md) | 容器标准输出插件 |
| [`input_cpu_profiling`](../input/native/input-cpu-profiling.md) | CPU 性能剖析 |
| [`input_file`](../input/native/input-file.md) | 文本日志输入插件 |
| [`input_file_security`](../input/native/input-file-security.md) | 文件安全监控插件 |
| [`input_forward`](../input/native/input-forward.md) | 转发输入插件 |
| [`input_host_meta`](../input/native/input-host-meta.md) | 主机元数据采集 |
| [`input_host_monitor`](../input/native/input-host-monitor.md) | 主机监控数据采集 |
| [`input_internal_alarms`](../input/native/input-internal-alarms.md) | 自监控告警 |
| [`input_internal_config_container_info`](../input/inputs.md#原生插件) | 容器匹配快照 |
| [`input_internal_metrics`](../input/native/input-internal-metrics.md) | 自监控指标 |
| [`input_network_observer`](../input/native/input-network-observer.md) | eBPF 网络可观测 |
| [`input_network_security`](../input/native/input-network-security.md) | eBPF 网络安全 |
| [`input_process_security`](../input/native/input-process-security.md) | eBPF 进程安全 |
| [`input_prometheus`](../input/native/input-prometheus.md) | Prometheus 抓取 |
| [`input_static_file_onetime`](../input/native/input-static-file-onetime.md) | 一次性文件采集 |

上表按 **Type** 字典序排列。更多输入插件说明见[输入插件文档](../input/inputs.md)。

### 插件组合规则

本机诊断日志插件 `input_internal_agent_logs_onetime` 自行组装处理步骤，请省略 `processors`。其余输入可按以下规则选择处理链。

#### 1. 单一插件模式

- 原生输入可以只接原生处理插件。若需要 SPL，请将 `processor_spl` 作为唯一的处理插件。
- 原生或 Go 输入都可以只接 Go 处理插件。

#### 2. 级联模式

原生输入可先经过原生处理插件，再交给 Go 处理插件。处理链一旦进入 Go 阶段，后面就不能再配置原生处理插件。此时原生输出仅支持一个 `flusher_sls`。

## 选型建议

单一解析步骤可直接选用对应的处理插件。需要多个步骤时，按处理顺序列出每一步的输入字段和保留字段，再用一条成功样本和一条异常样本检查输出，尤其要确认解析失败或过滤时是否丢弃原文。
