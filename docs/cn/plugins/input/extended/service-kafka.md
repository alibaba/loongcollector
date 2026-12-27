# Kafka

## 简介

`service_kafka` 消费 Kafka 消息，按 `Format` 解码并提交事件。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

具体输出取决于 `Format`。例如 `raw` 生成日志，`otlp_metricv1` 生成指标，`otlp_tracev1` 生成 Span。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
|---------------------------|---------|------|---------------------------------------------------------------------------------------------------------------------------------------------|
| Type | string | 是 | 插件类型，指定为 `service_kafka`。 |
| Format | string | 否 | 消息格式，如 `raw`、`sls`、`prometheus`、`otlp_metricv1`、`otlp_tracev1`。默认为 `raw`，将消息值写入日志内容。消息 key 非空时作字段名，空 key 使用 `content`。 |
| Version | string | 否 | Kafka 协议版本。未指定时使用 Sarama 的默认版本。 |
| Brokers | Array | 是 | Kafka 服务器地址列表。 |
| ConsumerGroup | string | 是 | Kafka 消费组名称。 |
| Topics | Array | 是 | 待消费的 Kafka 订阅主题列表。 |
| ClientID | string | 是 | 消费客户端标识，需设置非空字符串。 |
| Offset | string | 否 | Kafka 初始消费位移类型，可选值包括：oldest 和 newest。如果未添加该参数，则默认使用 oldest，表示从最早可用的位移处开始消费。 |
| SASLUsername | string | 否 | SASL 用户名。 |
| SASLPassword | string | 否 | SASL 密码。 |
| Assignor | string | 否 | 消费组消费分区分配策略。可以设置选项：range, roundrobin, sticky，默认值：range |
| FieldsExtend | bool | 否 | 允许 InfluxDB 格式解析额外的字段类型，默认 `false`。 |

协议由 `Format` 选择。旧配置中的 `Decoder`、`MaxMessageLen` 不参与消息解析，`raw` 直接读取消息值，不使用 `DisableUncompress`。OTLP 格式可通过 Kafka 消息头 `Content-Type` 指定 `application/json`，默认按 `application/x-protobuf` 解码。解码失败的消息会被跳过，建议先用测试消费组核对格式。

插件将消息放入内部通道后即标记消费进度，不等待下游写入确认。请结合消费者组的已提交偏移量、解码告警和目标端实际收到的数据检查投递结果。

仅当 `SASLUsername` 和 `SASLPassword` 同时非空时，插件才会启用 SASL。当前输入插件未启用 TLS，Kafka 输出插件的 TLS 参数也不适用于此处。SASL 认证本身不提供这里所需的传输加密。请在满足传输保护要求的受控环境中使用，并在接收端核对实际认证状态。

## 样例

使用 `test-group` 消费组从本机 Kafka 的 `topicA` 和 `topicB` 读取消息，结果写入标准输出。

* 输入

```json
{"payload":"foo"}
```

### 采集配置

本例假设 Kafka 在本机监听 9092 端口，主题已经创建。启动采集后，向 `topicA` 写入一条值为 `{"payload":"foo"}`、无键的消息。

```yaml
enable: true
inputs:
  - Type: service_kafka
    Version: "2.1.1"
    Brokers:
      - "127.0.0.1:9092"
    ConsumerGroup: test-group
    Topics:
      - topicA
      - topicB
    ClientID: docs-consumer
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出（示意）

消息没有 key 时，日志的 `content` 字段保存完整消息值。

```json
{"eventType":"log","name":"","timestamp":1700000000000000000,"observedTimestamp":0,"tags":{},"offset":0,"level":"","traceID":"","spanID":"","content":"{\"payload\":\"foo\"}"}
```
