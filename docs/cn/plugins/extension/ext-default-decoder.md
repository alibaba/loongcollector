# 默认解码器扩展

## 简介

[ext_default_decoder](https://github.com/alibaba/loongcollector/blob/main/plugins/extension/default_decoder/default_decoder.go) 实现了 [Decoder](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/decoder.go) 接口，可用于解析 HTTP 或 UDP 输入的数据。请将解码选项直接写在调用扩展的输入插件中。[HTTP 输入](../input/extended/service-http-server.md)会传入下表中的选项，`service_udp_server` 只传入 `Format`。

## 事件能力

列含义见 [概览 · 事件能力列说明](../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| 按输入协议 | 按输入协议 | 按输入协议 |

## 版本

[Alpha](../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.5.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
|-------------------|---------|------|-----------------------------------------------------------------------------------------------------|
| Format | string | 是 | [内置格式](https://github.com/alibaba/loongcollector/blob/main/pkg/protocol/decoder/decoder.go)包括 `raw`、`sls`、`prometheus`、`influxdb`（别名 `influx`）、`statsd`、`otlp_logv1`、`otlp_metricv1`、`otlp_tracev1` 和 `pyroscope`。请确认所选输入支持相应的传输协议。 |
| FieldsExtend | bool | 否 | 默认 `false`。当 `Format` 为 `influxdb` 或 `influx` 时，启用对更多字段类型的解析。 |
| DisableUncompress | bool | 否 | 设为 `true` 时跳过解压。默认 `false`，仅作用于 `raw`。 |
| AllowUnsafeMode | bool | 否 | 允许 Prometheus 解码器使用快速解析路径，默认 `false`。 |
| Tags | map[string]string | 否 | 为 Pyroscope 数据附加标签。 |

## 样例

用 `service_http_server` 在本机接收 InfluxDB 行协议数据。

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

加载配置后，在同一台主机上写入一条天气观测记录。

```shell
curl 'http://127.0.0.1:18888/write?db=mydb' --data-binary 'weather,city=hz value=34'
```

请求成功时返回 HTTP 204。标准输出中应出现一条名为 `weather` 的指标，标签 `city` 为 `hz`，字段 `value` 为 `34`。
