# 本地文件

## 简介

`flusher_file` 使用 [spdlog](https://github.com/gabime/spdlog) 将数据写入本地轮转文件。它仅支持纯原生流水线。需要从 Go 插件写入本地文件时，请配置 [`flusher_stdout`](../extended/flusher-stdout.md) 的 `FileName`。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型，固定为 `flusher_file`。 |
| FilePath | string | 是 | / | 目标文件路径。相对路径以进程工作目录为基准，建议指定采集范围以外的可写绝对路径。 |
| MaxFileSize | uint | 否 | 10485760 | 单个文件最大字节数，超过后触发轮转（默认 10 MiB）。 |
| MaxFiles | uint | 否 | 10 | 轮转文件最大个数（不含当前活跃文件），超出后最旧文件被删除。 |
| Match | object | 否 | 无 | 按事件类型或组标签选择目标。配置多个输出时请遵循[路由规则](router.md)。 |

## 样例

本例将 LoongCollector 自监控指标写入本地文件。一个进程只允许启用一份 [`input_internal_metrics`](../../input/native/input-internal-metrics.md) 配置。若已启用，请在原配置上修改，避免重复加载。

```yaml
enable: true
inputs:
  - Type: input_internal_metrics
    Agent:
      Enable: true
      Interval: 1
    Runner:
      Enable: true
      Interval: 1
    Pipeline:
      Enable: true
      Interval: 1
    Plugin:
      Enable: true
      Interval: 10
    Component:
      Enable: true
      Interval: 10
    PluginSource:
      Enable: true
      Interval: 10
flushers:
  - Type: flusher_file
    FilePath: self_monitor/self_metrics.log
```

在进程工作目录下查看 `self_monitor/self_metrics.log`。按上述间隔，启动约 1 分钟后可以查看 `agent` 指标，约 10 分钟后再查看 `component` 指标。如需缩短验证时间，可将 `Component.Interval` 设为 `1`。下面是一条格式化后的 `component` 记录。

```json
{
    "__labels__": {
        "component_name": "process_queue",
        "pipeline_name": "pipeline-demo",
        "project": "",
        "queue_type": "bounded"
    },
    "__name__": "component",
    "__time__": 1735127390,
    "__value__": {
        "fetch_times_total": 6000.0,
        "in_items_total": 0.0,
        "in_size_bytes": 0.0,
        "out_items_total": 0.0,
        "queue_size": 0.0,
        "queue_size_bytes": 0.0,
        "total_delay_ms": 0.0,
        "valid_fetch_times_total": 0.0,
        "valid_to_push_status": 1.0
    }
}
```
