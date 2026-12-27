# Pulsar

## Overview

`flusher_pulsar` converts events to messages and sends them to Apache Pulsar.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | As log records | As log records |

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use iLogtail v1.6.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
|---------------------------------------|----------|------|------------------------------------------------------------------------------------------------------------|
| Type | string | Yes | Set to `flusher_pulsar`. |
| URL | string | Yes | Pulsar service URL, for example `pulsar://127.0.0.1:6650`. |
| Topic | string | Yes | Destination topic. Supports dynamic names such as `docs_%{content.application}`. |
| Name | string | No | Producer name. Leave empty to let Pulsar assign it. |
| Convert | object | No | Data conversion protocol and encoding. |
| Convert.Protocol | string | No | Supports `custom_single` (default) and `custom_single_flatten`. |
| Convert.Encoding | string | No | Use the default encoding `json`. |
| Convert.TagFieldsRename | map[string]string | No | Map group tag names to output names, for example `__hostname__: hostname`. |
| Convert.ProtocolFieldsRename | map[string]string | No | Rename the `contents`, `tags` and `time` fields in `custom_single`, for example `time: event_time`. |
| EnableTLS | bool | No | Defaults to `false`. This field controls whether to accept untrusted certificates. Keep the default. |
| TLSTrustCertsFilePath | string | No | Path to a trusted CA certificate file. Set this for a private CA. |
| Authentication | object | No | Authentication settings. Choose one method supported by the server. |
| Authentication.TLS.CertFile | string | Conditional | Path to the client certificate for TLS client authentication. |
| Authentication.TLS.KeyFile | string | Conditional | Path to the private key matching the client certificate. |
| Authentication.Token.Token | string | Conditional | Token for token authentication. Supply it through the runtime environment. |
| Authentication.Athenz.ProviderDomain | string | No | Domain of the Athenz service provider. |
| Authentication.Athenz.TenantDomain | string | No | Tenant domain. |
| Authentication.Athenz.TenantService | string | No | Tenant service name. |
| Authentication.Athenz.PrivateKey | string | No | Path to the tenant's private key file. |
| Authentication.Athenz.KeyID | string | No | Tenant private key identifier. |
| Authentication.Athenz.PrincipalHeader | string | No | Name of the HTTP header carrying the principal token in Athenz authentication requests. Maps to the client's `principalHeader`. |
| Authentication.Athenz.ZtsURL | string | No | URL of the Athenz token service (ZTS). |
| Authentication.OAuth2.Enabled | bool | No | Set to `true` to validate the issuer and credential path during initialization. To disable OAuth2, remove the entire `OAuth2` block. |
| Authentication.OAuth2.IssuerURL | string | Conditional | Authentication provider URL. Required when `OAuth2.Enabled` is true. |
| Authentication.OAuth2.PrivateKey | string | Conditional | URL of the JSON credentials file. Required when `OAuth2.Enabled` is true. |
| Authentication.OAuth2.Audience | string | No | OAuth 2.0 resource server identifier for the Pulsar cluster. |
| Authentication.OAuth2.Scope | string | No | Access scope. |
| CompressionType | string | No | Compression algorithm. Choose `NONE` (default), `LZ4`, `ZLIB` or `ZSTD`. |
| DisableBlockIfQueueFull | bool | No | Defaults to `false`, which waits when the producer queue fills. Set to `true` to return an error when full. |
| SendTimeout | int64 | No | Timeout for delivery acknowledgement. If no positive value is specified, the client default is 30000000000 nanoseconds (30 seconds). |
| OperationTimeout | int64 | No | Timeout for operations such as creating a producer. Defaults to 30000000000 nanoseconds (30 seconds). |
| ConnectionTimeout | int64 | No | TCP connection timeout. Defaults to 5000000000 nanoseconds (5 seconds). |
| MaxConnectionsPerBroker | int | No | Maximum connections per broker. Defaults to 1. |
| MaxReconnectToBroker | uint | No | Maximum reconnection attempts per broker. Unlimited by default. |
| HashingScheme | string | No | Defaults to `JavaStringHash`. In the current version the string used to match `Murmur3_32Hash` has a trailing space. Keep the default. |
| BatchingMaxPublishDelay | int64 | No | Maximum wait before sending a batch. If no positive value is specified, the client default is 10000000 nanoseconds (10 milliseconds). |
| BatchingMaxMessages | uint | No | Maximum messages per batch. The client default is 1000. |
| MaxCacheProducers | int | No | Maximum number of cached producers for dynamic topics. Defaults to 8. |
| PartitionKeys | []string | No | Fields used to derive the message partition key. |
| ClientID | string | No | Reserved. The plugin currently does not pass this field to the Pulsar client. To set the producer name, use `Name`. |

