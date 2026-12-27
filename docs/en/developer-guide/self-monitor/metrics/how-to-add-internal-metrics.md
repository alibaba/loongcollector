# Add internal metrics

Collect metrics from native modules and Go plugins with `input_internal_metrics`. Define the category, labels, unit, and aggregation method first. Reuse existing [metric and label constants](../selfmonitor-cross-reference.md) where possible.

## Add internal metrics in C++

### How it works

- **Writers.** `WriteMetrics` in [`core/monitor/MetricManager.h`](https://github.com/alibaba/loongcollector/blob/main/core/monitor/MetricManager.h) maintains a linked list of `MetricsRecord` objects. Each record holds a category, labels, and metrics such as Counter, TimeCounter, IntGauge, and DoubleGauge.
- **Readers.** `ReadMetrics` periodically takes snapshots and converts them to `SelfMonitorMetricEvent` for consumers such as `input_internal_metrics`. The results can be exported as a [multivalue `MetricEvent` (`UntypedMultiDoubleValues`)](../../data-model-cpp.md). See the MetricEvent section for details.
- **Typical sequence.** Call `CreateMetricsRecordRef`, use `CreateCounter`, `CreateTimeCounter`, `CreateIntGauge`, or `CreateDoubleGauge` on the `MetricsRecordRef` object, then call `CommitMetricsRecordRef`. See the comments on `WriteMetrics::CreateMetricsRecordRef`.

See [`core/monitor/metric_models/MetricTypes.h`](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_models/MetricTypes.h) for metric types and macros such as `ADD_COUNTER` and `SET_GAUGE`. Check pointers before using the macros.

### Native plugins derived from `Plugin`

[`Plugin`](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/interface/Plugin.h) manages creation and submission of plugin-level records.

- In `InputInstance::Init`, `ProcessorInstance::Init`, and `FlusherInstance::Init`, the framework calls `CreateMetricsRecordRef(pluginName, PluginID)` before `Plugin::Init`. It assigns `MetricCategory::METRIC_CATEGORY_PLUGIN` and supplies labels such as `project`, `pipeline_name`, `logstore`, `plugin_type`, and `plugin_id`.
- In the plugin's `Init`, use `GetMetricsRecordRef()` to create metrics. After successful initialization, the enclosing instance submits the record with `CommitMetricsRecordRef()`. The plugin does not need to submit it again.

For example, [`InputFile::Init`](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputFile.cpp) uses `GetMetricsRecordRef()` to call `CreateIntGauge(METRIC_PLUGIN_MONITOR_FILE_TOTAL)` and works with `PluginMetricManager` as described below.

To add a plugin-level metric name, follow these steps.

1. Add a string constant to [`MetricConstants.h`](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_constants/MetricConstants.h) and the corresponding `.cpp` implementation file.
2. Instrument the collection path with `Add` or `Set`.
3. Document the metric in the [internal metric reference](internal-metrics-description.md) for operators.

### Per-source metrics (`METRIC_CATEGORY_PLUGIN_SOURCE`)

File inputs and similar plugins often need distinct labels per file or source. Combine `PluginMetricManager` and `ReentrantMetricsRecord` as shown in [`ReentrantMetricsRecord.h`](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_models/ReentrantMetricsRecord.h).

- Create a `PluginMetricManager` in `Init` with the default labels, a mapping of metric names to `MetricType`, and the category. Use `GetMetricsRecordRef()->GetLabels()` to get the default labels.
- Call `GetOrCreateReentrantMetricsRecordRef` with the additional labels to get a record and update it through methods such as `GetCounter`. When the source is retired, call `ReleaseReentrantMetricsRecordRef` with the same labels. Avoid unbounded values such as request IDs in labels.

`InputFile` and `InputStaticFile` follow this pattern with `FileServer::GetOrCreateReentrantMetricsRecordRef`.

### Metrics for pipelines, components, runners, and agents

Modules that do not inherit from `Plugin` must create and submit their own records. This snippet from [CollectionPipeline](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/CollectionPipeline.cpp) initialization omits other metrics. Retain `mMetricsRecordRef` and the metric pointers for the lifetime of the module.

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

See the `MetricCategory` static constants in [`MetricRecord.h`](https://github.com/alibaba/loongcollector/blob/main/core/monitor/metric_models/MetricRecord.h) for valid `MetricCategory` values. Match the Agent, Runner, Pipeline, Plugin, PluginSource, and Component categories in the [internal metric reference](internal-metrics-description.md).

### Dynamic labels

`WriteMetrics::CreateMetricsRecordRef` accepts `DynamicMetricLabels` of type `std::function<std::string()>` for label values determined at sample time. Captured objects must still be valid when the callback runs. Avoid blocking the sampling path.

### Verify and collect

- Use an existing `input_internal_metrics` pipeline to verify that the metrics appear in snapshots. See [Collect internal metrics](how-to-collect-internal-metrics.md).
- The TimeCounter method `Add` takes `std::chrono::nanoseconds`. The `GetValue()` method divides accumulated nanoseconds by 1000000 and returns whole milliseconds.

---

## Add internal metrics in Go

In `Init`, use `pipeline.Context` to obtain or register metric records. Use the counter, gauge, or vector APIs in `pkg/selfmonitor` and verify labels and values in unit tests. See the [Go self-monitoring API](../../plugin-development/plugin-debug/plugin-self-monitor-guide.md).
