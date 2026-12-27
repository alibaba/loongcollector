# Doris

## Overview

`flusher_doris` writes processed events to Apache Doris through Stream Load. It supports concurrent delivery, Group Commit and progress reporting.

[Source code in flusher_doris.go](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/doris/flusher_doris.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | As log records | As log records |

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.2.6 or later.
* **Apache Doris** v2.0 or later

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `flusher_doris`. |
| Addresses | []string | Yes | Doris frontend (FE) endpoints in `http://host:port` format. Specify at least one. The collector must also be able to reach the backend (BE) addresses that the FE redirects to. |
| Database | string | Yes | Name of an existing database. Set this at the top level of the plugin. `Authentication.PlainText.Database` has no effect. |
| Table | string | Yes | Name of an existing table. |
| Authentication | object | Yes | Connection authentication settings. |
| Authentication.PlainText | object | Yes | HTTP Basic authentication settings. |
| Authentication.PlainText.Username | string | Yes | Nonempty user name. Use a dedicated account with write access only to the target table. |
| Authentication.PlainText.Password | string | No | Account password. Defaults to an empty string. Supply a nonempty password through an environment variable. |
| Convert | object | No | Event conversion settings. By default, each event becomes one JSON object. |
| Convert.Protocol | string | No | Defaults to `custom_single`. To flatten log contents and tags into top-level fields, use `custom_single_flatten`. Adjust the table schema and avoid duplicate names. |
| Convert.Encoding | string | No | Use the default `json` to match the line-delimited JSON format used by Stream Load. |
| Convert.TagFieldsRename | map[string]string | No | Map group tag names. |
| Convert.ProtocolFieldsRename | map[string]string | No | Rename the `contents`, `tags` and `time` fields in `custom_single`. |
| LoadProperties | map[string]string | No | Additional Stream Load request headers such as `strict_mode`, `max_filter_ratio` and `timeout`. Use string values. |
| LogProgressInterval | int | No | Progress log interval in seconds. Defaults to `10`. Set to `0` to disable progress logs. |
| GroupCommit | string | No | Use `off` (default, disabled), `sync` (wait for group commit) or `async` (data may still be invisible when the response arrives). Check that the Doris version and table support the selected mode. |
| Concurrency | int | No | Number of delivery workers. Defaults to `1` for synchronous delivery. With values greater than `1`, the plugin queues tasks for multiple workers to process concurrently. |
| QueueCapacity | int | No | Maximum queued tasks in concurrent mode. Defaults to `1024`. A full queue blocks the caller. Each task can contain multiple event groups. |

**Connection limitations**. The [Doris Go SDK](https://github.com/apache/doris/blob/ff9100777811/sdk/go-doris-sdk/pkg/load/loader/request_builder.go) used in this version extracts the host and port and builds the initial write request over HTTP. Even an address starting with `https://` does not guarantee encryption of credentials and data. The plugin does not apply `Authentication.TLS` when creating this client. Run the examples only in an isolated local test environment with a temporary account and synthetic data. Restrict access to configuration files and logs.

**Delivery results**. In concurrent mode the plugin can return as soon as it queues a task. Later write failures trigger alarms. Blocking on a full queue does not guarantee lossless delivery. `GroupCommit` controls commits on the Doris side independently of the plugin's `Concurrency`. Choose settings based on acceptable latency, memory use and failure handling requirements. Verify the row count in the target table.

## Examples

### Basic configuration

Use an account with table creation privileges to prepare the test table in an isolated environment. The single-replica setting below is for single-node tests only. The default protocol writes the Unix timestamp in seconds to `time`, log fields to `contents` and group tags to `tags`.

```sql
CREATE DATABASE example_db;
CREATE TABLE example_db.example_table (
  `time` BIGINT,
  contents JSON,
  tags JSON
) ENGINE=OLAP
DUPLICATE KEY(`time`)
DISTRIBUTED BY HASH(`time`) BUCKETS 1
PROPERTIES ("replication_num" = "1");
```

Create an `lc_writer` account with write access to the table. Set `DORIS_PASSWORD` for the collector process before startup. Create `/home/test-log/app.log` and give the collector read access. Load only one of the following four configurations at a time.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/app.log
flushers:
  - Type: flusher_doris
    Addresses:
      - http://127.0.0.1:8030
    Database: example_db
    Table: example_table
    Authentication:
      PlainText:
        Username: lc_writer
        Password: "${DORIS_PASSWORD}"
```

After loading each configuration, append a record with a unique marker.

```bash
printf '%s\n' 'doris-docs-check' >> /home/test-log/app.log
```

Wait for collection and commit, then query recent records. Check that `content` in `contents` matches the input.

```sql
SELECT `time`, contents, tags
FROM example_db.example_table
ORDER BY `time` DESC LIMIT 10;
```

### Batching with an aggregator

Use `aggregator_base` to group multiple events for delivery. The configured counts are upper limits. The plugin can send smaller batches at the flush interval.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/app.log
aggregators:
  - Type: aggregator_base
    MaxLogCount: 1000
    MaxLogGroupCount: 4
flushers:
  - Type: flusher_doris
    Addresses:
      - http://127.0.0.1:8030
    Database: example_db
    Table: example_table
    Authentication:
      PlainText:
        Username: lc_writer
        Password: "${DORIS_PASSWORD}"
```

### Concurrent delivery for higher throughput

This example uses two workers. Verify writes with the basic configuration first. Increase concurrency and queue capacity gradually and compare end-to-end latency, throughput, collector memory usage and delivery alarms. Use synchronous delivery if the caller needs to wait for the write result.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/app.log
aggregators:
  - Type: aggregator_base
    MaxLogCount: 1000
    MaxLogGroupCount: 4
flushers:
  - Type: flusher_doris
    Addresses:
      - http://127.0.0.1:8030
    Database: example_db
    Table: example_table
    Authentication:
      PlainText:
        Username: lc_writer
        Password: "${DORIS_PASSWORD}"
    Concurrency: 2
    QueueCapacity: 16
    GroupCommit: async
    LogProgressInterval: 5
```

### Custom Stream Load properties

Set [Stream Load](https://doris.apache.org/docs/3.x/data-operate/import/import-way/stream-load-manual/) request headers using strings. This example enables strict mode and sets the permitted filter ratio to zero. Check both the collector logs and Doris error messages when verifying the import.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/app.log
flushers:
  - Type: flusher_doris
    Addresses:
      - http://127.0.0.1:8030
    Database: example_db
    Table: example_table
    Authentication:
      PlainText:
        Username: lc_writer
        Password: "${DORIS_PASSWORD}"
    LoadProperties:
      strict_mode: "true"
      max_filter_ratio: "0"
      timeout: "60"
```
