# 将日志转换为 SLS 指标

## 简介

`processor_log_to_sls_metric` 从日志字段中提取指标名、标签、数值和时间戳，生成 Gauge 指标。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| 转为指标 | 透传 | 透传 |

> 输入 Log 输出 Metric 事件（解析 name/labels/value/time 字段生成 models.Metric），校验失败或无指标字段的 Log 被丢弃；已有 Metric/Span 事件透传。

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.7.1 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `processor_log_to_sls_metric`。 |
| MetricTimeKey | string | 否 | 时间戳字段名，默认沿用事件时间。字段值应为 10、13、16 或 19 位 Unix 时间戳，分别表示秒、毫秒、微秒和纳秒。 |
| MetricLabelKeys | string 数组 | 条件必选 | 作为标签的日志字段名。字段必须存在，名称应匹配 `^[a-zA-Z_][a-zA-Z0-9_]*$`，不能为 `__labels__`。已有的 `__labels__` 中的标签也会被解析。 |
| MetricValues | `map[string]string` | 是 | 每对键值分别指定保存指标名和数值的两个**字段名**。指标名应匹配 `^[a-zA-Z_:][a-zA-Z0-9_:]*$`，数值应能解析为浮点数。 |
| CustomMetricLabels | `map[string]string` | 条件必选 | 要追加的静态标签，键名规则与 `MetricLabelKeys` 相同。值须为字符串，例如 `status: "200"`。 |
| IgnoreError | bool | 否 | 是否忽略转换错误的告警，默认 `false`。错误日志仍被丢弃。 |

插件按整条日志校验 `MetricValues`。任一对字段缺失、指标名非法或数值无法解析，该条日志都不会生成任何指标。

`MetricLabelKeys` 和 `CustomMetricLabels` 至少配置一项。标签值不能包含竖线或 `#$#`。请为时间、标签、指标名和数值使用不同的字段，避免将请求 ID 或完整 URL 设置为标签。

## 样例

从每条请求日志中提取响应大小，以请求方法和状态码作为标签。目录需提前创建。

* 输入

```bash
printf '%s\n' 'http_response_bytes GET 404 153' >> /home/test-log/nginx.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/nginx.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\w+) (\w+) (\d{3}) (\d+)$'
    Keys: [metric_name, method, status, bytes]
  - Type: processor_log_to_sls_metric
    MetricLabelKeys: [method, status]
    MetricValues:
      metric_name: bytes
    CustomMetricLabels:
      source: nginx
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出（节选）

```json
{
  "eventType": "metric",
  "name": "http_response_bytes",
  "metricType": "Gauge",
  "tags": {"method":"GET","status":"404","source":"nginx"},
  "value": 153
}
```
