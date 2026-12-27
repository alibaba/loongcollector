# Prometheus

## Overview

`flusher_prometheus` pushes metrics over Prometheus Remote Write. It uses the [HTTP flusher](flusher-http.md) to send Snappy-compressed Protobuf messages.

The default encoder preserves single-value metric names. Each numeric field in a multivalue metric produces one sample named `<metric-name>_<field-name>`. Boolean and string fields produce no samples. The encoder ignores labels with an empty name or value and any existing `__name__` label.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `flusher_prometheus`. |
| Endpoint | string | Yes | Full HTTP or HTTPS URL of the Prometheus Remote Write receiver. Overrides `RemoteURL`. |
| SeriesLimit | int | No | Maximum time series per request with the built-in encoder. Defaults to 1000. |
| Headers | map[string]string | No | Additional fixed request headers. The plugin sets `User-Agent`, `Content-Type`, `Content-Encoding` and `X-Prometheus-Remote-Write-Version`. |
| Query | map[string]string | No | Additional fixed query parameters. The default encoder does not extract variables from events. |
| Concurrency | int | No | Number of delivery workers. Omitting this setting uses the HTTP plugin default of 1. An explicit nonpositive value selects 2. |
| MaxConnsPerHost | int | No | Maximum connections per host. Defaults to 50 and is at least twice `Concurrency`. |
| MaxIdleConnsPerHost | int | No | Maximum idle connections per host. Defaults to 50 and is at least twice `Concurrency`. |
| WriteBufferSize | int | No | Write buffer size in bytes. Defaults to 65536. |
| DropEventWhenQueueFull | bool | No | Whether to drop new event groups when the queue is full. Defaults to `true`. Set to `false` to wait for space. |
| Encoder | object | No | Defaults to `ext_default_encoder` with the `prometheus` format. If you specify an encoder, configure its options separately. |
| Compression | string | No | Omit this field to use the default, `snappy`. Setting `gzip` overrides `Content-Encoding` and changes the compression of the request body. Receivers that require Snappy will reject the request. |
| Convert | object | No | Inherited from the HTTP flusher. Remote Write uses `Encoder` to encode requests. Setting `Convert` has no effect on the output format of the built-in encoder. |
| Timeout | int64 | No | Timeout for one request, in nanoseconds. Defaults to 60000000000 (60 seconds). |
| Retry.Enable | bool | No | Retries temporary network errors, timeouts, HTTP 5xx, 401 and 403. Defaults to `true`. |
| Retry.MaxRetryTimes | int | No | Maximum retries after the initial request fails. Defaults to 3. |
| Retry.InitialDelay | int64 | No | Initial backoff in nanoseconds. Defaults to 1000000000 (1 second). The interval doubles each time. The actual wait is a random duration between 50% and 100% of the current interval. |
| Retry.MaxDelay | int64 | No | Maximum backoff in nanoseconds. Defaults to 30000000000 (30 seconds). |
| IdleConnTimeout | int64 | No | Idle connection timeout in nanoseconds. Defaults to 90000000000 (90 seconds). Only a larger value overrides it. |
| QueueCapacity | int | No | Number of event groups the delivery queue can hold. Defaults to 1024. |
| Authenticator | object | No | Authentication extension, such as [Basic Auth](../../extension/ext-basicauth.md). |
| Authenticator.Type | string | Conditional | Name of the extension to use for authentication. |
| Authenticator.Options | object | No | Options passed when creating the authentication extension. |
| FlushInterceptor | object | No | Interceptor called before sending a batch. Specify the extension and its settings with `Type` and `Options`. |
| RequestInterceptors | Array of objects | No | HTTP request interceptors wrap requests in configuration order. Each entry contains `Type` and optional `Options`. |
| AsyncIntercept | bool | No | Whether to intercept batches during asynchronous delivery. Defaults to `false`. |

The plugin reuses the delivery and retry logic of the [HTTP flusher](flusher-http.md). HTTP 429 does not trigger retries. If rate limiting occurs, check receiver capacity and collector alarms. Debug logs may include request headers, URLs and bodies. Some alarms record URLs and response bodies. Keep credentials out of URLs and redact logs before exporting them.

## Examples

Enable Remote Write ingestion on the receiver and set `Endpoint` to its URL. This example generates mock metrics every five seconds. Use HTTPS across hosts and configure authentication as needed. After loading the configuration, run both queries on the receiver.

* `single_metrics_mock{service="example"}` checks the single-value metric.
* `multi_values_metrics_mock_Index{service="example"}` checks the `Index` field of the multivalue metric.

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
