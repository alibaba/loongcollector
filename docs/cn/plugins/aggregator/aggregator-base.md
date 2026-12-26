# 基础聚合

## 简介

`aggregator_base` 将事件分批提交给发送插件。除事件条数外，聚合器还会根据事件大小估算批次容量，超过 3 MiB 时开始新组。

## 事件能力

列含义见 [概览 · 事件能力列说明](../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Stable](../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 插件类型，指定为 `aggregator_base`。 |
| MaxLogGroupCount | int | 否 | 单次提交前缓存的最大事件组数，必须为正整数，默认 4。 |
| MaxLogCount | int | 否 | 每个事件组允许的最大事件数，必须为正整数，默认 1024。 |
| PackFlag | bool | 否 | 是否为事件组添加 `__pack_id__` Tag，默认开启。 |
| Topic | string | 否 | 输出事件组的 `__topic__` Tag，默认沿用输入事件组中的值。 |

## 样例

采集 `/home/test-log/` 下的 `*.log` 文件，将事件组的 Topic 设为 `file`，并将结果打印到标准输出。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
aggregators:
  - Type: aggregator_base
    Topic: file
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

`Tags: true` 会在事件前输出以 `[Event]` 标识的组信息。检查 `__topic__` 是否为 `file`。
