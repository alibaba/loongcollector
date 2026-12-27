# Kafka

## 简介

`flusher_kafka_v2` 使用 Go 客户端将事件写入 Kafka。原生插件的参数和时间单位见 [Kafka（C++）](../native/flusher-kafka.md)。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 日志记录 | 日志记录 |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.6.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
|---------------------------------------|----------|------|------------------------------------------------------------------------------------------------------------|
| Type | string | 是 | 固定为 `flusher_kafka_v2`。 |
| Brokers | []string | 是 | Broker 地址列表。每项使用 `主机:端口`。 |
| RequiredACKs | int | 否 | 生产者确认级别。`0` 不等待确认，`1` 等待分区 leader 确认，`-1` 等待同步副本确认。默认值为 `1`。 |
| KeepAlive | int64 | 否 | TCP 保活间隔，单位为纳秒，默认 0。设置 30 秒时填写 `30000000000`。 |
| ChanBufferSize | int | 否 | Sarama 内部通道的缓冲容量，默认 256。 |
| Topic | string | 是 | 目标主题。支持动态名称，如 `docs_%{content.application}`。 |
| Version | string | 否 | Kafka 协议版本，默认 `"1.0.0"`。请填写客户端支持的版本字符串。 |
| Headers | []object | 否 | Kafka 消息头，配置方法见下文。 |
| Convert | object | 否 | 数据转换协议和编码配置。 |
| Convert.Protocol | string | 否 | 支持 `custom_single`（默认）和 `custom_single_flatten`。 |
| Convert.Encoding | string | 否 | 数据编码，使用 `json`（默认）。 |
| Convert.TagFieldsRename | map[string]string | 否 | 映射组标签的输出名称，例如 `__hostname__: hostname`。 |
| Convert.ProtocolFieldsRename | map[string]string | 否 | 重命名 `custom_single` 的 `contents`、`tags`、`time` 字段，例如 `time: event_time`。 |
| Authentication | Struct | 否 | Kafka 连接的认证和加密配置，按服务端要求选择 SASL、TLS 或 Kerberos。 |
| Authentication.PlainText.Username | string | 否 | 使用用户名和密码认证时的用户名。 |
| Authentication.PlainText.Password | string | 否 | 与用户名对应的密码。请通过运行环境注入。 |
| Authentication.SASL.Username | string | 否 | SASL 用户名。 |
| Authentication.SASL.Password | string | 否 | SASL 密码。 |
| Authentication.SASL.SaslMechanism | string | 否 | SASL 机制，支持 `PLAIN`、`SCRAM-SHA-256` 和 `SCRAM-SHA-512`。 |
| Authentication.TLS.Enabled | bool | 否 | 是否启用 TLS。启用后请同时验证服务端证书。 |
| Authentication.TLS.CAFile | string | 否 | 受信任的 CA 证书文件路径。 |
| Authentication.TLS.CertFile | string | 否 | 双向认证时使用的客户端证书文件路径。 |
| Authentication.TLS.KeyFile | string | 否 | 双向认证时使用的客户端私钥路径。 |
| Authentication.TLS.MinVersion | string | 否 | 最低 TLS 版本，默认 `"1.2"`。 |
| Authentication.TLS.MaxVersion | string | 否 | 最高 TLS 版本，默认使用 Go TLS 库支持的最高版本。 |
| Authentication.TLS.InsecureSkipVerify | bool | 否 | 是否跳过服务器证书校验。请保留默认值 `false`。 |
| Authentication.Kerberos.ServiceName | string | 否 | 服务名称，例如 `kafka`。 |
| Authentication.Kerberos.UseKeyTab | bool | 否 | 是否使用 keytab，默认 `false`。启用时还需设置 `KeyTabPath`。 |
| Authentication.Kerberos.Username | string | 条件必选 | Kerberos 客户端主体的用户名。 |
| Authentication.Kerberos.Password | string | 否 | `UseKeyTab` 为 `false` 时使用的密码。 |
| Authentication.Kerberos.Realm | string | 否 | Kerberos 认证域，区分大小写。 |
| Authentication.Kerberos.ConfigPath | string | 否 | Kerberos krb5.conf |
| Authentication.Kerberos.KeyTabPath | string | 否 | keytab 文件路径。 |
| PartitionerType | string | 否 | Partitioner 类型。取值：`roundrobin`、`hash`、`random`。默认为：`random`。 |
| Compression | string | 否 | 压缩算法，支持 `none`、`snappy`、`lz4`、`gzip` 和 `zstd`。默认为 `none`。 |
| CompressionLevel | int | 否 | 压缩级别，默认 4。使用 `gzip` 时可设置 0 至 9，或用 -1 采用库的默认级别。 |
| MaxMessageBytes | int | 否 | 生产者允许的消息大小上限，单位为字节。未配置时沿用 Sarama 默认值 1048576。需与服务端限制协调。 |
| MaxOpenRequests | int | 否 | 每个连接允许的最大在途请求数，默认 `5`。 |
| MaxRetries | int | 否 | 发送失败时的重试次数，默认 3。负数按 1000 次处理。 |
| Backoff.Init | int64 | 否 | 重试的初始退避时间，默认 1000000000 纳秒（1 秒）。 |
| Backoff.Max | int64 | 否 | 重试的退避时间上限，默认 60000000000 纳秒（60 秒）。 |
| BulkMaxSize | int | 否 | 每次请求提交的事件数，默认 `2048`。 |
| BulkFlushFrequency | int64 | 否 | 批量发送前的等待时间，单位为纳秒。默认 0，不额外等待。 |
| Timeout | int64 | 否 | 网络连接、读和写的超时时间，默认 30000000000 纳秒（30 秒）。 |
| BrokerTimeout | int64 | 否 | Broker 等待请求完成的超时时间，默认 10000000000 纳秒（10 秒）。 |
| Metadata.Retry.Max | int | 否 | 刷新元数据时的最大重试次数，默认 3。 |
| Metadata.Retry.Backoff | int64 | 否 | 元数据重试间隔，默认 250000000 纳秒（250 毫秒）。 |
| Metadata.RefreshFrequency | int64 | 否 | 元数据刷新周期，默认 600000000000 纳秒（10 分钟）。 |
| Metadata.Full | bool | 否 | 默认 `false`，只维护所需主题的元数据。设为 `true` 时维护所有可用主题的元数据。 |
| HashKeys | []string | 否 | `PartitionerType: hash` 时用于计算消息键的字段。按业务字段分区时请明确指定。若未设置或没有字段匹配，将使用当前上下文的 Logstore 名，可能导致消息集中到同一分区。 |
| HashOnce | bool | 否 | 仅在 `PartitionerType: hash` 时生效。默认 `false`，逐条计算消息键。设为 `true` 后，插件实例会复用首次得到的非空键，仅适合键恒定的场景。 |
| ClientID | string | 否 | 写入 Kafka 的 Client ID，默认取值：`LogtailPlugin`（LoongCollector Go 插件模块历史命名）。 |

