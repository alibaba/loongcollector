# 主机元信息采集

## 简介

`input_host_meta` 是 Linux 上的全局单例输入，定时生成主机上进程的实体和关联日志。若需要 CPU、内存、磁盘等硬件元数据，请参阅 [`metric_meta_host`](../extended/metric-meta-host.md)。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.2.6 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，无默认值（必填） | 插件类型，固定为 `input_host_meta`。 |
| Interval | uint，15 | 采集间隔，单位为秒。小于 5 时按 5 秒处理。 |

## 样例

* 采集配置

首次采集只建立 CPU 使用率基线。等待至少两个采集周期，再检查标准输出。只有已取得前后两次采样的进程才参与筛选，每轮最多输出 20 个进程的实体和关联信息。

```yaml
enable: true
inputs:
  - Type: input_host_meta
    Interval: 5
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

以下是进程实体日志的部分字段。`__keep_alive_seconds__` 是上报间隔的两倍，示例中为 10 秒。还会输出进程和主机的关联日志。

```json
{
  "__domain__":"infra",
  "__entity_type__":"acs.ecs.process",
  "__entity_id__":"8a1aee58dcdea68434e058e48e39f965",
  "__first_observed_time__":"1735348941",
  "__last_observed_time__":"1736163039",
  "__keep_alive_seconds__":"10",
  "pid":"84450",
  "ppid":"0",
  "comm":"sh",
  "ktime":"1735348941"
}
```
