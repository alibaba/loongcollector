# 默认编码器扩展

## 简介

[ext_default_encoder](https://github.com/alibaba/loongcollector/blob/main/plugins/extension/default_encoder/default_encoder.go)
扩展，实现了 [Encoder](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/encoder.go) 接口，可以用在
`flusher_http` 等插件中用于序列化不同的协议数据。`Encode` 接收一个 `*models.PipelineGroupEvents`，`EncodeBatch` 接收一批事件组。两个方法均返回编码后的 `[][]byte` 和 `error`。

## 事件能力

列含义见 [概览 · 事件能力列说明](../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## 版本

[Alpha](../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 扩展类型 `ext_default_encoder`，可用 `/名称` 区分多个实例。 |
| Format | string | 是 | 目前支持 `prometheus`，将指标编码为 Prometheus Remote Write 的 Protobuf 消息，跳过非指标事件。 |
| SeriesLimit | int | 否 | 每个请求的时间序列数上限。省略或为非正数时取 1000。 |

## 样例

先在本机准备支持 Remote Write 的接收端。以下配置每 5 秒生成模拟指标，通过 `Encoder.Type` 引用下方的同名扩展。编码器只负责序列化，HTTP 插件负责 Snappy 压缩和请求头。接收端应能查到 `single_metrics_mock`。

```yaml
enable: true
inputs:
  - Type: metric_mock
    IntervalMs: 5000
    Tags:
      service: example
flushers:
  - Type: flusher_http
    RemoteURL: http://127.0.0.1:9090/api/v1/write
    Headers:
      Content-Type: application/x-protobuf
      X-Prometheus-Remote-Write-Version: "0.1.0"
    Compression: snappy
    Encoder:
      Type: ext_default_encoder/prometheus
extensions:
  - Type: ext_default_encoder/prometheus
    Format: prometheus
    SeriesLimit: 1024
```

也可以使用 `Encoder.Options` 直接传参，见 [HTTP 发送示例](../flusher/extended/flusher-http.md#样例)。
