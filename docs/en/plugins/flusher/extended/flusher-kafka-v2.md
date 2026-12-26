# Kafka

## Overview

`flusher_kafka_v2` writes events to Kafka using a Go client. For the native plugin's parameters and time units, see [Kafka (C++)](../native/flusher-kafka.md).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | As log records | As log records |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use iLogtail v1.6.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
|---------------------------------------|----------|------|------------------------------------------------------------------------------------------------------------|
| Type | string | Yes | Set to `flusher_kafka_v2`. |
| Brokers | []string | Yes | List of broker addresses in `host:port` format. |
| RequiredACKs | int | No | Producer acknowledgement level. `0` does not wait for acknowledgement, `1` waits for the partition leader and `-1` waits for all in-sync replicas. Defaults to `1`. |
| KeepAlive | int64 | No | TCP keepalive interval in nanoseconds. Defaults to 0. Set to `30000000000` for 30 seconds. |
| ChanBufferSize | int | No | Buffer size for internal Sarama channels. Defaults to 256. |
| Topic | string | Yes | Destination topic. Supports dynamic names such as `docs_%{content.application}`. |
| Version | string | No | Kafka protocol version. Defaults to `"1.0.0"`. Use a version string supported by the client. |
| Headers | []object | No | Kafka message headers. See the examples below. |
| Convert | object | No | Data conversion protocol and encoding. |
| Convert.Protocol | string | No | Supports `custom_single` (default) and `custom_single_flatten`. |
| Convert.Encoding | string | No | Use the default encoding `json`. |
| Convert.TagFieldsRename | map[string]string | No | Map group tag names to output names, for example `__hostname__: hostname`. |
| Convert.ProtocolFieldsRename | map[string]string | No | Rename the `contents`, `tags` and `time` fields in `custom_single`, for example `time: event_time`. |
| Authentication | Struct | No | Authentication and encryption settings for Kafka connections. Choose SASL, TLS or Kerberos to match the server. |
| Authentication.PlainText.Username | string | No | User name for password authentication. |
| Authentication.PlainText.Password | string | No | Password for the user. Supply it through the runtime environment. |
| Authentication.SASL.Username | string | No | SASL user name. |
| Authentication.SASL.Password | string | No | SASL password. |
| Authentication.SASL.SaslMechanism | string | No | SASL mechanism. Supports `PLAIN`, `SCRAM-SHA-256` and `SCRAM-SHA-512`. |
| Authentication.TLS.Enabled | bool | No | Whether to enable TLS. Verify the server certificate when TLS is enabled. |
| Authentication.TLS.CAFile | string | No | Path to the trusted CA certificate file. |
| Authentication.TLS.CertFile | string | No | Path to the client certificate for mutual authentication. |
| Authentication.TLS.KeyFile | string | No | Path to the client private key for mutual authentication. |
| Authentication.TLS.MinVersion | string | No | Minimum TLS version. Defaults to `"1.2"`. |
| Authentication.TLS.MaxVersion | string | No | Maximum TLS version. Defaults to the highest version supported by the Go TLS library. |
| Authentication.TLS.InsecureSkipVerify | bool | No | Whether to skip server certificate verification. Keep the default `false`. |
| Authentication.Kerberos.ServiceName | string | No | Service name, for example `kafka`. |
| Authentication.Kerberos.UseKeyTab | bool | No | Whether to use a keytab. Set `KeyTabPath` when enabled. Defaults to `false`. |
| Authentication.Kerberos.Username | string | Conditional | User name of the Kerberos client principal. |
| Authentication.Kerberos.Password | string | No | Password required when `UseKeyTab` is `false`. |
| Authentication.Kerberos.Realm | string | No | Kerberos realm. Case-sensitive. |
| Authentication.Kerberos.ConfigPath | string | No | Kerberos krb5.conf |
| Authentication.Kerberos.KeyTabPath | string | No | Path to the keytab file. |
| PartitionerType | string | No | Partitioning strategy. Choose `roundrobin`, `hash` or `random`. Defaults to `random`. |
| Compression | string | No | Compression algorithm. Supports `none`, `snappy`, `lz4`, `gzip` and `zstd`. Defaults to `none`. |
| CompressionLevel | int | No | Compression level. Defaults to 4. For `gzip`, use 0 through 9 or -1 to use the library default. |
| MaxMessageBytes | int | No | Producer message size limit in bytes. Defaults to Sarama's 1048576. Check that it is compatible with the broker limit. |
| MaxOpenRequests | int | No | Maximum number of in-flight requests per connection. Defaults to `5`. |
| MaxRetries | int | No | Retries after delivery failure. Defaults to 3. A negative value means 1000 retries. |
| Backoff.Init | int64 | No | Initial retry backoff. Defaults to 1000000000 nanoseconds (1 second). |
| Backoff.Max | int64 | No | Maximum retry backoff. Defaults to 60000000000 nanoseconds (60 seconds). |
| BulkMaxSize | int | No | Events submitted per request. Defaults to `2048`. |
| BulkFlushFrequency | int64 | No | Wait before sending a batch, in nanoseconds. Defaults to 0 (no additional wait). |
| Timeout | int64 | No | Network connection, read and write timeout. Defaults to 30000000000 nanoseconds (30 seconds). |
| BrokerTimeout | int64 | No | Timeout for the broker to complete a request. Defaults to 10000000000 nanoseconds (10 seconds). |
| Metadata.Retry.Max | int | No | Maximum retries when refreshing metadata. Defaults to 3. |
| Metadata.Retry.Backoff | int64 | No | Retry interval for metadata requests. Defaults to 250000000 nanoseconds (250 milliseconds). |
| Metadata.RefreshFrequency | int64 | No | Metadata refresh interval. Defaults to 600000000000 nanoseconds (10 minutes). |
| Metadata.Full | bool | No | Defaults to `false`, which keeps metadata for required topics only. Set to `true` to maintain metadata for all available topics. |
| HashKeys | []string | No | Fields used to compute the message key with `PartitionerType: hash`. Set these explicitly to partition by application fields. If unset or no fields match, the plugin uses the current Logstore name. This can send all messages to the same partition. |
| HashOnce | bool | No | Applies only to `PartitionerType: hash`. Defaults to `false`, which computes a key for each message. When set to `true`, the plugin instance reuses the first nonempty key. Use this only when the key is constant. |
| ClientID | string | No | Kafka client ID. Defaults to `LogtailPlugin`, a legacy name for the LoongCollector Go plugin module. |

