# Plugin system

LoongCollector supports native C++ plugins and Go plugins. This page describes how the main process loads plugins, passes events between them, and updates configurations. For restrictions on combining plugins, see [Collection configuration](../configuration/collection-config.md#format).

## Background

As the collection agent for Simple Log Service, LoongCollector has run on more than a million machines serving tens of thousands of applications. We began developing the plugin system in **iLogtail (2.x and earlier)** to work with the open source ecosystem and meet growing demand for integrations. Today, **LoongCollector** brings data from sources such as HTTP, MySQL queries, and MySQL binary logs into a common data model for processing. Available plugins depend on the release.

This page explains how the plugin system works, describes its components, and discusses key design decisions.

## How it works

This example uses Linux. The main C++ process reads configurations and manages pipelines. An all-native pipeline runs entirely in C++. When the pipeline uses Go plugins, the main process loads the Go runtime and registered plugins through shared libraries.

```mermaid
graph TD
  core["Main C++ process"] -->|LoadPipeline / Start| base["libGoPluginBase.so"]
  core -->|Register callbacks| adapter["libGoPluginAdapter.so"]
  base -->|Send to native SLS flusher| adapter
  adapter -->|SendPipelineEventGroup| queue["C++ send queue"]
  base -->|Go flusher| target["Downstream service or file"]
  queue --> sls["SLS"]
```

* [LogtailPlugin](https://github.com/alibaba/loongcollector/blob/main/core/go_pipeline/LogtailPlugin.cpp) loads `libGoPluginAdapter.so`, checks its version, and registers callbacks to check the send queue and pass event groups back to C++.
* The main process loads `libGoPluginBase.so`, resolves the [exported Go functions](https://github.com/alibaba/loongcollector/blob/main/plugin_main/plugin_export.go), and calls `InitPluginBaseV2` to initialize the Go runtime environment. Deploy the main executable and shared libraries from the same build.
* `LoadPipeline` loads the Go portion of the configuration and `Start` starts the pipeline. Go inputs produce event groups directly. When a native input needs a Go processor or flusher, the main process passes serialized event groups to `ProcessPipelineEventGroup`.
* Go flushers can write directly to downstream services. If the pipeline uses the native `flusher_sls`, Go passes event groups back to the C++ sender through the adapter library.

## Components and design

### Architecture

This diagram shows a typical pipeline with Go processors and flushers. When no processors are configured, events go directly from the inputs to the aggregator.

```mermaid
graph TD
  inA["Input A"] --> proc["Process events in configuration order"]
  inB["Input B"] --> proc
  proc --> agg["Aggregate and flush"]
  agg --> outA["Flusher A"]
  agg --> outB["Flusher B"]
```

* **Inputs** produce events. When multiple inputs are allowed, they can collect data in parallel. A configuration cannot mix native and Go inputs. Each of `input_file`, `input_container_stdio`, and `input_static_file_onetime` must be the only input in its pipeline.
* **Processors** handle events in configuration order. Native inputs can feed native processors followed by Go processors. Go inputs support only Go processors.
* **Aggregators** pass event groups to the delivery stage. A pipeline that uses Go accepts at most one explicit aggregator and defaults to [context aggregation](../plugins/aggregator/aggregator-context.md). In an all-native pipeline, flushers batch the events. Omit `aggregators`.
* **Flushers** write results to one or more destinations. A pipeline that uses Go can have multiple Go flushers or a single native `flusher_sls`. Routing with `Match` is available only in all-native pipelines.

### System design

The plugin manager handles instance lifecycles, queues, and periodic flushing. Plugins use [pipeline.Context](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/context.go) to access configuration context, register metrics, and read and write checkpoints.

#### Go implementation

Go plugins register factories in the corresponding plugin registries. At build time, [plugins.yml](https://github.com/alibaba/loongcollector/blob/main/plugins.yml) selects the packages to import. Each configuration has its own plugin instances, but all instances share a process. Keep per-configuration state out of package-level variables. Release connections, stop timers, and shut down background goroutines when a plugin stops. See the [plugin development guide](../developer-guide/plugin-development/plugin-development-guide.md).

### Dynamic configuration updates

The main process scans the [continuous collection configuration directory](../configuration/collection-config.md#locations-and-configuration-types) for added, changed, and deleted configurations. The Go plugin manager identifies pipelines by configuration name.

1. When a configuration is added, the main process loads and starts its pipeline.
2. When a configuration changes, the old instance stops and the new configuration loads. Plugins should handle pending data on shutdown and restore checkpoints as needed during initialization.
3. When a configuration is deleted, its pipeline stops and releases the associated resources. The `Stop` method uses `removedFlag` to distinguish deletion from a normal stop.

Hot reload updates the configuration of plugins already built into the collector. Adding plugin code requires a new build and deployment. Before rolling out a change, check for gaps and duplicates in the logs and test failure recovery in a test environment.

### Unified metrics and alarms

Go plugins use `pkg/selfmonitor` to register metrics and record alarms. The main process reads the data through `GetGoSelfMonitorMetricsPB` and `GetGoSelfMonitorAlarmsPB`, parses it, and calls `FreeSelfMonitorPB` to release the buffers.

```mermaid
graph TD
  go["Go plugins"] --> metrics["Internal Go metrics"]
  go --> alarms["Go alarms"]
  metrics --> cm["C++ metrics manager"]
  alarms --> ca["C++ alarm manager"]
  cm --> im["input_internal_metrics"]
  ca --> ia["input_internal_alarms"]
```

Configure [input_internal_metrics](../plugins/input/native/input-internal-metrics.md) and [input_internal_alarms](../plugins/input/native/input-internal-alarms.md) to collect this data. Choose a destination for self-monitoring data that will not trigger the same alarms again.

### Checkpoint

Stateful plugins such as database change subscribers need to record their position in the source stream. The following methods in `pipeline.Context` manage checkpoints.

```go
type CheckpointStore interface {
    SaveCheckPoint(key string, value []byte) error
    GetCheckPoint(key string) (value []byte, exist bool)
    SaveCheckPointObject(key string, obj interface{}) error
    GetCheckPointObject(key string, obj interface{}) (exist bool)
}
```

The [checkpoint manager](https://github.com/alibaba/loongcollector/blob/main/pluginmanager/checkpoint_manager.go) stores data by configuration name and key. Use distinct keys for different sources in a configuration. Handle write errors, distinguish the first run from a restart with a saved position, and define how to recover from an expired checkpoint. A checkpoint records the progress the plugin chooses to save. Whether events can be duplicated or lost also depends on when the plugin saves its position and how the destination acknowledges delivery.
