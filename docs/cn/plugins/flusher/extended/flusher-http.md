# HTTP

## 简介

`flusher_http` 将事件转换为指定格式，通过 HTTP POST 发送到接收端。接收端返回 2xx 表示成功。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| 按输出协议 | 按输出协议 | 按输出协议 |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.4.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `flusher_http`。 |
| RemoteURL | string | 是 | 接收 POST 请求的完整 URL，包括路径。 |
| Headers | map[string]string | 否 | 附加请求头。例如，使用 `custom_single` 时可用 `%{tag.__path__}` 提取文件路径。 |
| Query | map[string]string | 否 | 追加的 URL 查询参数。例如，使用 `raw` 时可用 `%{metadata.db}` 提取事件组元数据。 |
| Timeout | int64 | 否 | 单位为纳秒。单次请求超时时间，默认 60000000000（60 秒）。 |
| Retry.Enable | bool | 否 | 对临时网络错误、超时、HTTP 5xx、401 和 403 重试，默认 `true`。 |
| Retry.MaxRetryTimes | int | 否 | 首次请求失败后最多重试的次数，默认 3。 |
| Retry.InitialDelay | int64 | 否 | 单位为纳秒。初始退避时间，默认 1000000000（1 秒）。每次翻倍，在当次退避时间的 50% 到 100% 之间随机等待。 |
| Retry.MaxDelay | int64 | 否 | 单位为纳秒。退避时间上限，默认 30000000000（30 秒）。 |
| Encoder | object | 否 | 编码器配置，优先于 `Convert`。编码器路径不提取事件字段，`Headers` 和 `Query` 请使用固定值。 |
| Encoder.Type | string | 条件必选 | 使用编码器时指定扩展名，或引用已定义的命名实例。 |
| Encoder.Options | object | 否 | 创建编码器实例时传入的选项，如 `Format` 和 `SeriesLimit`。 |
| Convert | object | 否 | 未指定编码器时使用的[数据转换配置](../../../developer-guide/log-protocol/converter.md)。 |
| Convert.Protocol | string | 否 | `custom_single`（默认）、`custom_single_flatten`、`jsonline`、`influxdb` 或 `raw`。 |
| Convert.Encoding | string | 否 | 前三种协议用 `json`（默认），`influxdb` 和 `raw` 用 `custom`。 |
| Convert.Separator | string | 否 | `raw` 协议拼接同组事件的分隔符，如 `"\n"`。默认不拼接，每个事件单独发送。 |
| Convert.IgnoreUnExpectedData | bool | 否 | 默认 `true`。是否能跳过不支持的事件取决于协议。`raw` 遇到不支持的事件仍会返回错误，导致该组无法发送。 |
| Convert.TagFieldsRename | map[string]string | 否 | 将标签名映射到新的输出字段名。 |
| Convert.ProtocolFieldsRename | map[string]string | 否 | 重命名 `custom_single` 的 `contents`、`tags` 或 `time` 字段。 |
| Concurrency | int | 否 | 并发发送协程数，必须为正整数，默认 1。 |
| MaxConnsPerHost | int | 否 | 每个主机的最大连接数，默认 0，表示不设上限。 |
| MaxIdleConnsPerHost | int | 否 | 每个主机保留的最大空闲连接数。默认按 `Concurrency + 1` 设置，可调大。 |
| IdleConnTimeout | int64 | 否 | 单位为纳秒。连接空闲超时，默认 90000000000（90 秒），仅在配置值更大时覆盖。 |
| WriteBufferSize | int | 否 | 写缓冲区大小，单位为字节。正值覆盖 HTTP 传输层的默认值。 |
| QueueCapacity | int | 否 | 发送队列可缓存的事件组数，默认 1024。 |
| Authenticator | object | 否 | 鉴权扩展，例如 [Basic Auth](../../extension/ext-basicauth.md)。 |
| Authenticator.Type | string | 条件必选 | 启用鉴权时指定扩展名。 |
| Authenticator.Options | object | 否 | 创建鉴权扩展时传入的选项。 |
| FlushInterceptor | object | 否 | 批次发送前调用的拦截器，使用 `Type` 和 `Options` 指定扩展和参数。 |
| RequestInterceptors | object 数组 | 否 | HTTP 请求拦截器，按配置顺序包装请求。每个元素包含 `Type` 和可选的 `Options`。 |
| AsyncIntercept | bool | 否 | 是否在异步发送阶段执行批次拦截，默认 `false`。 |
| DropEventWhenQueueFull | bool | 否 | 队列满时是否丢弃新事件组，默认 `false`，即等待队列腾出空间。 |
| Compression | string | 否 | `gzip` 或 `snappy`，默认不压缩。 |

使用动态 `Headers` 或 `Query` 前，先确认[转换协议](../../../developer-guide/log-protocol/converter.md)能提取所需的字段。`jsonline` 和 `Encoder` 路径不返回动态字段，请使用固定值。

发送端将 HTTP 2xx 视为成功。开启重试后，HTTP 401、403 和 5xx 可以触发重试，其他 4xx（包括 429）不会重试。转换失败、不可重试的错误或重试耗尽都可能导致数据被丢弃。请同时核对接收端记录和采集器告警。

请勿将凭证放在 URL 或查询参数中。调试日志可能包含请求头、完整 URL 和未压缩的正文，部分告警还会记录 URL 和响应体。只在受控环境中使用合成数据调试，分享日志前先脱敏。

## 样例

采集 `/home/test-log/` 下的 `*.log` 文件，以 `custom_single` 协议和 JSON 编码逐条发送。`x-filepath` 请求头取自事件组的 `__path__` 标签。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
flushers:
  - Type: flusher_http
    RemoteURL: "http://localhost:8086/write"
    Headers:
      x-filepath: "%{tag.__path__}"
    Convert:
      Protocol: custom_single
      Encoding: json
```

使用 [Docker 标准输出插件](../../input/extended/service-docker-stdout.md)采集容器中的 JSON 日志，展开字段后，以 `jsonline` 协议批量发送到本地接收端。

```yaml
enable: true
inputs:
  - Type: service_docker_stdout
    Stderr: true
    Stdout: true
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: true
    ExpandDepth: 1
    ExpandConnector: ""
    KeepSourceIfParseError: true
flushers:
  - Type: flusher_http
    RemoteURL: http://localhost:9428/insert/jsonline
    QueueCapacity: 64
    Convert:
      Protocol: jsonline
      Encoding: json
```

`jsonline` 使用 JSON 编码，将日志字段和标签展开到同一层。每个队列元素可以包含多条日志，请结合批次大小和可用内存设置 `QueueCapacity`。

以下示例将模拟指标发送到已启用 Remote Write 的服务。`Format` 和 `SeriesLimit` 必须写在 `Encoder.Options` 内。也可以直接使用 [Prometheus 发送插件](flusher-prometheus.md)。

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
      Type: ext_default_encoder
      Options:
        Format: prometheus
        SeriesLimit: 1024
```
