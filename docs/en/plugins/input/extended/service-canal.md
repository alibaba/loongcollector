# Canal

## Overview

`service_canal` acts as a MySQL replication client, reads the binary log (binlog) and converts changes into log events. Use row-based logging (`ROW`) and assign the collector a unique `ServerID`.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| Type | string, required | Set to `service_canal`. |
| Host | string, `127.0.0.1` | Database host. |
| Port | int, 3306 | Database port. |
| User | string, `root` | Specify a [dedicated replication account](https://dev.mysql.com/doc/refman/8.4/en/replication-howto-repuser.html) with permissions to read the required log positions and target table definitions. |
| Password | string, empty | Database password. Supports [environment variable substitution](../../../configuration/collection-config.md). |
| Flavor | string, `mysql` | Replication protocol flavor. Also used to parse GTID sets. |
| ServerID | int, 125 | Replication client ID. Use a positive number unique within the replication topology. |
| IncludeTables | Array of strings, empty | Regular expressions matching `database.table`. Leave empty to include all tables. |
| ExcludeTables | Array of strings, empty | Exclude matching tables after applying the inclusion rules. Escape literal periods in table names. |
| StartGTID | string, empty | Set of GTIDs already executed. If the server supports GTIDs and the set is valid, the plugin skips these transactions. This takes precedence over file position. |
| StartBinName | string, empty | Starting binlog file name. Use with `StartBinLogPos`. |
| StartBinLogPos | uint32, 0 | Byte position in the starting file. Must be a valid event boundary. |
| StartFromBegining | bool, `false` | If there is no checkpoint or explicit starting position, `true` skips the query for the latest position and tries to read from the beginning of the available logs. Use the option name exactly as spelled. |
| HeartBeatPeriod | int, 60 | Heartbeat interval in seconds. If it reaches or exceeds the read timeout, the plugin sets it to half the timeout rounded down. |
| ReadTimeout | int, 90 | Read timeout in seconds. Values below 1 select 120 seconds. |
| EnableInsert | bool, `true` | Collect inserts. |
| EnableUpdate | bool, `true` | Collect updates. Previous column values have the `_old_` prefix. |
| EnableDelete | bool, `true` | Collect deletes. |
| EnableDDL | bool, `false` | Collect DDL statements. Do not rely on table name rules to filter DDL. |
| EnableGTID | bool, `true` | Add `_gtid_`, `_filename_` and `_offset_` to events. The replication method depends on the server and starting position. |
| EnableEventMeta | bool, `false` | Include `_event_time_`, `_event_log_postion_`, `_event_size_` and `_event_server_id_` in row events. The position field uses the spelling in the implementation. |
| Charset | string, `utf8` | Connection character set. |
| TextToString | bool, `false` | Explicitly convert TEXT columns returned as byte sequences to strings. |
| SetToString | bool, `true` | Convert SET values to their member names. |
| ByteValueToString | bool, `true` | Convert remaining byte sequences directly to strings. |
| PackValues | bool, `false` | Encode current and previous columns as JSON strings in `data` and `old_data` respectively. An empty set of columns produces an empty string. |
| UseDecimal | bool, `false` | Parse DECIMAL using a decimal type to reduce precision loss from floating-point conversion. |

At startup, an existing checkpoint takes precedence over `Start*` settings. On the first run with no starting position, the plugin starts at the latest server position by default. It reads the binlog without taking a snapshot of existing tables. `EnableXID` is reserved. The current implementation counts XID events but does not emit separate transaction commit logs.

Reconnection is an exception. After `ERROR 1236`, the plugin tries to resume from the server's latest GTID set or binlog position. This can skip unread changes. Compare the last checkpoint with the logs remaining on the server and the records at the destination. Backfill any gaps separately. Logs from this recovery path may contain connection settings. Restrict access and redact sensitive data before sharing them.

## Examples

Create an empty table in an isolated test database named `lc_demo`. Enable binary logging and use the `FULL` row image. Run the SQL as a test user with permission to create tables and write data.

```sql
CREATE TABLE lc_demo.titles (
  emp_no INT NOT NULL PRIMARY KEY,
  title VARCHAR(50) NOT NULL
) ENGINE=InnoDB;
```

Set `LC_MYSQL_PASSWORD` for the LoongCollector process. The dedicated account in this example needs global `REPLICATION SLAVE` and `REPLICATION CLIENT` privileges and `SELECT` on `lc_demo`. Restrict permitted source hosts. Verify that the account can connect and no other replication client uses the same `ServerID`. Save the configuration as `conf/continuous_pipeline_config/local/canal.yaml`.

```yaml
enable: true
inputs:
  - Type: service_canal
    Host: 127.0.0.1
    Port: 3306
    User: lc_reader
    Password: '${LC_MYSQL_PASSWORD}'
    ServerID: 123456
    IncludeTables:
      - '^lc_demo\.titles$'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

Have an administrator run `SHOW PROCESSLIST`. Wait until the replication connection enters the `Binlog Dump` state before running the operations below in order. This prevents changes from being missed on the first startup.

If a normal login succeeds but replication registration reports `too long 'report-password'`, check the server's replication registration field limits. [go-mysql v1.8.0](https://github.com/go-mysql-org/go-mysql/blob/v1.8.0/replication/binlogsyncer.go#L535-L556) sends the account password during registration. The [replication registration structure in MySQL 8.0.46](https://github.com/mysql/mysql-server/blob/mysql-8.0.46/sql/rpl_source.h#L48) [limits the field to 32 bytes](https://github.com/mysql/mysql-server/blob/mysql-8.0.46/sql/sql_const.h#L120). Generate a random password for the dedicated account that meets both the server limit and your organization's security requirements.

```sql
INSERT INTO lc_demo.titles (emp_no, title) VALUES (101, 'Engineer');
UPDATE lc_demo.titles SET title = 'Senior Engineer' WHERE emp_no = 101;
DELETE FROM lc_demo.titles WHERE emp_no = 101;
```

Expect three events on stdout. Only the fields to check are shown below.

```json
{"_db_":"lc_demo","_table_":"titles","_event_":"row_insert","emp_no":"101","title":"Engineer"}
{"_db_":"lc_demo","_table_":"titles","_event_":"row_update","emp_no":"101","_old_title":"Engineer","title":"Senior Engineer"}
{"_db_":"lc_demo","_table_":"titles","_event_":"row_delete","emp_no":"101","title":"Senior Engineer"}
```
