# 发送 OTLP 数据

## 简介

`flusher_otlp` 使用 OTLP/gRPC 将日志、指标和链路数据发送给 OpenTelemetry 接收端。可以为每种信号设置独立的地址和重试参数。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.5.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `flusher_otlp`。 |
| Version | string | 否 | 目前仅支持 `v1`，也是默认值。 |
| Logs | object | 否 | 日志发送配置。 |
| Metrics | object | 否 | 指标发送配置。 |
| Traces | object | 否 | 链路数据发送配置。 |

至少配置一种信号。未配置的信号不会发送。下列参数分别写在 `Logs`、`Metrics` 或 `Traces` 下，例如 `Logs.Endpoint`。

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Endpoint | string | 是 | gRPC 目标地址，如 `127.0.0.1:4317`。使用 `https://` 前缀时启用 TLS，最低版本为 TLS 1.3。无前缀或使用 `http://` 时为明文 gRPC。请勿追加 HTTP 接口路径。 |
| Headers | map[string]string | 否 | 追加到 gRPC 调用的元数据，键和值均为字符串。 |
| Compression | string | 否 | 默认不压缩。配置接受 `none`、`gzip`、`snappy` 和 `zstd`。启用压缩前需确认客户端和服务端均支持并已注册相应编解码器。 |
| Timeout | int | 否 | 单次调用的超时时间，单位为毫秒，默认 5000。 |
| WaitForReady | bool | 否 | 等待连接就绪，默认 `false`。开启后建立连接也会阻塞等待，受 `Timeout` 限制。 |
| ReadBufferSize | int | 否 | 读缓冲区大小，单位为字节，正值生效。 |
| WriteBufferSize | int | 否 | 写缓冲区大小，单位为字节，正值生效。 |
| Retry.Enable | bool | 否 | 对可重试的 gRPC 错误重试，默认 `false`。 |
| Retry.MaxCount | int | 否 | 首次请求失败后重试的次数上限，默认 0。需同时打开 `Retry.Enable` 并设置正数。 |
| Retry.DefaultDelay | int64 | 否 | 服务端未给出重试延迟时的等待时间，单位为纳秒，默认 0。1 秒写作 `1000000000`。 |

当前 [gRPC 客户端](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/grpc_helper.go)未应用 `BalancerName`。请勿依赖该字段切换负载均衡策略。`https://` 启用服务端证书校验。插件没有配置客户端证书和私钥的选项，无法直接连接要求双向 TLS 的接收端。

[OTLP 转换器](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/otlp.go)按事件类型选择输出字段。

* 日志正文取自 `content`，仅支持字符串或字节数组，发送时使用 OTLP 的字节类型。日志标签会映射为属性，其他解析字段不会自动成为属性。若前置处理器移除了 `content`，正文可能为空。需要正文时请保留该字段。
* `Gauge`、`Counter` 和 `RateCounter` 按单值读取。将多值数据当作这些类型传入，可能得到零值。`Untyped` 和 `Meter` 不会生成数据点。发送前请核对指标类型、数值结构和接收端实际结果。
* 同时配置多种信号时，某个客户端初始化失败后，其他客户端仍可能启动。[已创建的客户端](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/opentelemetry/flusher_otlp.go)中只要有一个未就绪，其他信号也可能暂停发送。请只配置实际使用的端点。
* 插件并发发送各信号，只返回其中一个调用的结果，也不检查 OTLP 响应中的部分成功信息。即使 `Export` 返回成功，也请逐个核对接收端记录数、拒绝数和发送告警。

## 样例

先启动[本地 OTLP/gRPC 接收端](../../input/extended/service-otlp.md#样例)，监听 `127.0.0.1:4317`。再加载以下配置，向 `/home/test-log/` 中的 `.log` 文件追加一行，在接收端核对日志。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
flushers:
  - Type: flusher_otlp
    Logs:
      Endpoint: 127.0.0.1:4317
      Headers:
        x-source: file
      Retry:
        Enable: true
        MaxCount: 3
        DefaultDelay: 1000000000
```

### 转发 OTLP 数据

下面两个转发示例任选其一，输入端口和输出端口必须分开，避免循环转发。第一个示例在本机 `4316` 端口接收 gRPC 请求，将日志和指标转发到 `4317` 端口，忽略链路数据。

```yaml
enable: true
inputs:
  - Type: service_otlp
    Protocals:
      GRPC:
        Endpoint: 127.0.0.1:4316
flushers:
  - Type: flusher_otlp
    Logs:
      Endpoint: 127.0.0.1:4317
    Metrics:
      Endpoint: 127.0.0.1:4317
```

第二个示例在 `4318` 端口接收 HTTP 请求，并将三种信号分别转发到三个 gRPC 接收端。先确认 `4317`、`4319`、`4320` 上的接收端分别支持对应信号。

```yaml
enable: true
inputs:
  - Type: service_otlp
    Protocals:
      HTTP:
        Endpoint: 127.0.0.1:4318
flushers:
  - Type: flusher_otlp
    Logs:
      Endpoint: 127.0.0.1:4317
    Metrics:
      Endpoint: 127.0.0.1:4319
    Traces:
      Endpoint: 127.0.0.1:4320
```
