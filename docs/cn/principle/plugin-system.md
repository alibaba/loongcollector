# 插件系统

LoongCollector 支持原生 C++ 插件和 Go 扩展插件。本文说明主进程如何加载插件、传递事件和更新配置。各类插件的组合限制见[采集配置](../configuration/collection-config.md#格式)。

## 背景

LoongCollector 作为日志服务的采集 Agent，已在 100 万台以上的机器上运行，为万级别的应用提供服务。为融入开源生态并满足持续丰富的接入需求，我们从 **iLogtail（2.x 及以前）** 起演进插件系统；今日 **LoongCollector** 在统一数据模型下接入多种数据源与处理逻辑，已覆盖 HTTP、MySQL 查询、Binlog 等场景（以当前版本已实现的插件为准）。

下文说明插件系统的实现原理、模块组成与若干设计要点。

## 实现原理

以下以 Linux 为例。C++ 主进程负责读取配置并管理流水线。全原生流程可直接在 C++ 中完成。使用 Go 插件时，主进程通过动态库加载 Go 运行时和已注册的插件。

```mermaid
graph TD
  core["C++ 主进程"] -->|LoadPipeline / Start| base["libGoPluginBase.so"]
  core -->|注册回调| adapter["libGoPluginAdapter.so"]
  base -->|发送到原生 SLS 插件| adapter
  adapter -->|SendPipelineEventGroup| queue["C++ 发送队列"]
  base -->|Go 输出插件| target["下游服务或文件"]
  queue --> sls["SLS"]
```

* [LogtailPlugin](https://github.com/alibaba/loongcollector/blob/main/core/go_pipeline/LogtailPlugin.cpp) 加载 `libGoPluginAdapter.so`，校验版本并注册检查发送队列和回传事件组的回调。
* 主进程加载 `libGoPluginBase.so`，解析 [Go 导出函数](https://github.com/alibaba/loongcollector/blob/main/plugin_main/plugin_export.go)，通过 `InitPluginBaseV2` 初始化 Go 侧运行环境。部署时请使用同一构建产物中的主程序和动态库。
* `LoadPipeline` 加载配置的 Go 部分，`Start` 启动对应的流水线。Go 输入直接生成事件组。原生输入需要 Go 处理或输出时，主进程通过 `ProcessPipelineEventGroup` 传入序列化的事件组。
* Go 输出插件可以直接写入下游。连接原生 `flusher_sls` 时，Go 侧通过适配库将事件组交还 C++ 发送链路。

## 系统组成及设计

### 整体架构

下图展示经过 Go 处理和输出的典型流程。省略处理插件时，输入直接进入聚合阶段。

```mermaid
graph TD
  inA["输入 A"] --> proc["按配置顺序处理事件"]
  inB["输入 B"] --> proc
  proc --> agg["聚合与刷新"]
  agg --> outA["输出 A"]
  agg --> outB["输出 B"]
```

* **Input** 产生事件。允许多个输入时，它们可以并行采集。同一配置不能混用原生输入和 Go 输入。`input_file`、`input_container_stdio` 和 `input_static_file_onetime` 各自都要求独占输入阶段。
* **Processor** 按配置顺序处理事件。原生输入可以接原生处理插件，再接 Go 处理插件。Go 输入只能接 Go 处理插件。
* **Aggregator** 将事件组交给发送阶段。Go 流程最多显式配置一个聚合插件，省略时使用[上下文聚合](../plugins/aggregator/aggregator-context.md)。全原生流程由输出插件组批，省略 `aggregators`。
* **Flusher** 将处理结果写入一个或多个目标。经过 Go 的流程可以配置多个 Go 输出，原生输出只允许一个 `flusher_sls`。按 `Match` 分流仅适用于全原生流程。

### 系统设计

插件管理器负责实例生命周期、队列和定时刷新。插件通过 [pipeline.Context](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/context.go) 取得配置上下文、注册监控指标并读写检查点。

#### 使用 Go 语言实现

Go 扩展将插件工厂注册到对应的插件表中，构建时通过 [plugins.yml](https://github.com/alibaba/loongcollector/blob/main/plugins.yml) 选择要导入的包。不同配置使用各自的插件实例，仍共享同一进程。请避免在包级变量中保存单个采集配置的状态，并在停止插件时释放连接、定时器和后台协程。详见[插件开发指南](../developer-guide/plugin-development/plugin-development-guide.md)。

### 动态更新配置

主进程扫描[持续采集配置目录](../configuration/collection-config.md#存放位置与类别)，识别新增、修改和删除的配置。Go 侧按配置名管理流水线。

1. 新增配置时，主进程加载并启动对应的流水线。
2. 更新配置时，停止旧实例并加载新配置。插件应处理停止时的待发送数据，并在新实例初始化时按需恢复检查点。
3. 删除配置时，停止对应的流水线并释放相关资源。`Stop` 的 `removedFlag` 用于区分删除和普通停止。

热加载能更新已编译插件的配置。新增插件代码仍需重新构建和部署。更新前应在测试环境核对日志连续性、重复数据和失败恢复行为。

### 统一 Statistics、Alarm

Go 插件使用 `pkg/selfmonitor` 注册指标并记录告警。主进程通过 `GetGoSelfMonitorMetricsPB` 和 `GetGoSelfMonitorAlarmsPB` 读取相应数据，解析后调用 `FreeSelfMonitorPB` 释放缓冲区。

```mermaid
graph TD
  go["Go 插件"] --> metrics["Go 自监控指标"]
  go --> alarms["Go 告警"]
  metrics --> cm["C++ 指标管理"]
  alarms --> ca["C++ 告警管理"]
  cm --> im["input_internal_metrics"]
  ca --> ia["input_internal_alarms"]
```

配置 [input_internal_metrics](../plugins/input/native/input-internal-metrics.md) 和 [input_internal_alarms](../plugins/input/native/input-internal-alarms.md) 可以采集这些数据。自监控的输出路径应避免再次产生同类告警。

### Checkpoint

订阅数据库变更等有状态插件需要记录采集位点。以下是 `pipeline.Context` 中的检查点接口。

```go
type CheckpointStore interface {
    SaveCheckPoint(key string, value []byte) error
    GetCheckPoint(key string) (value []byte, exist bool)
    SaveCheckPointObject(key string, obj interface{}) error
    GetCheckPointObject(key string, obj interface{}) (exist bool)
}
```

[检查点管理器](https://github.com/alibaba/loongcollector/blob/main/pluginmanager/checkpoint_manager.go) 按配置名和键保存数据。为同一配置中的不同数据源选择不同的键。保存时处理错误，读取时区分首次启动与已有位点，并定义位点过期时的恢复策略。检查点记录的是插件选择保存的进度，能否避免重复或丢失还取决于保存时机和下游确认机制。
