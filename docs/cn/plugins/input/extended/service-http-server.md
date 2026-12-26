# HTTP 数据接收

## 简介

`service_http_server` 通过 TCP 或 Unix 域套接字接收 HTTP 请求，按指定格式解码后提交事件。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.5.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `service_http_server`。 |
| Decoder | string | 否 | 解码扩展，默认 `ext_default_decoder`。 |
| Format | string | 是 | [内置解码器](../../extension/ext-default-decoder.md)支持 `raw`、`sls`、`prometheus`、`influxdb`（别名 `influx`）、`statsd`、`otlp_logv1`、`otlp_metricv1`、`otlp_tracev1` 和 `pyroscope`。请使用小写且不带空格的名称，以便应用对应的默认路径和响应状态码。 |
| Address | string | 是 | 使用 `http://127.0.0.1:12345` 这样的监听地址，或用 `unix:///path/to/socket` 指定本地套接字。 |
| Path | string | 否 | 追加到地址的路径。三种 OTLP 格式分别默认使用 `/v1/logs`、`/v1/metrics`、`/v1/traces`，Pyroscope 使用 `/ingest`。路径不会限制请求的访问权限。 |
| ReadTimeoutSec | int | 否 | 读取超时，单位为秒，默认 10。 |
| ShutdownTimeoutSec | int | 否 | 关闭服务的超时，单位为秒，默认 5。 |
| MaxBodySize | int64 | 否 | 请求正文的读取上限，单位为字节，默认 67108864（64 MiB）。压缩格式会影响计量方式，见下文。 |
| UnlinkUnixSock | bool | 否 | 默认 `true`，监听前直接删除最终路径上的目录项，不会检查文件类型，普通文件也可能被删除。建议显式设置 `false`。 |
| FieldsExtend | bool | 否 | 允许 InfluxDB 解析额外的字段类型，默认 `false`。 |
| QueryParams | string 数组 | 否 | 要提取到组元数据的非空请求参数，默认不提取。 |
| QueryParamPrefix | string | 否 | 请求参数键的前缀，直接拼接，默认为空。 |
| HeaderParams | string 数组 | 否 | 要提取到组元数据的非空请求头，默认不提取。 |
| HeaderParamPrefix | string | 否 | 请求头键的前缀，直接拼接，默认为空。 |
| DisableUncompress | bool | 否 | 禁用 `raw` 请求解压，默认 `false`。 |
| Tags | map[string]string | 否 | `pyroscope` 格式的附加标签。 |
| DumpData | bool | 否 | 调试时将请求写入本地文件，默认 `false`。文件可能含敏感请求头和正文。 |
| DumpDataKeepFiles | int | 否 | 保留的转储文件数量，默认 5。 |
| AllowUnsafeMode | bool | 否 | 启用 Prometheus 的快速解码路径，默认 `false`。 |

服务以明文 HTTP 方式运行。需要跨主机访问时，请在受控网络中配置独立的 TLS 终止和访问控制。一个监听地址只配置一种格式，不能用同一端口上的不同路径区分插件。使用 Unix 域套接字时，在该实例独占的私有目录中选择未占用的新路径。启动前按 `Address` 和 `Path` 的拼接结果核对完整路径，计入 OTLP 等格式的默认后缀，并预先创建父目录。

使用默认解压路径时，`MaxBodySize` 对 gzip 请求限制解压后的读取量，对 Snappy 和 LZ4 请求限制先读取的压缩数据量。因此，该值不能作为解压后的内存上限。请在受控入口限制请求来源和大小。`raw` 禁用解压时按原始请求体计量。

## 样例

请一次加载一份示例配置，确认端口可用后再发起请求。`-i` 会显示 HTTP 响应状态，随后在采集器标准输出中核对事件。调试输出只摘录关键字段。OTLP 日志正文可能显示为 `[]byte{...}`，下文用解码后的文本说明。

### 接收 OTLP 日志

