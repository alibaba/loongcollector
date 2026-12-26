# Default decoder extension

## Overview

[ext_default_decoder](https://github.com/alibaba/loongcollector/blob/main/plugins/extension/default_decoder/default_decoder.go) implements the [Decoder](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/decoder.go) interface for HTTP or UDP input. Set decoding options directly on the input that uses the extension. The [HTTP input](../input/extended/service-http-server.md) passes the options below. `service_udp_server` passes only `Format`.

## Event support

See [Event support](../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| Depends on the input protocol | Depends on the input protocol | Depends on the input protocol |

## Stability

[Alpha](../stability-level.md)

## Recommended version

* Use iLogtail v1.5.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
|-------------------|---------|------|-----------------------------------------------------------------------------------------------------|
| Format | string | Yes | [Built-in formats](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/decoder/decoder.go) include `raw`, `sls`, `prometheus`, `influxdb` (alias `influx`), `statsd`, `otlp_logv1`, `otlp_metricv1`, `otlp_tracev1` and `pyroscope`. Check that the input supports the required transport. |
| FieldsExtend | bool | No | Defaults to `false`. Enables additional field types when `Format` is `influxdb` or `influx`. |
| DisableUncompress | bool | No | Set to `true` to skip decompression. Defaults to `false`. Applies only to `raw`. |
| AllowUnsafeMode | bool | No | Allows the Prometheus decoder to use its fast parsing path. Defaults to `false`. |
| Tags | map[string]string | No | Tags to attach to Pyroscope data. |

## Examples

Use `service_http_server` to receive InfluxDB line protocol data locally.

```yaml
enable: true
inputs:
  - Type: service_http_server
    Address: "http://127.0.0.1:18888"
    Format: influxdb
    Decoder: ext_default_decoder
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

After loading the configuration, send a weather observation from the same host.

```shell
curl 'http://127.0.0.1:18888/write?db=mydb' --data-binary 'weather,city=hz value=34'
```

A successful request returns HTTP 204. Look for a `weather` metric on stdout with the `city` label set to `hz` and the `value` field set to `34`.
