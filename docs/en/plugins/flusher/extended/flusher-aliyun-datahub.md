# DataHub

## Overview

The `flusher_aliyun_datahub` flusher sends collected data to Alibaba Cloud DataHub. It supports Tuple and Blob topics.

[Source code in flusher_datahub.go](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/datahub/flusher_datahub.go)

This configuration uses the Go event pipeline. See [Collection configuration](../../../configuration/collection-config.md) for the pipeline structure.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | As log records | As log records |

The plugin writes log content fields directly. It converts metrics and spans into structured fields first. A multivalue metric can produce multiple records. For a Tuple topic, define a schema that matches these fields.

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.4.4 or later.

## Configuration parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| Type | string | Yes | None | Set to `flusher_aliyun_datahub`. |
| Endpoint | string | Yes | None | DataHub endpoint, including the `http://` or `https://` scheme. |
| AccessKeyID | string | Yes | None | AccessKey ID for the target project. For STS, use the temporary AccessKey ID. |
| AccessKeySecret | string | Yes | None | AccessKey secret paired with `AccessKeyID`. |
| SecurityToken | string | No | Empty | Supply this token for temporary STS credentials. Leave it empty for AccessKey authentication. |
| ProjectName | string | Yes | None | Name of the target DataHub project. |
| TopicName | string | Yes | None | Name of the target DataHub topic. |

## Usage

Create the project and topic first. Verify that the collector can reach the DataHub endpoint. The plugin reads the topic type and schema, then uses `PutRecordsByShard` to write groups of records in batches to shards in the ACTIVE state.

The plugin reads credentials at initialization and does not renew them automatically. With STS, update both the temporary AccessKey pair and the security token before they expire. If you pass credentials through environment variables, restart the process with the updated environment. Changing variables in the original shell does not affect a running collector.

**Debug logs at initialization may contain the full AccessKey secret and security token.** Disable debug logging when using real credentials. Runtime logs may contain the expanded configuration even when credentials come from environment variables. Restrict access to configuration files and logs and redact secrets before sharing them.

### Tuple Topic

The plugin matches event content fields to the topic schema by name and converts values to the declared types. Log field values must be strings or byte sequences. Unknown fields, conversion failures and unsupported destination types cause errors.

An empty string counts as a null value. If the destination field allows NULL, the plugin leaves it unset. Otherwise it returns an error. The plugin does not automatically add group tags, host information or the log timestamp to the content fields.

### Blob Topic

* If `content` is the only field, the plugin writes its value directly to the Blob.
* If there are other fields, the plugin encodes the content fields as a JSON object with string values.
* The plugin returns an error if there are no content fields.

## Examples

Replace `Endpoint` and the project and topic names with your own values. Set `DATAHUB_ACCESS_KEY_ID` and `DATAHUB_ACCESS_KEY_SECRET` before starting LoongCollector. For STS, add `SecurityToken: "${DATAHUB_SECURITY_TOKEN}"` to the same flusher and set the corresponding environment variable.

### Write to a Blob topic

Collect `*.log` files under `/home/test-log/` and write each raw line to the existing Blob topic `topic_blob`.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
flushers:
  - Type: flusher_aliyun_datahub
    AccessKeyID: "${DATAHUB_ACCESS_KEY_ID}"
    AccessKeySecret: "${DATAHUB_ACCESS_KEY_SECRET}"
    Endpoint: https://datahub.example.com
    ProjectName: project_sample
    TopicName: topic_blob
```

### Write to a Tuple topic

The schema for the target topic `topic_tuple` contains two STRING fields, `level` and `message`.

* Input

```json
{"level":"INFO","message":"hello DataHub"}
```

* Collection configuration

Parse the JSON to extract content fields and remove the original `content` field so the output matches the topic schema.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
    KeepingSourceWhenParseSucceed: false
flushers:
  - Type: flusher_aliyun_datahub
    AccessKeyID: "${DATAHUB_ACCESS_KEY_ID}"
    AccessKeySecret: "${DATAHUB_ACCESS_KEY_SECRET}"
    Endpoint: https://datahub.example.com
    ProjectName: project_sample
    TopicName: topic_tuple
```
