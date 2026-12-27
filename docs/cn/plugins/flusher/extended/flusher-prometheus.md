# Prometheus

## 简介

`flusher_prometheus` 使用 Prometheus Remote Write 协议推送指标。它通过 [HTTP 发送插件](flusher-http.md)发送经 Snappy 压缩的 Protobuf 消息。

默认编码器保留单值指标名。多值指标的每个数值字段各生成一个样本，指标名为 `<指标名>_<字段名>`，布尔和字符串字段不生成样本。编码器忽略名称或值为空的标签，以及输入中已有的 `__name__` 标签。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `flusher_prometheus`。 |
| Endpoint | string | 是 | 支持 Prometheus Remote Write 的完整 HTTP 或 HTTPS 地址。该值会覆盖 `RemoteURL`。 |
| SeriesLimit | int | 否 | 内置编码器每个请求中的最大时间序列数，默认 1000。 |
| Headers | map[string]string | 否 | 附加的固定请求头。插件会设置 `User-Agent`、`Content-Type`、`Content-Encoding` 和 `X-Prometheus-Remote-Write-Version`。 |
| Query | map[string]string | 否 | 附加的固定查询参数。使用默认编码器时不会从事件中提取变量。 |
| Concurrency | int | 否 | 发送协程数，省略时沿用 HTTP 插件的默认值 1，显式配置为非正数时设为 2。 |
| MaxConnsPerHost | int | 否 | 每个主机的最大连接数，默认 50，至少为 `Concurrency` 的两倍。 |
| MaxIdleConnsPerHost | int | 否 | 每个主机的最大空闲连接数，默认 50，至少为 `Concurrency` 的两倍。 |
| WriteBufferSize | int | 否 | 写缓冲区大小，单位为字节，默认 65536。 |
| DropEventWhenQueueFull | bool | 否 | 队列满时是否丢弃新事件组，默认 `true`。设为 `false` 时等待可用空间。 |
| Encoder | object | 否 | 省略时自动使用 `ext_default_encoder` 的 `prometheus` 格式。自行指定编码器时需单独配置其选项。 |
| Compression | string | 否 | 建议省略，默认使用 `snappy`。显式设置 `gzip` 会覆盖 `Content-Encoding` 并更改请求体的压缩方式，要求 Snappy 的接收端会拒绝该请求。 |
| Convert | object | 否 | 继承自 HTTP 输出插件。Remote Write 使用 `Encoder` 编码，设置 `Convert` 不会改变内置编码器的输出格式。 |
| Timeout | int64 | 否 | 单位为纳秒。单次请求超时时间，默认 60000000000（60 秒）。 |
| Retry.Enable | bool | 否 | 对临时网络错误、超时、HTTP 5xx、401 和 403 重试，默认 `true`。 |
| Retry.MaxRetryTimes | int | 否 | 首次请求失败后最多重试的次数，默认 3。 |
| Retry.InitialDelay | int64 | 否 | 单位为纳秒。初始退避时间，默认 1000000000（1 秒）。每次翻倍，在当次退避时间的 50% 到 100% 之间随机等待。 |
| Retry.MaxDelay | int64 | 否 | 单位为纳秒。退避时间上限，默认 30000000000（30 秒）。 |
| IdleConnTimeout | int64 | 否 | 单位为纳秒。连接空闲超时，默认 90000000000（90 秒），仅在配置值更大时覆盖。 |
| QueueCapacity | int | 否 | 发送队列可缓存的事件组数，默认 1024。 |
| Authenticator | object | 否 | 鉴权扩展，例如 [Basic Auth](../../extension/ext-basicauth.md)。 |
| Authenticator.Type | string | 条件必选 | 启用鉴权时指定扩展名。 |
| Authenticator.Options | object | 否 | 创建鉴权扩展时传入的选项。 |
| FlushInterceptor | object | 否 | 批次发送前调用的拦截器，使用 `Type` 和 `Options` 指定扩展和参数。 |
| RequestInterceptors | object 数组 | 否 | HTTP 请求拦截器，按配置顺序包装请求。每个元素包含 `Type` 和可选的 `Options`。 |
| AsyncIntercept | bool | 否 | 是否在异步发送阶段执行批次拦截，默认 `false`。 |

该插件复用 [HTTP 输出插件](flusher-http.md) 的发送和重试逻辑。HTTP 429 不会触发重试，出现限流时请检查接收端容量和采集器告警。调试日志可能包含请求头、URL 和请求正文，部分告警会记录 URL 和响应体。不要将凭证放入 URL，导出日志前请先脱敏。

## 样例

先确认接收端已开启 Remote Write 写入，并将 `Endpoint` 改为对应地址。以下配置每 5 秒生成模拟指标。跨主机发送时请使用 HTTPS，并按需配置鉴权。加载后，在接收端分别查询以下两条序列：

* `single_metrics_mock{service="example"}` 验证单值指标。
* `multi_values_metrics_mock_Index{service="example"}` 验证多值指标的 `Index` 字段。

```yaml
enable: true
inputs:
  - Type: metric_mock
    IntervalMs: 5000
    Tags:
      service: example
flushers:
  - Type: flusher_prometheus
    Endpoint: http://127.0.0.1:9090/api/v1/write
    Concurrency: 2
    QueueCapacity: 256
    DropEventWhenQueueFull: false
```
