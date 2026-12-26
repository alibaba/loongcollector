# Receiving HTTP data

## Overview

`service_http_server` receives HTTP requests over TCP or a Unix domain socket. It decodes each request in the specified format and submits the resulting events.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.5.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `service_http_server`. |
| Decoder | string | No | Decoder extension. Defaults to `ext_default_decoder`. |
| Format | string | Yes | The [built-in decoder](../../extension/ext-default-decoder.md) supports `raw`, `sls`, `prometheus`, `influxdb` (alias `influx`), `statsd`, `otlp_logv1`, `otlp_metricv1`, `otlp_tracev1` and `pyroscope`. Use lowercase names without spaces so the correct default paths and response codes apply. |
| Address | string | Yes | Listen address such as `http://127.0.0.1:12345`, or a local socket such as `unix:///path/to/socket`. |
| Path | string | No | Path appended to the address. The three OTLP formats default to `/v1/logs`, `/v1/metrics` and `/v1/traces` respectively. Pyroscope uses `/ingest`. The path does not enforce access control. |
| ReadTimeoutSec | int | No | Read timeout in seconds. Defaults to 10. |
| ShutdownTimeoutSec | int | No | Server shutdown timeout in seconds. Defaults to 5. |
| MaxBodySize | int64 | No | Request body read limit in bytes. Defaults to 67108864 (64 MiB). The compression format affects how the limit is applied, as explained below. |
| UnlinkUnixSock | bool | No | Defaults to `true`. Before listening, the plugin unlinks the final path without checking the file type. This can delete a regular file. Set this option to `false` explicitly. |
| FieldsExtend | bool | No | Allows additional field types when parsing InfluxDB data. Defaults to `false`. |
| QueryParams | string array | No | Names of query parameters whose nonempty values to copy to group metadata. None by default. |
| QueryParamPrefix | string | No | Prefix prepended directly to query parameter keys. Empty by default. |
| HeaderParams | string array | No | Names of request headers whose nonempty values to copy to group metadata. None by default. |
| HeaderParamPrefix | string | No | Prefix prepended directly to header keys. Empty by default. |
| DisableUncompress | bool | No | Disable decompression for `raw` requests. Defaults to `false`. |
| Tags | map[string]string | No | Additional tags for the `pyroscope` format. |
| DumpData | bool | No | Dump requests to local files for debugging. Defaults to `false`. Files can contain sensitive headers and bodies. |
| DumpDataKeepFiles | int | No | Number of dump files to retain. Defaults to 5. |
| AllowUnsafeMode | bool | No | Enable the fast Prometheus decoder. Defaults to `false`. |

The server uses plain HTTP. For access across hosts, provide TLS termination and access controls on a managed network. Configure one format per listener. Different paths on the same port cannot distinguish separate plugin instances. For a Unix domain socket, choose a new, unused path in a private directory reserved for this instance. Check the complete path formed by appending `Path` to `Address`, including default suffixes for formats such as OTLP. Create the parent directories before starting the server.

With default decompression, `MaxBodySize` limits the decompressed bytes read for gzip and the compressed bytes read before decoding Snappy and LZ4. The setting therefore cannot cap memory use after decompression. Limit request sources and sizes at a controlled entry point. With decompression disabled for `raw`, the limit applies to the original request body.

## Examples

Load one configuration at a time. Check port availability before sending requests. The `-i` option shows the HTTP status. Then check the collector's stdout for the resulting events. The examples show only key debug fields. OTLP log bodies may appear as `[]byte{...}`. The descriptions use decoded text.

### Receive OTLP logs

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

Use a complete OTLP request. Set `Content-Type` to `application/json` for JSON or `application/x-protobuf` for binary Protobuf.

```bash
curl -si -H 'Content-Type: application/json' \
  --data-binary '{"resourceLogs":[{"scopeLogs":[{"logRecords":[{"severityText":"INFO","body":{"stringValue":"order accepted"}}]}]}]}' \
  http://127.0.0.1:12345/v1/logs
```

Expect HTTP 204 and a log event with the body `order accepted`. Debug output may show the body as a byte array such as `[]byte{0x6f, 0x72, 0x64, ...}`.

### Receive OTLP logs, metrics and traces

Assign a separate port to each signal.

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

All three requests should return HTTP 204. Look for the log `received request`, a `demo.pending` metric with value 3 and a span named `GET /demo`.

### Receive raw bytes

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

Expect HTTP 204. The log's `content` field should contain `hello from HTTP`. On the `[Event]` line, check `metadata` for `query_team:demo` and `header_X-Region:west`.

### Receive data from a Pyroscope agent

This example uses the `/ingest` endpoint and folded stacks. If you use an SDK, check that the client supports this endpoint and format.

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

Expect one log with `dataType` set to `CallStack`. At 100 samples per second, three samples represent 30000000 nanoseconds.
