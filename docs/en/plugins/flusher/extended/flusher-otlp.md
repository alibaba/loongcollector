# Sending OTLP data

## Overview

`flusher_otlp` sends logs, metrics and traces to OpenTelemetry receivers over OTLP/gRPC. You can configure endpoints and retries separately for each signal.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use iLogtail v1.5.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `flusher_otlp`. |
| Version | string | No | The only supported value is `v1`, the default. |
| Logs | object | No | Log delivery settings. |
| Metrics | object | No | Metric delivery settings. |
| Traces | object | No | Trace delivery settings. |

Configure at least one signal. Unconfigured signals are skipped. Set the following fields under `Logs`, `Metrics` or `Traces`, for example `Logs.Endpoint`.

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Endpoint | string | Yes | gRPC destination, such as `127.0.0.1:4317`. The `https://` prefix enables TLS with a minimum version of TLS 1.3. Using no prefix or `http://` selects plaintext gRPC. Omit HTTP API paths. |
| Headers | map[string]string | No | Metadata added to gRPC calls. Both keys and values must be strings. |
| Compression | string | No | Compression is off by default. The configuration accepts `none`, `gzip`, `snappy` and `zstd`. Before enabling compression, verify that both client and server support and have registered the codec. |
| Timeout | int | No | Timeout per call in milliseconds. Defaults to 5000. |
| WaitForReady | bool | No | Waits for a ready connection. Defaults to `false`. Enabling this also makes connection establishment block, subject to `Timeout`. |
| ReadBufferSize | int | No | Read buffer size in bytes. Only positive values take effect. |
| WriteBufferSize | int | No | Write buffer size in bytes. Only positive values take effect. |
| Retry.Enable | bool | No | Retries recoverable gRPC errors. Defaults to `false`. |
| Retry.MaxCount | int | No | Maximum retries after the first failed request. Defaults to 0. Set a positive value and enable `Retry.Enable`. |
| Retry.DefaultDelay | int64 | No | Wait in nanoseconds when the server supplies no retry delay. Defaults to 0. Use `1000000000` for one second. |

The [gRPC client](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/grpc_helper.go) currently ignores `BalancerName`. Do not rely on this field to select a load balancing policy. The `https://` prefix enables server certificate verification. The plugin has no options for a client certificate and private key, so it cannot connect directly to a receiver that requires mutual TLS.

The [OTLP converter](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/converter/otlp.go) selects output fields by event type.

* The log body comes from `content`. Only strings and byte arrays are supported, and the plugin sends both as OTLP bytes. Log tags become attributes. Other parsed fields do not automatically become attributes. If an earlier processor removes `content`, the body may be empty. Retain this field when you need the body.
* The plugin reads `Gauge`, `Counter` and `RateCounter` as single values. Passing multivalue data as these types may produce zeros. `Untyped` and `Meter` produce no data points. Check the metric type, value structure and actual data at the receiver.
* When you configure multiple signals, other clients may start even if one fails to initialize. If any of the [clients that have been created](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/opentelemetry/flusher_otlp.go) is unready, delivery of other signals may also pause. Configure only the endpoints you use.
* The plugin sends signals concurrently, returns the result of just one call, and does not inspect OTLP partial success responses. Even when `Export` succeeds, check accepted and rejected counts at each receiver and review delivery alarms.

## Examples

Start a [local OTLP/gRPC receiver](../../input/extended/service-otlp.md#examples) on `127.0.0.1:4317`. Load the following configuration, append a line to a `.log` file under `/home/test-log/` and verify the log at the receiver.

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

### Forwarding OTLP data

Choose one of the two examples. Use separate input and output ports to avoid a forwarding loop. The first example accepts local gRPC requests on port `4316`, forwards logs and metrics to port `4317` and ignores traces.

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

The second example receives HTTP requests on port `4318` and forwards the three signals to separate gRPC receivers. Confirm that the receivers on `4317`, `4319` and `4320` each support the corresponding signal.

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