`Version` 指 Kafka 协议版本。插件按 [Sarama v1.43.3 的 SupportedVersions](https://github.com/IBM/sarama/blob/v1.43.3/utils.go) 校验版本号。请填写列表中的字符串，例如 `"2.1.1"`。时间参数均为整数纳秒。例如 30 秒写成 `30000000000`，使用 `30s` 会导致解码失败。

## 样例

在本机启动测试用 Kafka 服务并创建主题 `docs_events`。确认采集进程有写入权限，再加载以下配置。示例从 `/home/test-log/app.log` 每行读取一个 JSON 对象。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/app.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_kafka_v2
    Brokers: ["127.0.0.1:9092"]
    Topic: docs_events
    Timeout: 30000000000
```

目录存在后，写入一行日志。

```bash
printf '%s\n' '{"application":"orders","level":"INFO","message":"accepted"}' >> /home/test-log/app.log
```

在 `docs_events` 中消费消息，核对 `contents` 字段。输出还包括事件时间和组标签。

```json
{"contents":{"application":"orders","level":"INFO","message":"accepted"}}
```

## 进阶配置

下列片段分别替换或补充上例中 `flusher_kafka_v2` 的同名字段。请保留原有的连接配置。

### 动态 Topic

```yaml
Topic: "docs_%{content.application}"
```

示例日志的 `application` 值为 `orders`，因此目标主题为 `docs_orders`。使用 `%{content.field}` 引用已解析的日志字段，使用 `%{tag.field}` 引用标签。如果 `application` 字段缺失，格式化器会将占位符替换为字段名本身，目标主题可能变为 `docs_content.application`。发送前请过滤缺失或非法值，并限制可能生成的主题数量。

#### 动态 Topic 中使用环境变量

若同一进程中的所有日志共享环境标识，可使用[采集配置的环境变量替换](../../../configuration/collection-config.md)。在进程启动前设置 `APP_ENV=staging`，以下主题将解析为 `docs_staging`。环境变量在加载配置时展开。

```yaml
Topic: "docs_${APP_ENV:dev}"
```

若还要将环境标识写入消息，可以设置 `LOONG_ENV_TAGS=APP_ENV`，再用 `%{tag.APP_ENV}` 引用该标签。请检查 `global.AgentEnvMetaTagKey` 是否重命名或过滤了它。

### TagFieldsRename

将组标签 `__hostname__` 重命名为 `hostname`。此设置作用于输出标签。

```yaml
Convert:
  TagFieldsRename:
    __hostname__: hostname
```

### ProtocolFieldsRename

在 `custom_single` 协议下，`contents`、`tags` 和 `time` 是最外层的字段。下例将 Unix 时间戳字段名改为 `event_time`，时间单位仍为秒。

```yaml
Convert:
  ProtocolFieldsRename:
    time: event_time
```

### 指定分区分发

默认使用 `random`，也可选择 `roundrobin` 或 `hash`。下面按应用名生成消息键。

```yaml
PartitionerType: hash
HashKeys:
  - content.application
```

若需要稳定的组合键，建议先将若干字段拼成一个字段，然后仅引用该字段。

### 配置 Headers

静态消息头使用非空键和字符串值。请使用支持记录头的 Kafka 协议版本。

```yaml
Version: "2.1.1"
Headers:
  - Key: "source"
    Value: "loongcollector"
```

### 数据平铺

默认的 `custom_single` 将日志内容和标签分别保存在 `contents` 和 `tags` 中。以下配置将两者内的字段与 `time` 放到同一层，适合直接按字段检索。请提前避免字段重名。

```yaml
Convert:
  Protocol: custom_single_flatten
  Encoding: json
```

输出节选如下。

```json
{"application":"orders","level":"INFO","message":"accepted"}
```

## 安全连接配置

按服务端要求选择一种认证方式。`PlainText` 和 `SASL` 用于用户名和密码认证，`Kerberos` 使用 GSSAPI。传输加密由 `Authentication.TLS` 独立配置。不要将真实凭证提交到仓库。

## TLS 配置参考

将示例主机名和证书路径替换为部署环境的实际值。双向 TLS 需同时提供客户端证书和私钥。仅验证服务端时省略 `CertFile` 和 `KeyFile`。

```yaml
flushers:
  - Type: flusher_kafka_v2
    Brokers: ["broker.example.com:9093"]
    Topic: docs_events
    Authentication:
      TLS:
        Enabled: true
        CAFile: /etc/loongcollector/certs/ca.pem
        CertFile: /etc/loongcollector/certs/client.pem
        KeyFile: /etc/loongcollector/certs/client.key
        MinVersion: "1.2"
        InsecureSkipVerify: false
```

## Kerberos 配置参考

下例连接启用 SASL 和 TLS 的监听器。服务名称、域和账号须与 Kerberos 配置及 keytab 对应，采集进程需要能读取这些文件并访问 KDC。

```yaml
flushers:
  - Type: flusher_kafka_v2
    Brokers: ["broker.example.com:9093"]
    Topic: docs_events
    Authentication:
      TLS:
        Enabled: true
        CAFile: /etc/loongcollector/certs/ca.pem
      Kerberos:
        ServiceName: kafka
        Realm: EXAMPLE.COM
        Username: lc_writer
        UseKeyTab: true
        ConfigPath: /etc/krb5.conf
        KeyTabPath: /etc/loongcollector/lc_writer.keytab
```

使用测试主题验证认证、授权和消息消费。认证失败时核对域、主体名称、文件权限及系统时钟。
