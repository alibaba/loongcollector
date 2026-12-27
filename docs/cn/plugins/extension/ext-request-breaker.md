# RequestBreaker 请求拦截扩展

## 简介

`ext_request_breaker` 实现了 [RequestInterceptor 接口](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/request_interceptor.go)。在 [flusher_http](../flusher/extended/flusher-http.md) 的 `RequestInterceptors` 中引用它，可在后端持续出错时快速拒绝请求。

## 事件能力

列含义见 [概览 · 事件能力列说明](../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| 请求级 | 请求级 | 请求级 |

## 版本

[Alpha](../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.5.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
|-----------------|-------|------|-------------------------------------------------|
| Type | string | 是 | 固定为 `ext_request_breaker`。 |
| Options | object | 否 | 熔断参数。省略时使用插件默认值。 |
| Options.FailureRatio | float | 否 | 触发熔断的失败率阈值，默认 0.10，即 10%。 |
| Options.WindowInSeconds | int | 否 | 统计成功和失败请求的时间窗口，默认 10 秒。 |

## 样例

在本机准备接收 HTTP POST 的测试服务，监听 `127.0.0.1:8086`，路径为 `/write`。先让服务返回 HTTP 200，检查是否收到了由 `metric_mock` 生成的 JSON 数据。熔断参数放在拦截器的 `Options` 中。

```yaml
enable: true
inputs:
  - Type: metric_mock
    IntervalMs: 1000
    Fields:
      sample: 1
flushers:
  - Type: flusher_http
    RemoteURL: http://127.0.0.1:8086/write
    Convert:
      Protocol: custom_single
      Encoding: json
    RequestInterceptors:
      - Type: ext_request_breaker
        Options:
          FailureRatio: 0.1
          WindowInSeconds: 10
```

在独立测试环境中暂停接收服务，观察采集器的请求失败日志。恢复服务后，确认新请求可以再次到达。请同时检查发送重试和队列设置，熔断本身不保证失败数据能够重发。
