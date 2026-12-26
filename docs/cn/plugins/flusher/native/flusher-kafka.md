# Kafka

## 简介

`flusher_kafka_native` 基于 librdkafka，将每个事件序列化为 JSON 后异步发送到 Kafka。当前开源版仅在 Linux 上注册此插件。

源代码：[FlusherKafka.cpp](https://github.com/alibaba/loongcollector/blob/main/core/plugin/flusher/kafka/FlusherKafka.cpp)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

原生 JSON 序列化器支持日志、单值和多值 Untyped 指标及 Span。对于指标和 Span，建议使用静态 `Topic` 和默认的 `PartitionerType: random`。按日志字段设置的 `HashKeys` 只能从日志事件取值。动态 Topic 中的 `%{content.field}` 也要求事件有对应日志字段。

请同时确认输入端能够保留指标值。例如，`input_internal_metrics` 产生的多值指标可以直接发送。通过 [input_forward](../../input/native/input-forward.md) 接收时，当前解析器只保留单值指标的值。

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.2.6 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- | :--- |
| `Type` | string | 是 | / | 固定为 `flusher_kafka_native` |
| `Brokers` | []string | 是 | / | Kafka 集群地址列表，如 `["host1:9092", "host2:9092"]` |
| `Topic` | string | 是 | / | 发送的目标 Topic 名称。支持按日志内容和组标签动态生成。 |
| `Version` | string | 否 | `"1.0.0"` | Kafka 协议版本，格式 `x.y.z[.n]`，用于推导底层 librdkafka 兼容参数。 |
| `BulkFlushFrequency` | uint | 否 | `0` | 批量发送等待时长（毫秒），映射 `linger.ms` |
| `BulkMaxSize` | uint | 否 | `2048` | 单批最大消息数，映射 `batch.num.messages` |
| `MaxMessageBytes` | uint | 否 | `1000000` | 单条消息最大字节数，映射 `message.max.bytes` |
| `QueueBufferingMaxKbytes` | uint | 否 | `1048576` | 本地队列总容量（KB），映射 `queue.buffering.max.kbytes` |
| `QueueBufferingMaxMessages` | uint | 否 | `100000` | 本地队列最大消息数，映射 `queue.buffering.max.messages` |
| `RequiredAcks` | int | 否 | `1` | 确认级别，填写整数 `0`、`1` 或 `-1`（全部同步副本确认），映射到 `acks`。 |
| `Timeout` | uint | 否 | `30000` | 请求超时（毫秒），映射 `request.timeout.ms` |
| `MessageTimeoutMs` | uint | 否 | `300000` | 消息发送（含重试）超时（毫秒），映射 `message.timeout.ms` |
| `MaxRetries` | uint | 否 | `3` | 失败重试次数，映射 `message.send.max.retries` |
| `RetryBackoffMs` | uint | 否 | `100` | 重试退避（毫秒），映射 `retry.backoff.ms` |
| `Kafka` | map[string]string | 否 | / | 自定义 librdkafka 参数，最后应用，可能覆盖前面的设置。请勿重复指定安全协议、认证或证书参数。 |
| `Headers` | header 数组 | 否 | / | Kafka 消息头，静态键值对数组，`value` 仅支持字符串 |
| `PartitionerType` | string | 否 | `random` | 分区策略：`random` 或 `hash`。默认 `random`。当为 `hash` 时，会基于指定的 `HashKeys` 生成消息键（Key），并使用 `murmur2_random` 作为底层分区器。 |
| `HashKeys` | []string | 使用 `hash` 时必填 | 无 | 参与分区键生成的字段（仅对 `LOG` 事件生效）。每项必须以 `content.` 前缀开头，如：`["content.service", "content.user"]`。当 `PartitionerType` = `hash` 时必填。 |
| `Compression` | string | 否 | `none` | 压缩算法：例如 `none`、`gzip`、`snappy`、`lz4`，映射 `compression.codec` |
| `CompressionLevel` | int | 否 | `-1` | 压缩级别，映射 `compression.level` |
| `Authentication.TLS.Enabled` | bool | 否 | false | 启用 TLS。仅使用 TLS 时协议为 `ssl`，与 SASL 或 Kerberos 同时使用时为 `sasl_ssl`。 |
| `Authentication.TLS.CAFile` | string | 否 | / | CA 证书路径，映射 `ssl.ca.location` |
| `Authentication.TLS.CertFile` | string | 否 | / | 客户端证书路径，映射 `ssl.certificate.location`（与 KeyFile 必须成对配置，否则将视为配置错误） |
| `Authentication.TLS.KeyFile` | string | 否 | / | 客户端私钥路径，映射 `ssl.key.location`（与 CertFile 必须成对配置，否则将视为配置错误） |
| `Authentication.TLS.KeyPassword` | string | 否 | / | 私钥口令，映射 `ssl.key.password`（可选） |
| `Authentication.SASL.Mechanism` | string | 否 | / | SASL 机制：`PLAIN`、`SCRAM-SHA-256`、`SCRAM-SHA-512` 等，对应 `sasl.mechanisms`。 |
| `Authentication.SASL.Username` | string | 否 | / | SASL 用户名（当设置 `Mechanism` 时必填），对应 `sasl.username`。 |
| `Authentication.SASL.Password` | string | 否 | / | SASL 密码（当设置 `Mechanism` 时必填），对应 `sasl.password`。 |
| `Authentication.Kerberos.Enabled` | bool | 否 | false | 启用 Kerberos(GSSAPI) 认证，启用后 SASL(PLAIN/SCRAM) 不可同时设置。 |
| `Authentication.Kerberos.Mechanisms` | string | 否 | `GSSAPI` | Kerberos 机制（通常为 `GSSAPI`），对应 `sasl.mechanisms`。 |
| `Authentication.Kerberos.ServiceName` | string | 否 | `kafka` | Kafka 服务名，对应 `sasl.kerberos.service.name`。 |
| `Authentication.Kerberos.Principal` | string | 否 | / | Kerberos 主体（启用 Kerberos 时必填）。 |
| `Authentication.Kerberos.Keytab` | string | 否 | / | Kerberos keytab（启用 Kerberos 时必填）。 |
| `Authentication.Kerberos.KinitCmd` | string | 否 | / | 自定义 `kinit` 命令（通常无需配置）。|

## 样例

在本机 Kafka 中创建 `test-topic`，确认采集进程有写入权限。在采集器的工作目录中创建空文件 `native.log`，再加载以下配置。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - "./native.log"
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_kafka_native
    Brokers: ["127.0.0.1:9092"]
    Topic: "test-topic"
    Version: "3.6.0"
    MaxMessageBytes: 5242880
    MaxRetries: 2
    Headers:
      - key: "h1"
        value: "v1"
      - key: "h2"
        value: "v2"
    Compression: lz4
    CompressionLevel: -1
```

加载配置后，在同一工作目录追加一条日志。消费 `test-topic` 中的消息，核对 `message` 字段和两个消息头。

```bash
printf '%s\n' '{"service":"payments","user":"guest","message":"accepted"}' >> ./native.log
```

## 动态 Topic

`Topic` 支持动态格式化，按事件内容或分组标签动态路由到不同的 Kafka Topic。支持的占位符：

- `%{content.key}`: 取日志内容中的字段值（仅对 `LOG` 类型事件生效）。
- `%{tag.key}`: 取分组标签（`GroupTags`）中的键值。
- `${ENV_NAME}` 引用采集器进程的环境变量，在加载配置时展开。使用 `%{tag.env}` 引用名为 `env` 的组标签。

将上例的 `flushers` 部分替换为以下片段，保留 JSON 解析步骤。示例日志会写入 `app-payments`。请提前创建目标主题。

```yaml
flushers:
  - Type: flusher_kafka_native
    Brokers: ["127.0.0.1:9092"]
    Topic: "app-%{content.service}"
    Version: "3.6.0"
```

若输入端已提供 `env` 组标签，也可以组合标签和日志字段路由。

```yaml
flushers:
  - Type: flusher_kafka_native
    Brokers: ["127.0.0.1:9092"]
    Topic: "%{tag.env}-%{content.service}"
    Version: "3.6.0"
```

当动态格式化失败（字段缺失等）时，将回退到原始 `Topic` 模板字符串对应的静态值，并记录错误日志。模板可能包含 Kafka 不允许的字符，导致发送失败。请确保每条事件都具有模板所需的字段。

## 分区策略

当需要将相同业务键的日志落到同一分区时，可以开启 `hash` 分区：

- `PartitionerType: "hash"`：启用哈希分区，内部映射为 librdkafka `partitioner=murmur2_random`，与 Java 客户端默认分区器兼容（NULL Key 随机分配）。
- `HashKeys`：按配置顺序提取非空日志字段，以 `###` 连接成消息 Key。示例日志的 Key 为 `payments###guest`。所有字段都为空时，无法按业务键固定分区。

```yaml
flushers:
  - Type: flusher_kafka_native
    Brokers: ["127.0.0.1:9092"]
    Topic: "hash-topic"
    Version: "2.8.0"
    PartitionerType: "hash"
    HashKeys: ["content.service", "content.user"]
```

## TLS 配置

支持通过 TLS/SSL 安全连接到 Kafka 集群。

```yaml
flushers:
  - Type: flusher_kafka_native
    Brokers: ["broker.example.com:9093"]
    Topic: "tls-topic"
    Version: "2.8.0"
    Headers:
      - key: "env"
        value: "prod"
    Authentication:
      TLS:
        Enabled: true
        CAFile: "/etc/kafka/ssl/ca.crt"
        CertFile: "/etc/kafka/ssl/client.crt"
        KeyFile: "/etc/kafka/ssl/client.key"
```

## SASL 示例

使用 `PLAIN` 时请同时启用 TLS。将 `KAFKA_USERNAME` 和 `KAFKA_PASSWORD` 注入采集器进程，按实际证书路径修改配置。

```yaml
flushers:
  - Type: flusher_kafka_native
    Brokers: ["broker.example.com:9093"]
    Topic: "sasl-topic"
    Version: "3.6.0"
    Authentication:
      TLS:
        Enabled: true
        CAFile: "/etc/kafka/ssl/ca.crt"
      SASL:
        Mechanism: "PLAIN"
        Username: "${KAFKA_USERNAME}"
        Password: "${KAFKA_PASSWORD}"
```

## Kerberos 示例

使用 SASL 或 Kerberos 时，若未启用 TLS，底层使用 `sasl_plaintext`。请同时启用 TLS，确认服务端监听地址、CA 证书和身份配置一致，并限制 Keytab 的读取权限。

```yaml
flushers:
  - Type: flusher_kafka_native
    Brokers: ["broker.example.com:9093"]
    Topic: "krb-topic"
    Version: "2.8.0"
    Authentication:
      TLS:
        Enabled: true
        CAFile: "/etc/kafka/ssl/ca.crt"
      Kerberos:
        Enabled: true
        ServiceName: "kafka"
        Principal: "client@EXAMPLE.COM"
        Keytab: "/etc/security/keytabs/client.keytab"
        # 仅在需要自定义票据刷新命令时设置 KinitCmd
```

## Headers

每一项都必须使用小写的 `key` 和 `value` 字段。值为固定字符串，随每条消息一同发送。下例替换基础示例的输出部分。

```yaml
flushers:
  - Type: flusher_kafka_native
    Brokers: ["127.0.0.1:9092"]
    Topic: "test-topic"
    Version: "3.6.0"
    MaxMessageBytes: 5242880
    MaxRetries: 2
    Headers:
      - key: "trace_id"
        value: "fixed-trace"
      - key: "source"
        value: "loongcollector"
```

## 压缩支持

`Compression` 和 `CompressionLevel` 交由当前构建的 librdkafka 校验。`CompressionLevel: -1` 表示沿用库的默认设置。请确认客户端和 Broker 都支持所选算法，并检查初始化日志。以下示例使用 LZ4。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - "./native.log"
flushers:
  - Type: flusher_kafka_native
    Brokers: ["127.0.0.1:9092"]
    Topic: "test-topic"
    Version: "3.6.0"
    Compression: lz4
    CompressionLevel: -1
```
