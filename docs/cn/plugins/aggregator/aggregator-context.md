# 上下文聚合

## 简介

`aggregator_context` 按来源对事件分组并分批提交，适用于需要保留来源信息的场景。

## 事件能力

列含义见 [概览 · 事件能力列说明](../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Beta](../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.2.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 插件类型，指定为 `aggregator_context`。 |
| MaxLogGroupCount | int | 否 | 每个来源在单次提交前可缓存的最大事件组数，默认 2。 |
| MaxLogCount | int | 否 | 每个事件组允许的最大事件数，默认 1024。 |
| PackFlag | bool | 否 | 是否为事件组添加 `__pack_id__` Tag，默认开启。 |
| ContextPreservationToleranceSize | int | 否 | 默认 10。来源数超过该值时，定期清理不活跃的来源打包序号，两次清理至少间隔 10 分钟。 |
| Topic | string | 否 | 输出事件组的 Topic。输入组的 `__topic__` Tag 或 `topic` Metadata 优先于此配置。 |

## 样例

采集 `/home/test-log/` 下的 `*.log` 文件，将同一来源的日志聚合后打印到标准输出。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
aggregators:
  - Type: aggregator_context
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

`Tags: true` 会在事件前输出以 `[Event]` 标识的组信息。核对不同来源的日志是否分组，并检查组标签 `__pack_id__`。
