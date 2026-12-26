# Kafka

## Overview

`flusher_kafka_native` uses librdkafka to serialize each event as JSON and send it asynchronously to Kafka. The current open source release registers this plugin only on Linux.

[Source code in FlusherKafka.cpp](https://github.com/alibaba/loongcollector/blob/main/core/plugin/flusher/kafka/FlusherKafka.cpp)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

The native JSON serializer supports logs, single-value and multivalue Untyped metrics, and spans. For metrics and spans, use a static `Topic` and the default `PartitionerType: random`. `HashKeys` can extract values only from log events. A dynamic topic using `%{content.field}` also requires the corresponding log field.

Check that the input preserves the metric values you need. For example, you can send multivalue metrics from `input_internal_metrics` directly. With [input_forward](../../input/native/input-forward.md), the current parser preserves values only for single-value metrics.

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.2.6 or later.

## Configuration parameters

| Parameter | Type | Required | Default | Description |
| :--- | :--- | :--- | :--- | :--- |
| `Type` | string | Yes | / | Set to `flusher_kafka_native`. |
| `Brokers` | []string | Yes | / | List of Kafka broker addresses, for example `["host1:9092", "host2:9092"]`. |
| `Topic` | string | Yes | / | Destination topic. You can derive the name dynamically from log fields and group tags. |
| `Version` | string | No | `"1.0.0"` | Kafka protocol version in `x.y.z[.n]` format. The plugin uses it to set librdkafka compatibility options. |
| `BulkFlushFrequency` | uint | No | `0` | Batch wait time in milliseconds. Maps to `linger.ms`. |
| `BulkMaxSize` | uint | No | `2048` | Maximum messages per batch. Maps to `batch.num.messages`. |
| `MaxMessageBytes` | uint | No | `1000000` | Maximum bytes per message. Maps to `message.max.bytes`. |
| `QueueBufferingMaxKbytes` | uint | No | `1048576` | Total local queue capacity in KB. Maps to `queue.buffering.max.kbytes`. |
| `QueueBufferingMaxMessages` | uint | No | `100000` | Maximum messages in the local queue. Maps to `queue.buffering.max.messages`. |
| `RequiredAcks` | int | No | `1` | Acknowledgement level. Use `0`, `1` or `-1` (all). Maps to `acks`. |
| `Timeout` | uint | No | `30000` | Request timeout in milliseconds. Maps to `request.timeout.ms`. |
| `MessageTimeoutMs` | uint | No | `300000` | Message delivery timeout including retries, in milliseconds. Maps to `message.timeout.ms`. |
| `MaxRetries` | uint | No | `3` | Retries after failure. Maps to `message.send.max.retries`. |
| `RetryBackoffMs` | uint | No | `100` | Retry backoff in milliseconds. Maps to `retry.backoff.ms`. |
| `Kafka` | map[string]string | No | / | Custom librdkafka parameters. Applied last and may override earlier settings. Specify security protocol, authentication and certificate options only once. |
| `Headers` | Array of headers | No | / | Kafka message headers as an array of static key-value pairs. Each `value` must be a string. |
| `PartitionerType` | string | No | `random` | Partitioning strategy. Choose `random` or `hash`. Defaults to `random`. With `hash`, the plugin builds a message key from `HashKeys` and uses `murmur2_random` as the underlying partitioner. |
| `HashKeys` | []string | Required for `hash` | None | Fields for generating the partition key. Applies to `LOG` events only. Each entry must start with `content.`, for example `["content.service", "content.user"]`. Required when `PartitionerType` is `hash`. |
| `Compression` | string | No | `none` | Compression codec, for example `none`, `gzip`, `snappy` or `lz4`. Maps to `compression.codec`. |
| `CompressionLevel` | int | No | `-1` | Compression level. Maps to `compression.level`. |
| `Authentication.TLS.Enabled` | bool | No | false | Enable TLS. TLS alone selects `ssl`. With SASL or Kerberos, it selects `sasl_ssl`. |
| `Authentication.TLS.CAFile` | string | No | / | CA certificate path. Maps to `ssl.ca.location`. |
| `Authentication.TLS.CertFile` | string | No | / | Client certificate path. Maps to `ssl.certificate.location`. Supply it together with `KeyFile` to avoid a configuration error. |
| `Authentication.TLS.KeyFile` | string | No | / | Client private key path. Maps to `ssl.key.location`. Supply it together with `CertFile` to avoid a configuration error. |
| `Authentication.TLS.KeyPassword` | string | No | / | Optional private key passphrase. Maps to `ssl.key.password`. |
| `Authentication.SASL.Mechanism` | string | No | / | SASL mechanism such as `PLAIN`, `SCRAM-SHA-256` or `SCRAM-SHA-512`. Maps to `sasl.mechanisms`. |
| `Authentication.SASL.Username` | string | No | / | SASL user name. Required when `Mechanism` is set. Maps to `sasl.username`. |
| `Authentication.SASL.Password` | string | No | / | SASL password. Required when `Mechanism` is set. Maps to `sasl.password`. |
| `Authentication.Kerberos.Enabled` | bool | No | false | Enable Kerberos (GSSAPI) authentication. Do not combine this with SASL PLAIN or SCRAM settings. |
| `Authentication.Kerberos.Mechanisms` | string | No | `GSSAPI` | Kerberos mechanism, usually `GSSAPI`. Maps to `sasl.mechanisms`. |
| `Authentication.Kerberos.ServiceName` | string | No | `kafka` | Kafka service name. Maps to `sasl.kerberos.service.name`. |
| `Authentication.Kerberos.Principal` | string | No | / | Kerberos principal. Required for Kerberos. |
| `Authentication.Kerberos.Keytab` | string | No | / | Kerberos keytab. Required for Kerberos. |
| `Authentication.Kerberos.KinitCmd` | string | No | / | Custom `kinit` command. Usually unnecessary.|

## Examples

Create `test-topic` on the local Kafka broker and check that the collector can write to it. Create an empty `native.log` file in the collector's working directory, then load the following configuration.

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

After loading the configuration, append one log line in the same directory. Consume messages from `test-topic` and verify the `message` field and both message headers.

```bash
printf '%s\n' '{"service":"payments","user":"guest","message":"accepted"}' >> ./native.log
```

## Dynamic topics

`Topic` supports dynamic formatting to route messages to topics by event content or group tag. Use the following placeholders.

- `%{content.key}` reads a log content field. Applies to `LOG` events only.
- `%{tag.key}` reads a group tag from `GroupTags`.
- `${ENV_NAME}` expands a collector process environment variable at configuration load time. Use `%{tag.env}` to read the group tag named `env`.

Replace the `flushers` section of the previous example with the following snippet and keep the JSON parser. The sample log goes to `app-payments`. Create the destination topic first.

```yaml
flushers:
  - Type: flusher_kafka_native
    Brokers: ["127.0.0.1:9092"]
    Topic: "app-%{content.service}"
    Version: "3.6.0"
```

If the input already supplies an `env` group tag, combine the tag and log fields for routing.

```yaml
flushers:
  - Type: flusher_kafka_native
    Brokers: ["127.0.0.1:9092"]
    Topic: "%{tag.env}-%{content.service}"
    Version: "3.6.0"
```

If formatting fails, for example because a field is missing, the plugin logs an error and falls back to the literal `Topic` template. This can cause delivery failures if the template contains invalid Kafka topic characters. Make sure each event includes all required fields.

## Partitioning strategy

Enable `hash` partitioning to send logs with the same business key to the same partition.

- `PartitionerType: "hash"` enables hash partitioning and maps to `partitioner=murmur2_random` in librdkafka. It is compatible with the default Java client partitioner. Null keys are assigned randomly.
- `HashKeys` extracts nonempty log fields in configuration order and joins them with `###` to form the message key. For the sample log, the key is `payments###guest`. If every field is empty, the plugin cannot pin messages to a partition by business key.

```yaml
flushers:
  - Type: flusher_kafka_native
    Brokers: ["127.0.0.1:9092"]
    Topic: "hash-topic"
    Version: "2.8.0"
    PartitionerType: "hash"
    HashKeys: ["content.service", "content.user"]
```

## TLS settings

The plugin supports TLS connections to Kafka clusters.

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

## SASL example

Enable TLS when using `PLAIN`. Supply `KAFKA_USERNAME` and `KAFKA_PASSWORD` to the collector process and update the certificate paths for your environment.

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

## Kerberos example

When SASL or Kerberos is configured without TLS, librdkafka uses `sasl_plaintext`. Enable TLS, verify that the listener, CA certificate and identity settings match, and restrict read access to the keytab.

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
        # Set KinitCmd only for a custom ticket refresh command
```

## Headers

Each header must use lowercase `key` and `value` fields. The plugin sends the same string values with every message. The following snippet replaces the output section of the basic example.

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

## Compression

The librdkafka version in your build validates `Compression` and `CompressionLevel`. Set `CompressionLevel: -1` to use the library default. Confirm that the client and broker support the selected codec and check the initialization log. This example uses LZ4.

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