Set durations in integer nanoseconds. For example, use `30000000000` for 30 seconds. See the [Pulsar Go client implementation](https://github.com/apache/pulsar-client-go/blob/v0.12.1/pulsar/producer_impl.go) for batching and timeout defaults.

## Examples

Start a local Pulsar test service and create the `docs_events` topic. Check that the collector can write to it, then load the configuration below. The example reads one JSON object per line from `/home/test-log/app.log`.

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
  - Type: flusher_pulsar
    URL: pulsar://127.0.0.1:6650
    Topic: docs_events
    SendTimeout: 30000000000
    ConnectionTimeout: 5000000000
    OperationTimeout: 30000000000
    BatchingMaxPublishDelay: 10000000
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

Use the following snippets to replace or add the corresponding fields in `flusher_pulsar` in the previous example. Keep the existing connection settings.

### Dynamic topics

```yaml
Topic: "docs_%{content.application}"
```

The sample log sets `application` to `orders`, so the destination topic is `docs_orders`. Use `%{content.field}` for a parsed log field and `%{tag.field}` for a tag. If `application` is missing, the formatter substitutes the literal field name and the topic may become `docs_content.application`. Filter out missing or invalid values before delivery and limit the number of possible topics. You can also use `${APP_ENV:dev}` to read a process environment variable when the configuration loads.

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

Use the parsed application name as the message partition key. Verify the result on a partitioned topic.

```yaml
PartitionKeys:
  - content.application
```

For a stable composite key, combine the fields into one field first and reference only that field.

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

Use a `pulsar+ssl://` URL for TLS. The [plugin](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/pulsar/flusher_pulsar.go) maps `EnableTLS` to the client's `TLSAllowInsecureConnection`, so setting it to `true` relaxes certificate checks. Keep it `false` and supply a trusted CA certificate. The plugin does not expose a separate hostname verification switch. Review the [client TLS options](https://github.com/apache/pulsar-client-go/blob/v0.12.1/pulsar/client.go) before deployment.

Configure one authentication method at a time. If multiple blocks are present, the plugin selects the first in this order, `TLS`, `Token`, `OAuth2`, then `Athenz`. For token authentication, put the server-issued token in `Authentication.Token.Token`. Protect configuration files, credential files and runtime logs.

The examples below are `flushers` snippets. Replace the sample domains, topics, accounts and file paths. Check connectivity, permissions and received messages in the target environment.

## OAuth2 example

Configure the authorization server and credentials file for the client credentials flow. Set `PrivateKey` to the JSON credentials file from the authentication provider. Set `Audience` and `Scope` according to the authorization server's requirements.

```yaml
flushers:
  - Type: flusher_pulsar
    URL: pulsar+ssl://broker.example.com:6651
    Topic: docs_events
    TLSTrustCertsFilePath: /etc/loongcollector/certs/ca.pem
    Authentication:
      OAuth2:
        Enabled: true
        IssuerURL: https://auth.example.com
        PrivateKey: file:///etc/loongcollector/oauth/credentials.json
        Audience: https://broker.example.com
```

## TLS example

If the server requires client certificate authentication, supply both a certificate and its private key. The certificate must match the authorized client identity.

```yaml
flushers:
  - Type: flusher_pulsar
    URL: pulsar+ssl://broker.example.com:6651
    Topic: docs_events
    TLSTrustCertsFilePath: /etc/loongcollector/certs/ca.pem
    Authentication:
      TLS:
        CertFile: /etc/loongcollector/certs/client.pem
        KeyFile: /etc/loongcollector/certs/client.key
```

## Athenz example

Use a registered tenant service identity and its private key. Set `ZtsURL` to a reachable ZTS service. `KeyID` must match the registered public key ID.

```yaml
flushers:
  - Type: flusher_pulsar
    URL: pulsar+ssl://broker.example.com:6651
    Topic: docs_events
    TLSTrustCertsFilePath: /etc/loongcollector/certs/ca.pem
    Authentication:
      Athenz:
        ProviderDomain: pulsar
        TenantDomain: demo
        TenantService: lc_writer
        PrivateKey: file:///etc/loongcollector/certs/athenz.pem
        KeyID: "0"
        ZtsURL: https://zts.example.com:4443/zts/v1
```
