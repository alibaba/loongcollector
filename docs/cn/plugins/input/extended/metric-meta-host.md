# 主机元数据

## 简介

`metric_meta_host` 将主机和进程元数据作为日志事件输出。主机事件包含 CPU、内存等所选类别的信息。进程事件包含进程号、命令行和可执行文件路径。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.1.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `metric_meta_host`。 |
| CPU | bool | 否 | 采集 CPU 信息，默认 `true`。 |
| Memory | bool | 否 | 采集内存信息，默认 `true`。 |
| Net | bool | 否 | 采集网络信息，默认 `false`。 |
| Disk | bool | 否 | 采集磁盘信息，默认 `false`。 |
| Process | bool | 否 | 采集进程信息，默认 `false`。开启前请评估命令行参数中是否含敏感数据。 |
| ProcessNamesRegex | string 数组 | 否 | 进程过滤正则表达式。Linux 下命令行或可执行文件路径命中任意一项即匹配。没有有效表达式时不按名称过滤。 |
| Labels | map[string]string | 否 | 添加到主机和进程元数据中的自定义标签。 |
| ProcessIntervalRound | int64 | 否 | 进程采集间隔，单位为采集轮数，默认 5，须为正整数。启用后第一轮就会采集进程。 |
| IntervalMs | int | 否 | 每轮采集的间隔，单位为毫秒。默认继承 `global.InputIntervalMs`。 |

## 样例

每 10 秒采集一次主机信息，每 6 轮采集一次与 `loongcollector` 匹配的进程信息。

### 采集配置

```yaml
enable: true
inputs:
  - Type: metric_meta_host
    CPU: true
    Memory: true
    Net: true
    Disk: true
    Process: true
    IntervalMs: 10000
    ProcessIntervalRound: 6
    ProcessNamesRegex:
      - loongcollector
    Labels:
      cluster: loongcollector-test-cluster
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

#### 输出

以下展示两条日志的部分字段。`attributes` 和 `labels` 是 JSON 对象的字符串表示，`parents` 是 JSON 数组的字符串表示。实际标识和数值取决于主机及进程。

* 主机元数据

```json
{
  "type": "HOST",
  "labels": "{\"cluster\":\"loongcollector-test-cluster\",\"hostname\":\"demo\",\"os\":\"linux\"}",
  "attributes": "{\"MEM\":{\"mem_total\":8589934592}}",
  "parents": "[]"
}
```

* 进程元数据

```json
{
  "type": "PROCESS",
  "labels": "{\"cluster\":\"loongcollector-test-cluster\",\"hostname\":\"demo\",\"ip\":\"192.0.2.10\"}",
  "attributes": "{\"command\":\"./loongcollector\",\"name\":\"loongcollector\",\"pid\":1234}"
}
```
