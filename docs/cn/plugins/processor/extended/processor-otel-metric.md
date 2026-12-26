# OTLP 指标解析

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| 转为指标 | 透传 | 透传 |

> 从 Log 字段解析 OTLP 数据，按每个 Resource 下的 Scope 分组输出 Metric 事件。已有的 Metric 和 Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.8.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `processor_otel_metric`。 |
| SourceKey | string | 是 | 包含 OTLP 数据的日志字段，值为字符串或字节序列。 |
| Format | string | 是 | 输入的编码和层级。`json` 接收带 `resourceMetrics` 数组的完整 OTLP JSON 对象，`protobuf` 接收完整的二进制导出请求，`protojson` 接收单个 `ResourceMetrics` 的 JSON 对象。取值不区分大小写，请勿加首尾空格。 |
| NoKeyError | bool | 否 | 缺少源字段时是否打印告警，默认 `false`。 |

`Format` 为空会导致初始化失败。其他未列出的格式可能通过初始化，但不会产生转换结果。缺少源字段、字段类型不符或无法解码时，该条日志不会输出。文件输入按行切分，适合使用单行 JSON。

每个新组使用 Resource 属性作为元数据，使用 Scope 信息生成组标签。转换时不会自动合并原日志的组信息。如果下游按组标签筛选，请核对转换后的标签。

## 样例

先创建 `/home/test-log` 目录并加载以下配置。每行写入一个 `ResourceMetrics` 对象。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/otel-metric.log
processors:
  - Type: processor_otel_metric
    SourceKey: content
    Format: protojson
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

写入一条测试数据。

```bash
printf '%s\n' '{"resource":{},"scopeMetrics":[{"scope":{"name":"demo"},"metrics":[{"name":"demo.queue.length","gauge":{"dataPoints":[{"timeUnixNano":"1694766431663946000","asInt":"7"}]}},{"name":"demo.request.duration","histogram":{"aggregationTemporality":1,"dataPoints":[{"timeUnixNano":"1694766431663946000","count":"3","sum":14,"explicitBounds":[5],"bucketCounts":["2","1"],"min":2,"max":8}]}}]}]}' >> /home/test-log/otel-metric.log
```

控制台输出的两条指标如下，仅列出部分字段。

```json
{"eventType":"metric","name":"demo.queue.length","metricType":"Gauge","value":7}
{"eventType":"metric","name":"demo.request.duration","metricType":"Histogram","values":{"count":3,"sum":14,"min":2,"max":8}}
```
