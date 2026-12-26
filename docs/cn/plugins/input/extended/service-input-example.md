# ServiceInput 示例插件

## 简介

`service_input_example` 演示如何实现 `ServiceInput`。它在 `/data` 接收 HTTP 请求，只有请求头 `test` 非空时才生成日志。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/input/example/service_example.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，无默认值（必填） | 插件类型，固定为 `service_input_example`。 |
| Address | string，`:19000` | HTTP 监听地址。默认监听所有可用接口。本地测试请显式绑定回环地址。 |

## 样例

* 采集配置

```yaml
enable: true
inputs:
  - Type: service_input_example
    Address: "127.0.0.1:19000"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输入

```bash
curl --header "test:val123" http://127.0.0.1:19000/data
```

* 输出

```json
{
    "eventType":"log",
    "test":"val123"
}
```
