# GPU 指标

## 简介

`service_gpu_metric` 在 Linux 上通过 NVIDIA 管理库（NVML）读取 GPU 数据。请先确认驱动和 NVML 可用，运行采集器的用户有权访问设备。每块 GPU 的数据以一条日志事件输出。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| --- | --- | --- |
| Type | string，必填 | 固定为 `service_gpu_metric`。 |
| CollectIntervalMs | int，1000 | 采集间隔，单位为毫秒。非正数按 1000 处理。 |

## 样例

* 采集配置

```yaml
enable: true
inputs:
  - Type: service_gpu_metric
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出中的设备字段示例

```json
{
    "metric_type":"gpu",
    "device":"0",
    "gpu_power_usage":"7",
    "gpu_temperature":"36",
    "gpu_util":"0",
    "gpu_total_memory":"7611",
    "gpu_free_memory":"7611",
    "gpu_memory_util":"0",
    "gpu_used_memory":"0"
}
```

## 采集指标含义

| 名称 | 说明 |
| --- | --- |
| metric_type | 固定为 `gpu`。 |
| device | 从 0 开始的设备编号。 |
| gpu_power_usage | 功耗，单位为瓦。插件将毫瓦值除以 1000，取整数。 |
| gpu_temperature | GPU 温度，单位为摄氏度。 |
| gpu_util | 采样周期内 GPU 正在执行内核的时间占比，单位为百分比。 |
| gpu_memory_util | 采样周期内读写显存的时间占比，单位为百分比。含义见 [NVML 利用率定义](https://docs.nvidia.com/deploy/nvml-api/latest/api/structnvmlUtilization__t.html)。 |
| gpu_used_memory | 已使用的显存，单位为 MiB。 |
| gpu_total_memory | 显存总量，单位为 MiB。 |
| gpu_free_memory | 剩余显存，单位为 MiB。 |