`Version` specifies the Kafka protocol version. The plugin validates it against [SupportedVersions in Sarama v1.43.3](https://github.com/IBM/sarama/blob/v1.43.3/utils.go). Use a listed version string such as `"2.1.1"`. Specify durations as integer nanoseconds. For example, use `30000000000` for 30 seconds. A value of `30s` causes a decoding error.

## Examples

Start a local Kafka test broker and create the `docs_events` topic. Check that the collector can write to it, then load the configuration below. The example reads one JSON object per line from `/home/test-log/app.log`.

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

Once the directory exists, append one log line.

```bash
printf '%s\n' '{"application":"orders","level":"INFO","message":"accepted"}' >> /home/test-log/app.log
```

Consume messages from `docs_events` and check the `contents` field. The output also includes the event timestamp and group tags.

```json
{"contents":{"application":"orders","level":"INFO","message":"accepted"}}
```

## Advanced configuration

Use the following snippets to replace or add the corresponding fields in `flusher_kafka_v2` in the previous example. Keep the existing connection settings.

### Dynamic topics

```yaml
Topic: "docs_%{content.application}"
```

The sample log sets `application` to `orders`, so the destination topic is `docs_orders`. Use `%{content.field}` for a parsed log field and `%{tag.field}` for a tag. If `application` is missing, the formatter substitutes the literal field name and the topic may become `docs_content.application`. Filter out missing or invalid values before delivery and limit the number of possible topics.

#### Environment variables in dynamic topics

If all logs from a process share the same environment identifier, use [environment variable substitution in collection configurations](../../../configuration/collection-config.md). Set `APP_ENV=staging` before starting the process. The topic below resolves to `docs_staging`. Expansion occurs when the configuration loads.

```yaml
Topic: "docs_${APP_ENV:dev}"
```

To also include the environment identifier in messages, set `LOONG_ENV_TAGS=APP_ENV` and reference the tag with `%{tag.APP_ENV}`. Check whether `global.AgentEnvMetaTagKey` renames or filters it.

### TagFieldsRename

Rename the `__hostname__` group tag to `hostname`. This setting affects output tags.

```yaml
Convert:
  TagFieldsRename:
    __hostname__: hostname
```

### ProtocolFieldsRename

With `custom_single`, the top-level fields are `contents`, `tags` and `time`. The example renames the Unix timestamp field to `event_time`. The unit remains seconds.

```yaml
Convert:
  ProtocolFieldsRename:
    time: event_time
```

### Partition selection

The default is `random`. You can also choose `roundrobin` or `hash`. The following example builds the message key from the application name.

```yaml
PartitionerType: hash
HashKeys:
  - content.application
```

For a stable composite key, combine the fields into one field first and reference only that field.

### Message headers

Static headers use nonempty keys and string values. Choose a Kafka protocol version that supports record headers.

```yaml
Version: "2.1.1"
Headers:
  - Key: "source"
    Value: "loongcollector"
```

### Flattening data

The default `custom_single` protocol stores log fields in `contents` and tags in `tags`. This configuration puts both sets of fields at the same level as `time` for direct field searches. Avoid conflicting field names.

```yaml
Convert:
  Protocol: custom_single_flatten
  Encoding: json
```

The following excerpt shows the output.

```json
{"application":"orders","level":"INFO","message":"accepted"}
```

## Secure connections

Choose the authentication method required by the broker. `PlainText` and `SASL` use a user name and password. `Kerberos` uses GSSAPI. Configure transport encryption separately with `Authentication.TLS`. Keep real credentials out of the repository.

## TLS example

Replace the hostnames and certificate paths with the values for your deployment. Mutual TLS requires both a client certificate and a private key. For server verification only, omit `CertFile` and `KeyFile`.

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

## Kerberos example

This example connects to a listener with SASL and TLS enabled. The service name, realm and account must match the Kerberos configuration and keytab. The collector process needs read access to the files and network access to the KDC.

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

Use a test topic to verify authentication, authorization and message consumption. If authentication fails, check the realm, principal, file permissions and system clock.
