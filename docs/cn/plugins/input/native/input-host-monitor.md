# 主机监控数据（原生插件）

## 简介

`input_host_monitor` 插件定期采集宿主机的 CPU、内存、磁盘、网络、系统负载、进程等监控指标。

源代码：[InputHostMonitor.cpp](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputHostMonitor.cpp)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.3.2 及以上

## 配置参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 固定为 `input_host_monitor` |
| Interval | uint | 否 | 15 | 采集周期（秒）。最小 5 秒，小于 5 时按 5 处理。 |
| EnableCPU | bool | 否 | true | 是否启用 CPU 指标采集 |
| EnableSystem | bool | 否 | true | 是否启用系统负载等指标采集 |
| EnableMemory | bool | 否 | true | 是否启用内存指标采集 |
| EnableDisk | bool | 否 | true | 是否启用磁盘指标采集 |
| EnableProcess | bool | 否 | true | 是否启用进程指标采集 |
| EnableNet | bool | 否 | true | 是否启用网络指标采集 |
| EnableGPU | bool | 否 | true | 是否启用 GPU 指标采集。需要可访问的设备和匹配的驱动环境。 |

## 样例

在 Linux 主机上每 10 秒采集一次，将指标写到工作目录。此例关闭进程和 GPU 采集。

```yaml
inputs:
  - Type: input_host_monitor
    Interval: 10
    EnableCPU: true
    EnableSystem: true
    EnableMemory: true
    EnableDisk: true
    EnableProcess: false
    EnableNet: true
    EnableGPU: false
flushers:
  - Type: flusher_file
    FilePath: ./host_metrics.log
```
