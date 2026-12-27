# ClickHouse

## Overview

`flusher_clickhouse` writes asynchronously over ClickHouse's native TCP interface. Use ClickHouse 22.3 or later. The plugin creates a Buffer table and a [Null table](https://clickhouse.com/docs/engines/table-engines/special/null). **By default, data flushed from the buffer to the Null table is discarded.** To persist data, create a materialized view and storage table before sending any events, as shown below.

The [current plugin](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/clickhouse/authentication.go) does not pass the TLS configuration to the driver when certificate verification is enabled. Setting `Authentication.TLS.Enabled: true` alone cannot guarantee an encrypted connection. Keep certificate verification enabled. Use the example only for isolated local tests. If your deployment requires authenticated TLS, confirm that the version you use has addressed this limitation first.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | As log records | As log records |

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use iLogtail v1.4.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `flusher_clickhouse`. |
| Addresses | []string | Yes | List of native TCP endpoints in `host:port` format. The usual local port is 9000. |
| Convert | object | No | Data conversion protocol and encoding. |
| Convert.Protocol | string | No | Generates one record per event. Use `custom_single` (default) or `custom_single_flatten`. |
| Convert.Encoding | string | No | Use the default `json`. Do not set an empty string. |
| Convert.TagFieldsRename | map[string]string | No | Map group tag names, for example `__hostname__: hostname`. |
| Convert.ProtocolFieldsRename | map[string]string | No | Rename the `contents`, `tags` and `time` fields in `custom_single`. |
| Authentication | object | Yes | ClickHouse connection settings. |
| Authentication.PlainText | object | Yes | Database and account settings. |
| Authentication.PlainText.Username | string | No | User name for the connection. Use a dedicated account. |
| Authentication.PlainText.Password | string | Conditional | A nonempty user name requires a nonempty password. Quote numeric passwords so YAML treats them as strings. |
| Authentication.PlainText.Database | string | Yes | Name of an existing database. |
| Authentication.TLS.Enabled | bool | No | Defaults to `false`. Read the TLS limitations on this page first. |
| Authentication.TLS.InsecureSkipVerify | bool | No | Skips certificate verification. Defaults to `false`. Keep this disabled. |
| Authentication.TLS.CAFile | string | No | Path to the trusted CA certificate file. |
| Authentication.TLS.CertFile | string | No | Path to the client certificate file. Supply its matching private key. |
| Authentication.TLS.KeyFile | string | No | Path to the client private key file. |
| Authentication.TLS.MinVersion | string | No | Minimum configured TLS version. Defaults to `"1.2"`. |
| Authentication.TLS.MaxVersion | string | No | Maximum configured TLS version. Defaults to the highest version supported by the Go TLS library. |
| Cluster | string | No | If a cluster name is specified, the plugin uses `ON CLUSTER` when creating tables. By default, it creates tables only on the connected node. |
| Table | string | Yes | Custom part of the table name. For `demo`, the plugin creates `ilogtail_demo` and `ilogtail_demo_buffer` and writes to the latter. |
| MaxExecutionTime | int | No | Server-side `max_execution_time`. Defaults to 60 seconds. |
| DialTimeout | int64 | No | Driver connection timeout. Defaults to 10000000000 nanoseconds (10 seconds). |
| MaxOpenConns | int | No | Maximum number of open connections. Defaults to 5. |
| BlockBufferSize | uint8 | No | Number of blocks buffered on the client. Defaults to 10. |
| MaxIdleConns | int | No | Maximum number of idle connections. Defaults to 5. |
| ConnMaxLifetime | int64 | No | Maximum connection lifetime. Defaults to 600000000000 nanoseconds (10 minutes). |
| BufferNumLayers | int | No | Number of independent buffers. Defaults to 16. |
| BufferMinTime | int | No | Minimum buffer time. Defaults to 10 seconds. |
| BufferMaxTime | int | No | Maximum buffer time. Defaults to 100 seconds. |
| BufferMinRows | int | No | Minimum row threshold. Defaults to 10000. |
| BufferMaxRows | int | No | Maximum row threshold. Defaults to 1000000. |
| BufferMinBytes | int | No | Minimum byte threshold. Defaults to 10000000. |
| BufferMaxBytes | int | No | Maximum byte threshold. Defaults to 100000000. |
| Compression | string | No | Compression method. Defaults to `lz4`. Supports `none`, `gzip`, `deflate`, `lz4`, `br` and `zstd`. |

The [Buffer engine](https://clickhouse.com/docs/engines/table-engines/special/buffer) flushes when all minimum thresholds are met or any maximum threshold is reached. The plugin uses `CREATE TABLE IF NOT EXISTS`. Changing buffer parameters does not recreate existing tables. Check the effective settings with `SHOW CREATE TABLE`.

## Examples

Create a fresh `lc_docs` database in an isolated test environment. The `lc_writer` account in the example needs permission to create tables and write to this database. Before starting LoongCollector, set a nonempty `CLICKHOUSE_PASSWORD` environment variable for the process. Restrict access to configuration files and logs.

1. Use an account with sufficient privileges to create the destination table and materialized view first. The buffer flushes to `ilogtail_demo` and the view copies records into the MergeTree table `docs_events`. Creating the view before sending records prevents loss of the first batch.

   ```sql
   CREATE DATABASE lc_docs;
   CREATE TABLE lc_docs.ilogtail_demo
     (_timestamp Int64, _log String) ENGINE = Null;
   CREATE TABLE lc_docs.docs_events
     (_timestamp Int64, _log String) ENGINE = MergeTree ORDER BY _timestamp;
   CREATE MATERIALIZED VIEW lc_docs.docs_events_mv
     TO lc_docs.docs_events AS
     SELECT _timestamp, _log FROM lc_docs.ilogtail_demo;
   ```

2. Create the `/home/test-log` directory and an empty `app.log` file. Give the collector read access and load the configuration below. To reduce the wait during testing, the example sets the maximum buffer time to five seconds.

   ```yaml
   enable: true
   inputs:
     - Type: input_file
       FilePaths:
         - /home/test-log/app.log
   flushers:
     - Type: flusher_clickhouse
       Addresses: ["127.0.0.1:9000"]
       Authentication:
         PlainText:
           Database: lc_docs
           Username: lc_writer
           Password: "${CLICKHOUSE_PASSWORD}"
       Table: demo
       DialTimeout: 10000000000
       ConnMaxLifetime: 600000000000
       BufferMinTime: 1
       BufferMaxTime: 5
   ```

3. Append a distinctive test line to the file.

   ```bash
   printf '%s\n' 'clickhouse-docs-check' >> /home/test-log/app.log
   ```

4. Wait for collection and asynchronous delivery, then check the buffer table definition and the persisted records.

   ```sql
   SHOW CREATE TABLE lc_docs.ilogtail_demo_buffer;
   SELECT _timestamp, _log
   FROM lc_docs.docs_events
   WHERE position(_log, 'clickhouse-docs-check') > 0;
   ```

`_timestamp` is the Unix timestamp in seconds when the plugin sent the data, and `_log` is the converted JSON string. Look for the test marker in `_log`. A direct query of `ilogtail_demo` returns no rows, as expected for the Null engine. The plugin submits data asynchronously without waiting for the server to finish writing. Check both the collector's delivery alarms and the records in the database.