```yaml
enable: true
inputs:
  - Type: service_http_server
    Format: otlp_logv1
    Address: http://127.0.0.1:12345
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

请使用完整的 OTLP 请求。JSON 请求的 `Content-Type` 应为 `application/json`，二进制 Protobuf 请求使用 `application/x-protobuf`。

```bash
curl -si -H 'Content-Type: application/json' \
  --data-binary '{"resourceLogs":[{"scopeLogs":[{"logRecords":[{"severityText":"INFO","body":{"stringValue":"order accepted"}}]}]}]}' \
  http://127.0.0.1:12345/v1/logs
```

应返回 HTTP 204，并生成正文为 `order accepted` 的日志事件。调试输出可能以字节数组形式显示正文，例如 `[]byte{0x6f, 0x72, 0x64, ...}`。

### 接收 OTLP 日志、指标和链路

为三种信号各分配一个监听端口。

```yaml
enable: true
inputs:
  - Type: service_http_server
    Format: otlp_logv1
    Address: http://127.0.0.1:12344
  - Type: service_http_server
    Format: otlp_metricv1
    Address: http://127.0.0.1:12345
  - Type: service_http_server
    Format: otlp_tracev1
    Address: http://127.0.0.1:12346
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

```bash
curl -si -H 'Content-Type: application/json' \
  --data-binary '{"resourceLogs":[{"scopeLogs":[{"logRecords":[{"body":{"stringValue":"received request"}}]}]}]}' \
  http://127.0.0.1:12344/v1/logs
curl -si -H 'Content-Type: application/json' \
  --data-binary '{"resourceMetrics":[{"scopeMetrics":[{"metrics":[{"name":"demo.pending","gauge":{"dataPoints":[{"asInt":"3"}]}}]}]}]}' \
  http://127.0.0.1:12345/v1/metrics
curl -si -H 'Content-Type: application/json' \
  --data-binary '{"resourceSpans":[{"scopeSpans":[{"spans":[{"traceId":"0123456789abcdef0123456789abcdef","spanId":"0123456789abcdef","name":"GET /demo","kind":2,"startTimeUnixNano":"1689831889338531120","endTimeUnixNano":"1689831889348531120"}]}]}]}' \
  http://127.0.0.1:12346/v1/traces
```

三个请求均应返回 HTTP 204，可在输出中找到日志 `received request`、值为 3 的指标 `demo.pending` 和名为 `GET /demo` 的 Span。

### 接收字节流数据

```yaml
enable: true
inputs:
  - Type: service_http_server
    Format: raw
    Address: http://127.0.0.1:12345
    QueryParams: [team]
    QueryParamPrefix: "query_"
    HeaderParams: [X-Region]
    HeaderParamPrefix: "header_"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

```bash
curl -si -H 'X-Region: west' -H 'Content-Type: text/plain' \
  --data-binary 'hello from HTTP' 'http://127.0.0.1:12345/?team=demo'
```

应返回 HTTP 204。日志的 `content` 为 `hello from HTTP`。在 `[Event]` 行的 `metadata` 中核对 `query_team:demo` 和 `header_X-Region:west`。

### 接收 Pyroscope Agent 数据

以下示例使用 `/ingest` 接口和折叠栈格式。若使用 SDK，请确认客户端支持该接口和格式。

```yaml
enable: true
inputs:
  - Type: service_http_server
    Format: pyroscope
    Address: http://127.0.0.1:4040
    Path: /ingest
    Tags:
      cluster: demo
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

```bash
end=$(date +%s)
start=$((end - 10))
printf 'main;work 3\n' | curl -si -H 'Content-Type: text/plain' \
  --data-binary @- \
  "http://127.0.0.1:4040/ingest?name=demo.cpu&from=$start&until=$end&sampleRate=100&spyName=gospy&units=samples"
```

应生成一条 `dataType` 为 `CallStack` 的日志。每秒采样 100 次，3 个样本对应 30000000 纳秒。
