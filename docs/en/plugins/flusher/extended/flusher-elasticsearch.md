# Elasticsearch

## Overview

`flusher_elasticsearch` uses the Elasticsearch 8 client to write documents in batches through the [Bulk API](https://www.elastic.co/docs/api/doc/elasticsearch/operation/operation-bulk). Create the destination index and grant write access first, or grant the collector account permission to create matching indexes automatically.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | As log records | As log records |

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use iLogtail v2.0.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `flusher_elasticsearch`. |
| Addresses | []string | Yes | Nonempty list of node URLs including scheme, host and port. |
| Index | string | Yes | Target index name or dynamic index expression. |
| Convert | object | No | Conversion settings for each document. |
| Convert.Protocol | string | No | `custom_single` (default) or `custom_single_flatten`. |
| Convert.Encoding | string | No | Use the default `json`. |
| Convert.TagFieldsRename | map[string]string | No | Map original tag names to new names. An empty value removes the tag. |
| Convert.ProtocolFieldsRename | map[string]string | No | Rename `contents`, `tags` and `time`. In flattened mode only `time` takes effect. |
| Authentication | object | Yes | Connection credentials and TLS settings. |
| Authentication.PlainText.Username | string | Yes | Nonempty user name. |
| Authentication.PlainText.Password | string | Yes | Nonempty password. Supply it through an environment variable. |
| Authentication.TLS.Enabled | bool | No | Loads custom TLS settings. Defaults to `false`. Use `https://` URLs when enabled. |
| Authentication.TLS.CAFile | string | No | Path to the CA certificate file used to verify the server. |
| Authentication.TLS.CertFile | string | No | Path to the client certificate. Supply it together with `KeyFile`. |
| Authentication.TLS.KeyFile | string | No | Path to the client private key. |
| Authentication.TLS.InsecureSkipVerify | bool | No | Skips server certificate verification. Keep the default `false`. |
| Authentication.TLS.MinVersion | string | No | Minimum TLS version. Defaults to `"1.2"`. |
| Authentication.TLS.MaxVersion | string | No | Maximum TLS version. Defaults to the value chosen by Go's `crypto/tls`. Accepted version strings are `"1.0"`, `"1.1"`, `"1.2"` and `"1.3"`. |
| HTTPConfig.MaxIdleConnsPerHost | int | No | Maximum number of idle connections per host. Defaults to the Go HTTP client setting. |
| HTTPConfig.ResponseHeaderTimeout | string | No | Maximum wait for response headers. No limit by default. Accepts only `Nanosecond`, `Microsecond`, `Millisecond`, `Second`, `Minute` or `Hour`. Each value represents exactly one unit of that duration. |

## Formatting dynamic Elasticsearch index names

Combine the following expressions in `Index`. Restrict fields used in index names to a small set of validated lowercase values to avoid invalid names or excessive index creation.

* `%{content.application}` reads the `application` field from the log body.
* `%{tag.env}` reads the `env` tag. When a field is missing, the formatter may insert a literal key such as `content.application` or `tag.env` into the index name.
* `${APP_ENV}` expands to the process environment variable at configuration load time.
* `%{+yyyy.MM.dd}` formats a daily date. The flusher uses the local send time for the entire batch. Backfilled logs also go to the index for the day they are sent.

The [flusher](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/elasticsearch/flusher_elasticsearch.go) passes the extracted fields, index template and current Unix timestamp in seconds to [FormatIndex](https://github.com/alibaba/loongcollector/blob/main/pkg/fmtstr/format_index.go).

```go
func FormatIndex(targetValues map[string]string, indexPattern string, indexTimestamp uint32) (*string, error)
```

## Examples

Load the following examples separately. They assume a local test-only HTTP service at `127.0.0.1:9200`. Set `ES_USERNAME` and `ES_PASSWORD` in the LoongCollector process environment before startup. Use HTTPS with server certificate verification for remote connections. Run the corresponding append command after loading each configuration.

### Fixed index

Send JSON logs to the fixed index `orders-logs`.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-es-fixed.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_elasticsearch
    Addresses:
      - http://127.0.0.1:9200
    Index: "orders-logs"
    Authentication:
      PlainText:
        Username: "${ES_USERNAME}"
        Password: "${ES_PASSWORD}"
    HTTPConfig:
      MaxIdleConnsPerHost: 10
      ResponseHeaderTimeout: Minute
```

```bash
printf '%s\n' '{"application":"orders","level":"info","message":"order accepted"}' >> /tmp/loongcollector-es-fixed.log
```

### Dynamic index

If the collector sends this log on June 1, 2026 in local time, it writes to `logs-orders-2026.06.01`.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-es-dynamic.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_elasticsearch
    Addresses:
      - http://127.0.0.1:9200
    Index: "logs-%{content.application}-%{+yyyy.MM.dd}"
    Authentication:
      PlainText:
        Username: "${ES_USERNAME}"
        Password: "${ES_PASSWORD}"
```

```bash
printf '%s\n' '{"application":"orders","level":"info","message":"order accepted"}' >> /tmp/loongcollector-es-dynamic.log
```

### Flattened documents

Flattened mode writes content fields, tags and time to the same object in that order. Later fields overwrite earlier fields with the same name. Rename the time field with `Convert.ProtocolFieldsRename` to avoid conflicts.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-es-flat.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_elasticsearch
    Addresses:
      - http://127.0.0.1:9200
    Index: "orders-flat"
    Authentication:
      PlainText:
        Username: "${ES_USERNAME}"
        Password: "${ES_PASSWORD}"
    Convert:
      Protocol: custom_single_flatten
      Encoding: json
      ProtocolFieldsRename:
        time: collected_at
```

```bash
printf '%s\n' '{"application":"orders","level":"info","message":"order accepted"}' >> /tmp/loongcollector-es-flat.log
```

The following document illustrates the fixed index example. It includes a subset of tags and a sample timestamp.

```json
{
  "contents": {"application": "orders", "level": "info", "message": "order accepted"},
  "tags": {"__hostname__": "demo-host"},
  "time": 1780272000
}
```

The corresponding flattened document looks like this.

```json
{
  "application": "orders",
  "level": "info",
  "message": "order accepted",
  "__hostname__": "demo-host",
  "collected_at": 1780272000
}
```

Verify the document count in the target index. Query `contents.message` for the first two examples and `message` for the flattened example. Individual writes in a Bulk request can fail even if the server returns HTTP 200. The current plugin checks the HTTP error status but does not inspect individual `items` in the response.
