# 接收 OTLP 数据

## 简介

`service_otlp` 通过 gRPC 或 HTTP 接收 OpenTelemetry Protocol（OTLP）日志、指标和链路数据。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.8.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `service_otlp`。 |
| Protocals | object | 是 | 协议配置。键名按实现拼写为 `Protocals`。至少配置 `GRPC` 和 `HTTP` 之一。 |
| Protocals.GRPC | object | 否 | 开启 gRPC 监听。请填写子字段，空值不会创建监听器。 |
| Protocals.GRPC.Endpoint | string | 否 | 监听地址，留空时为 `0.0.0.0:4317`。 |
| Protocals.GRPC.MaxRecvMsgSizeMiB | int | 否 | 单条接收消息的大小上限，单位为 MiB。正值覆盖 gRPC 默认值。 |
| Protocals.GRPC.MaxConcurrentStreams | int | 否 | 每条连接的最大并发流数，正值生效。 |
| Protocals.GRPC.ReadBufferSize | int | 否 | 读缓冲区大小，单位为字节，正值生效。 |
| Protocals.GRPC.WriteBufferSize | int | 否 | 写缓冲区大小，单位为字节，正值生效。 |
| Protocals.GRPC.Compression | string | 否 | 响应压缩方式，支持 `gzip`，默认不压缩。 |
| Protocals.GRPC.Decompression | string | 否 | 请求解压方式，支持 `gzip`，默认不指定。 |
| Protocals.GRPC.TLSConfig | object | 否 | 服务端 TLS 设置。请同时配置服务端证书和私钥。 |
| Protocals.GRPC.TLSConfig.TLSCert | string | 条件必填 | 启用服务端 TLS 时指定 PEM 格式的证书链文件路径。 |
| Protocals.GRPC.TLSConfig.TLSKey | string | 条件必填 | 启用服务端 TLS 时指定与证书匹配的 PEM 格式私钥文件路径。 |
| Protocals.GRPC.TLSConfig.TLSAllowedCACerts | string 数组 | 否 | 用于验证客户端证书的 CA 文件路径。服务端 TLS 成功启用且此列表非空时，客户端必须提供可通过验证的证书。 |
| Protocals.GRPC.TLSConfig.TLSCipherSuites | string 数组 | 否 | 允许的密码套件名称。 |
| Protocals.GRPC.TLSConfig.TLSMinVersion | string | 否 | TLS 最低版本，例如 `TLS12`。 |
| Protocals.GRPC.TLSConfig.TLSMaxVersion | string | 否 | TLS 最高版本，例如 `TLS13`。 |
| Protocals.HTTP | object | 否 | 开启明文 HTTP 监听，支持 OTLP JSON 和 Protobuf 请求。 |
| Protocals.HTTP.Endpoint | string | 否 | 请显式设置监听地址，如 `127.0.0.1:4318`。当前实现留空时也会使用 `0.0.0.0:4317`，与 gRPC 默认地址冲突。 |
| Protocals.HTTP.MaxRequestBodySizeMiB | int | 否 | HTTP 请求体大小上限，单位为 MiB，默认 64。 |
| Protocals.HTTP.ReadTimeoutSec | int | 否 | HTTP 读取超时，单位为秒，默认 10。 |
| Protocals.HTTP.ShutdownTimeoutSec | int | 否 | HTTP 服务关闭超时，单位为秒，默认 5。 |

**开放端口前请验证传输保护。** `Endpoint` 中的 `https://` 前缀不会开启 TLS。[gRPC 配置](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/grpc_helper.go)加载证书或其他 TLS 选项失败时，[接收端](https://github.com/alibaba/loongcollector/blob/main/plugins/input/opentelemetry/service_oltp.go)可能记录告警后继续以明文监听。请先限制访问，检查启动告警，使用受信任的客户端验证握手和日志投递。启用双向 TLS 时，还要确认不提供客户端证书的连接会被拒绝。HTTP 监听器需单独保护。

## 样例

以下示例独立运行，均只监听本机回环地址。需要接收其他主机的数据时，请先配置访问控制和传输保护。

* 仅接收 OTLP/gRPC 请求

```yaml
enable: true
inputs:
  - Type: service_otlp
    Protocals:
      GRPC:
        Endpoint: 127.0.0.1:4317
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 同时接收 OTLP/gRPC 和 OTLP/HTTP 请求

```yaml
enable: true
inputs:
  - Type: service_otlp
    Protocals:
      GRPC:
        Endpoint: 127.0.0.1:4317
      HTTP:
        Endpoint: 127.0.0.1:4318
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 同时配置接收上限、缓冲区和超时

```yaml
enable: true
inputs:
  - Type: service_otlp
    Protocals:
      GRPC:
        Endpoint: 127.0.0.1:4317
        MaxRecvMsgSizeMiB: 64
        MaxConcurrentStreams: 100
        ReadBufferSize: 32768
        WriteBufferSize: 32768
      HTTP:
        Endpoint: 127.0.0.1:4318
        MaxRequestBodySizeMiB: 64
        ReadTimeoutSec: 10
        ShutdownTimeoutSec: 5
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

如需双向 TLS，可将第一个示例中 `GRPC` 的内容替换为以下配置。先将示例路径改为采集器可读的服务端证书、私钥和客户端 CA 证书路径，限制私钥权限。客户端需要信任服务端证书的签发机构，连接地址也必须与服务端证书匹配。请使用能提供客户端证书的客户端测试此示例。[`flusher_otlp`](../../flusher/extended/flusher-otlp.md#配置参数) 当前无法提供客户端证书，进行本机联调时可使用第一个示例的回环地址和明文 gRPC 配置。

```yaml
Endpoint: 127.0.0.1:4317
TLSConfig:
  TLSCert: /etc/loongcollector/test-certs/server.crt
  TLSKey: /etc/loongcollector/test-certs/server.key
  TLSAllowedCACerts:
    - /etc/loongcollector/test-certs/ca.crt
  TLSMinVersion: TLS12
```

启用 HTTP 后，向 `/v1/logs`、`/v1/metrics` 或 `/v1/traces` 发送对应信号。以下请求应返回 HTTP 200。在标准输出中查找 `eventType` 为 `log` 的事件。正文 `order accepted` 可能按字节显示为 `[]byte{0x6f, 0x72, 0x64, ...}`。

```bash
curl -si -H 'Content-Type: application/json' \
  --data-binary '{"resourceLogs":[{"scopeLogs":[{"logRecords":[{"severityText":"INFO","body":{"stringValue":"order accepted"}}]}]}]}' \
  http://127.0.0.1:4318/v1/logs
```
