# 如何添加自监控指标

为原生模块和 Go 插件添加指标后，可通过 `input_internal_metrics` 采集。请先确定指标类别、标签、计量单位和聚合方式，尽量复用已有的[指标和标签常量](../selfmonitor-cross-reference.md)。

## C++ 添加自监控指标

### 整体机制

- **写入侧**：`WriteMetrics`（[`core/monitor/MetricManager.h`](https://github.com/alibaba/loongcollector/blob/main/core/monitor/MetricManager.h)）维护一条 `MetricsRecord` 链表；每条记录包含 **category**、**labels**、以及若干 **Counter / TimeCounter / IntGauge / DoubleGauge**。
- **读取侧**：`ReadMetrics` 定期做快照，并转换为 `SelfMonitorMetricEvent`，供 `input_internal_metrics` 等逻辑消费，最终以[多值 `MetricEvent`（`UntypedMultiDoubleValues`）](../../data-model-cpp.md)等形式输出；详见该文档 **MetricEvent** 小节。
- **典型流程**：`CreateMetricsRecordRef` → 在 `MetricsRecordRef` 上 `CreateCounter` / `CreateTimeCounter` / `CreateIntGauge` / `CreateDoubleGauge` → `CommitMetricsRecordRef`。注释见 `WriteMetrics::CreateMetricsRecordRef`。

指标类型与宏定义见 [`core/monitor/metric_models/MetricTypes.h`](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_models/MetricTypes.h)（如 `ADD_COUNTER`、`SET_GAUGE` 等，使用前宜判空）。

### 原生插件（继承 `Plugin`）

[`Plugin`](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/interface/Plugin.h) 已封装 **插件级**记录的创建与提交：

- 在 **`InputInstance::Init` / `ProcessorInstance::Init` / `FlusherInstance::Init`** 中，框架会**先于** `Plugin::Init` 调用 `CreateMetricsRecordRef(插件名, PluginID)`，为当前插件绑定 `MetricCategory::METRIC_CATEGORY_PLUGIN`，并注入 `project`、`pipeline_name`、`logstore`、`plugin_type`、`plugin_id` 等标签。
- 在插件的 `Init` 中通过 `GetMetricsRecordRef()` 创建指标。插件初始化成功后，外层实例调用 `CommitMetricsRecordRef()` 提交记录，插件无需重复提交。

参考实现：[`InputFile::Init`](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputFile.cpp) 中在 `GetMetricsRecordRef()` 上 `CreateIntGauge(METRIC_PLUGIN_MONITOR_FILE_TOTAL)`，并结合 `PluginMetricManager`（见下）。

**新增插件级指标名**时，通常需要：

1. 在 [`MetricConstants.h`](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_constants/MetricConstants.h)（及对应 `.cpp`）中增加 **字符串常量**；
2. 在采集路径上 **`Add` / `Set`** 打点；
3. 在 [自监控指标说明](internal-metrics-description.md) 中补充文档，便于运维理解。

### 按「数据源」拆分的指标（`METRIC_CATEGORY_PLUGIN_SOURCE`）

文件类等输入往往对**每个文件（或类似维度）**需要独立 labels。此时可使用 **`PluginMetricManager`** + **`ReentrantMetricsRecord`**（[`ReentrantMetricsRecord.h`](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_models/ReentrantMetricsRecord.h)）：

- 在 `Init` 中创建 `PluginMetricManager`，传入默认标签、指标名到 `MetricType` 的映射和类别。默认标签可从 `GetMetricsRecordRef()->GetLabels()` 获取。
- 使用 `GetOrCreateReentrantMetricsRecordRef` 按附加标签获取记录，再用 `GetCounter` 等接口更新指标。数据源不再使用时，使用相同的标签调用 `ReleaseReentrantMetricsRecordRef`。避免用无界的请求 ID 作为标签。

`InputFile` / `InputStaticFile` 与 `FileServer::GetOrCreateReentrantMetricsRecordRef` 的配合即此类模式。

### Pipeline、组件、Runner、Agent 等非「单插件」场景

不继承 `Plugin` 的模块需要自行创建并提交记录。以下示例取自 [CollectionPipeline](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/CollectionPipeline.cpp) 的初始化逻辑，省略其他指标。请在模块生命周期内保留 `mMetricsRecordRef` 和指标指针。

```cpp
WriteMetrics::GetInstance()->CreateMetricsRecordRef(
    mMetricsRecordRef,
    MetricCategory::METRIC_CATEGORY_PIPELINE,
    {{METRIC_LABEL_KEY_PROJECT, mContext.GetProjectName()},
     {METRIC_LABEL_KEY_PIPELINE_NAME, mName},
     {METRIC_LABEL_KEY_LOGSTORE, mContext.GetLogstoreName()}});
mProcessorsInEventsTotal =
    mMetricsRecordRef.CreateCounter(METRIC_PIPELINE_PROCESSORS_IN_EVENTS_TOTAL);
WriteMetrics::GetInstance()->CommitMetricsRecordRef(mMetricsRecordRef);
```

`MetricCategory` 取值见 [`MetricRecord.h`](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_models/MetricRecord.h) 中 `MetricCategory` 静态常量，需与 [自监控指标说明](internal-metrics-description.md) 中的 **Agent / Runner / Pipeline / Plugin / PluginSource / Component** 分级一致。

### 动态标签

`WriteMetrics::CreateMetricsRecordRef` 支持 **`DynamicMetricLabels`**（`std::function<std::string()>`），用于采样时刻才确定的标签值；回调执行时，捕获的对象必须仍然有效。避免在采样路径中执行阻塞操作。

### 验证与采集

- 指标是否进入快照，可由现有 **`input_internal_metrics`** 采集配置验证，步骤见 [如何收集自监控指标](how-to-collect-internal-metrics.md)。
- **TimeCounter** 的 `Add` 接收 **`std::chrono::nanoseconds`**，`GetValue()` 将累计纳秒数除以 1000000，返回整数毫秒。

---

## Golang 添加自监控指标

Go 插件在 `Init` 中通过 `pipeline.Context` 获取或注册指标记录。使用 `pkg/selfmonitor` 的计数器、Gauge 或向量接口，并用单元测试核对标签与数值。参见 [Go 自监控指标接口](../../plugin-development/plugin-debug/plugin-self-monitor-guide.md)。
