# Receiving OTLP data

## Overview

`service_otlp` receives OpenTelemetry Protocol (OTLP) logs, metrics and traces over gRPC or HTTP.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use iLogtail v1.8.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `service_otlp`. |
| Protocals | object | Yes | Protocol settings. Use the exact spelling `Protocals`. Configure at least one of `GRPC` or `HTTP`. |
| Protocals.GRPC | object | No | Enable the gRPC listener. Specify nested fields. A null value does not create a listener. |
| Protocals.GRPC.Endpoint | string | No | Listen address. Defaults to `0.0.0.0:4317`. |
| Protocals.GRPC.MaxRecvMsgSizeMiB | int | No | Maximum received message size in MiB. A positive value overrides the gRPC default. |
| Protocals.GRPC.MaxConcurrentStreams | int | No | Maximum concurrent streams per connection. Only positive values take effect. |
| Protocals.GRPC.ReadBufferSize | int | No | Read buffer size in bytes. Only positive values take effect. |
| Protocals.GRPC.WriteBufferSize | int | No | Write buffer size in bytes. Only positive values take effect. |
| Protocals.GRPC.Compression | string | No | Response compression. Supports `gzip`. Off by default. |
| Protocals.GRPC.Decompression | string | No | Request decompression. Supports `gzip`. Unspecified by default. |
| Protocals.GRPC.TLSConfig | object | No | Server TLS settings. Configure both the server certificate and private key. |
| Protocals.GRPC.TLSConfig.TLSCert | string | Conditional | Path to the PEM file containing the server certificate chain. Required for server TLS. |
| Protocals.GRPC.TLSConfig.TLSKey | string | Conditional | Path to the matching PEM private key file. Required for server TLS. |
| Protocals.GRPC.TLSConfig.TLSAllowedCACerts | string array | No | Paths to CA files for verifying client certificates. When server TLS is active and this list is nonempty, clients must present a valid certificate. |
| Protocals.GRPC.TLSConfig.TLSCipherSuites | string array | No | Names of allowed cipher suites. |
| Protocals.GRPC.TLSConfig.TLSMinVersion | string | No | Minimum TLS version, for example `TLS12`. |
| Protocals.GRPC.TLSConfig.TLSMaxVersion | string | No | Maximum TLS version, for example `TLS13`. |
| Protocals.HTTP | object | No | Enable a plaintext HTTP listener for OTLP JSON and Protobuf requests. |
| Protocals.HTTP.Endpoint | string | No | Set an explicit address such as `127.0.0.1:4318`. An empty value currently selects `0.0.0.0:4317`, which conflicts with the default gRPC address. |
| Protocals.HTTP.MaxRequestBodySizeMiB | int | No | Maximum HTTP request body size in MiB. Defaults to 64. |
| Protocals.HTTP.ReadTimeoutSec | int | No | HTTP read timeout in seconds. Defaults to 10. |
| Protocals.HTTP.ShutdownTimeoutSec | int | No | HTTP server shutdown timeout in seconds. Defaults to 5. |

**Verify transport security before exposing the port.** Adding `https://` to `Endpoint` does not enable TLS. If the [gRPC configuration](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/grpc_helper.go) fails to load a certificate or another TLS setting, the [receiver](https://github.com/alibaba/loongcollector/blob/main/plugins/input/opentelemetry/service_oltp.go) may log a warning and continue listening in plaintext. Restrict access, check startup warnings, and verify the handshake and log delivery with a trusted client. For mutual TLS, also confirm that connections without a client certificate are rejected. Protect the HTTP listener separately.

## Examples

Run each example separately. They listen only on the local loopback interface. Configure access control and transport protection before receiving data from other hosts.

* Receive only OTLP/gRPC requests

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

* Receive both OTLP/gRPC and OTLP/HTTP requests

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

* Set receive limits, buffers and timeouts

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

For mutual TLS, replace the contents of `GRPC` in the first example with the settings below. Update the paths to point to a server certificate, private key, and client CA certificate that the collector can read. Restrict access to the private key. The client must trust the issuer of the server certificate, and the address must match the certificate. Test with a client that can present its own certificate. [`flusher_otlp`](../../flusher/extended/flusher-otlp.md#configuration-parameters) cannot currently provide a client certificate. For a local test with that plugin, use the plaintext gRPC listener on the loopback address in the first example.

```yaml
Endpoint: 127.0.0.1:4317
TLSConfig:
  TLSCert: /etc/loongcollector/test-certs/server.crt
  TLSKey: /etc/loongcollector/test-certs/server.key
  TLSAllowedCACerts:
    - /etc/loongcollector/test-certs/ca.crt
  TLSMinVersion: TLS12
```

Once HTTP is enabled, send each signal to `/v1/logs`, `/v1/metrics` or `/v1/traces` as appropriate. The following request should return HTTP 200. Check stdout for an event with `eventType` set to `log`. The body `order accepted` may appear as bytes such as `[]byte{0x6f, 0x72, 0x64, ...}`.

```bash
curl -si -H 'Content-Type: application/json' \
  --data-binary '{"resourceLogs":[{"scopeLogs":[{"logRecords":[{"severityText":"INFO","body":{"stringValue":"order accepted"}}]}]}]}' \
  http://127.0.0.1:4318/v1/logs
```
