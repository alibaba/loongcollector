# HTTP

## Overview

`flusher_http` converts events to the selected format and sends them to the receiver via HTTP POST. A 2xx response indicates success.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| Depends on the output protocol | Depends on the output protocol | Depends on the output protocol |

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use iLogtail v1.4.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `flusher_http`. |
| RemoteURL | string | Yes | Full URL for POST requests, including the path. |
| Headers | map[string]string | No | Additional request headers. For example, with `custom_single`, use `%{tag.__path__}` to extract the file path. |
| Query | map[string]string | No | Query parameters to append to the URL. For example, with `raw`, use `%{metadata.db}` to read event group metadata. |
| Timeout | int64 | No | Timeout for one request, in nanoseconds. Defaults to 60000000000 (60 seconds). |
| Retry.Enable | bool | No | Retries temporary network errors, timeouts, HTTP 5xx, 401 and 403. Defaults to `true`. |
| Retry.MaxRetryTimes | int | No | Maximum retries after the initial request fails. Defaults to 3. |
| Retry.InitialDelay | int64 | No | Initial backoff in nanoseconds. Defaults to 1000000000 (1 second). The interval doubles each time. The actual wait is a random duration between 50% and 100% of the current interval. |
| Retry.MaxDelay | int64 | No | Maximum backoff in nanoseconds. Defaults to 30000000000 (30 seconds). |
| Encoder | object | No | Encoder configuration. Takes precedence over `Convert`. Encoding does not extract event fields, so use fixed values for `Headers` and `Query`. |
| Encoder.Type | string | Conditional | Name of the encoder extension or a reference to a named instance. |
| Encoder.Options | object | No | Options passed when creating the encoder, such as `Format` and `SeriesLimit`. |
| Convert | object | No | [Conversion settings](../../../developer-guide/log-protocol/converter.md) used when no encoder is specified. |
| Convert.Protocol | string | No | `custom_single` (default), `custom_single_flatten`, `jsonline`, `influxdb` or `raw`. |
| Convert.Encoding | string | No | Use `json` (default) for the first three protocols and `custom` for `influxdb` and `raw`. |
| Convert.Separator | string | No | Separator for joining events in a group with `raw`, for example `"\n"`. By default, the plugin sends each event separately. |
| Convert.IgnoreUnExpectedData | bool | No | Defaults to `true`. Whether the plugin can skip unsupported events depends on the protocol. With `raw`, an unsupported event still causes an error and prevents delivery of the group. |
| Convert.TagFieldsRename | map[string]string | No | Map tag names to new output field names. |
| Convert.ProtocolFieldsRename | map[string]string | No | Rename the `contents`, `tags` or `time` field in `custom_single`. |
| Concurrency | int | No | Number of concurrent delivery workers. Must be a positive integer. Defaults to 1. |
| MaxConnsPerHost | int | No | Maximum connections per host. Defaults to 0 (unlimited). |
| MaxIdleConnsPerHost | int | No | Maximum idle connections per host. Defaults to `Concurrency + 1`. You can increase it. |
| IdleConnTimeout | int64 | No | Idle connection timeout in nanoseconds. Defaults to 90000000000 (90 seconds). Only a larger value overrides it. |
| WriteBufferSize | int | No | Write buffer size in bytes. A positive value overrides the HTTP transport default. |
| QueueCapacity | int | No | Number of event groups the delivery queue can hold. Defaults to 1024. |
| Authenticator | object | No | Authentication extension, such as [Basic Auth](../../extension/ext-basicauth.md). |
| Authenticator.Type | string | Conditional | Name of the extension to use for authentication. |
| Authenticator.Options | object | No | Options passed when creating the authentication extension. |
| FlushInterceptor | object | No | Interceptor called before sending a batch. Specify the extension and its settings with `Type` and `Options`. |
| RequestInterceptors | Array of objects | No | HTTP request interceptors wrap requests in configuration order. Each entry contains `Type` and optional `Options`. |
| AsyncIntercept | bool | No | Whether to intercept batches during asynchronous delivery. Defaults to `false`. |
| DropEventWhenQueueFull | bool | No | Whether to drop new event groups when the queue is full. Defaults to `false`, which waits for space. |
| Compression | string | No | `gzip` or `snappy`. Compression is off by default. |

Before using dynamic `Headers` or `Query`, check that the [conversion protocol](../../../developer-guide/log-protocol/converter.md) extracts the required fields. Use fixed values with `jsonline` and `Encoder` because neither returns dynamic fields.

The flusher treats HTTP 2xx as success. With retries enabled, HTTP 401, 403 and 5xx can trigger retries. Other 4xx responses, including 429, do not. Conversion failures, nonretryable errors and exhausted retries can lead to dropped data. Check both receiver records and collector alarms.

Keep credentials out of URLs and query strings. Debug logs can include request headers, full URLs and uncompressed bodies. Some alarms also record URLs and response bodies. Debug only with synthetic data in a controlled environment and redact logs before sharing them.

## Examples

Collect `*.log` files under `/home/test-log/` and send each record using `custom_single` with JSON encoding. The `x-filepath` request header comes from the event group's `__path__` tag.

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

Collect JSON logs from containers with the [Docker stdout plugin](../../input/extended/service-docker-stdout.md), flatten the fields and send batches to a local receiver using `jsonline`.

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

`jsonline` uses JSON encoding and flattens log fields and tags into the same object. Each queue entry can contain multiple logs. Size `QueueCapacity` according to batch size and available memory.

The example sends mock metrics to a service with Remote Write enabled. Put `Format` and `SeriesLimit` under `Encoder.Options`. You can also use the [Prometheus flusher](flusher-prometheus.md) directly.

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
