# Loki

## Overview

`flusher_loki` converts each record to a JSON log line and sends Snappy-compressed Protobuf requests to the [Loki push API](https://grafana.com/docs/loki/latest/reference/loki-http-api/).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | As log records | As log records |

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use iLogtail v1.5.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `flusher_loki`. |
| URL | string | Yes | Full push URL, including the `/loki/api/v1/push` path. |
| TenantID | string | No | Tenant ID. Leave empty in single-tenant mode. |
| Convert | object | No | Log line conversion settings. |
| Convert.Protocol | string | No | `custom_single` (default) or `custom_single_flatten`. |
| Convert.Encoding | string | No | Use the default `json`. |
| Convert.TagFieldsRename | map[string]string | No | Map original tag names to new names. An empty value removes the tag. |
| Convert.ProtocolFieldsRename | map[string]string | No | Rename `contents`, `tags` and `time`. In flattened mode only `time` takes effect. |
| Convert.OnlyContents | bool | No | Defaults to `false`. When set to `true`, `custom_single_flatten` omits tags but still writes the timestamp. |
| MaxMessageWait | int64 | No | Maximum wait before sending a batch. Defaults to 1000000000 nanoseconds (1 second). |
| MaxMessageBytes | int | No | Batch size threshold in bytes. Must be greater than 0. Defaults to 1048576. |
| Timeout | int64 | No | Request timeout. Defaults to 10000000000 nanoseconds (10 seconds). |
| MinBackoff | int64 | No | Minimum backoff. Defaults to 500000000 nanoseconds (500 milliseconds). |
| MaxBackoff | int64 | No | Maximum backoff. Defaults to 300000000000 nanoseconds (5 minutes). |
| MaxRetries | int | No | Maximum retries. Defaults to 10. |
| DynamicLabels | []string | Required unless StaticLabels is set | List of field names to extract from log content or tags. |
| StaticLabels | map[string]string | Required unless DynamicLabels is set | Static labels applied to all log streams. |

`ClientConfig` is reserved and unused by the current delivery path. Do not rely on it for authentication or certificates. Specify durations as integer nanoseconds.

## Examples

These examples assume a local single-tenant Loki instance at `127.0.0.1:3100`. Load one configuration at a time and append the corresponding test line. Use HTTPS for remote services.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-loki-static.log
flushers:
  - Type: flusher_loki
    URL: http://127.0.0.1:3100/loki/api/v1/push
    StaticLabels:
      source: loongcollector
    MaxMessageWait: 1000000000
    Timeout: 10000000000
```

```bash
printf '%s\n' 'loki test' >> /tmp/loongcollector-loki-static.log
```

In Grafana, select the corresponding Loki data source, set the time range to include the collection time and run the following LogQL query.

```plain
{source="loongcollector"} |= "loki test"
```

## Advanced configuration

The examples use `processor_regex` to extract log time, level, application, thread, class and message. The parser stores `log_time` as text. The event timestamp remains the collection time. The following Loki log line omits tags and collection time for brevity.

```json
{
  "contents": {
    "log_time": "2026-06-01 10:19:23.684",
    "level": "ERROR",
    "application": "orders",
    "thread": "worker-1",
    "class": "com.example.Controller",
    "message": "order failed"
  }
}
```

### Dynamic labels

Use `content.application` to extract the application name from the body. The plugin removes the `content.` prefix and uses `application` as the label name. Each distinct combination of label values creates a separate stream. Choose [low-cardinality fields](https://grafana.com/docs/loki/latest/get-started/labels/cardinality/) such as application name or deployment environment. Avoid request IDs.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-loki-dynamic.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\S+ \S+) (\w+) \[([^\]]+)\] \[([^\]]+)\] (\S+) : (.*)$'
    Keys: [log_time, level, application, thread, class, message]
flushers:
  - Type: flusher_loki
    URL: http://127.0.0.1:3100/loki/api/v1/push
    StaticLabels:
      source: loongcollector
    DynamicLabels:
      - content.application
```

```bash
printf '%s\n' '2026-06-01 10:19:23.684 ERROR [orders] [worker-1] com.example.Controller : order failed' >> /tmp/loongcollector-loki-dynamic.log
```

The query `{source="loongcollector", application="orders"}` should return a log containing `order failed`.

### Renaming tags

Use `tag.` to read event group tags. The example renames `__hostname__` to `collector_host` and uses the new name for the Loki label. Use letters, digits and underscores in label names. Start the name with a letter or underscore.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-loki-rename.log
flushers:
  - Type: flusher_loki
    URL: http://127.0.0.1:3100/loki/api/v1/push
    StaticLabels:
      source: loongcollector
    DynamicLabels:
      - tag.collector_host
    Convert:
      TagFieldsRename:
        __hostname__: collector_host
```

```bash
printf '%s\n' 'loki test' >> /tmp/loongcollector-loki-rename.log
```

Run `{source="loongcollector", collector_host=~".+"}` and check the hostname in the result. If the query returns no matches, verify that the original event group includes `__hostname__`.
