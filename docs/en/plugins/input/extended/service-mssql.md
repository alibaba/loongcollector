# SQL Server queries

## Overview

`service_mssql` runs a SQL Server query periodically and emits one log per result row. Column values are strings. SQL NULL becomes the string `"null"`.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use iLogtail v1.2.0 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| --- | --- | --- |
| Type | string, required | Set to `service_mssql`. |
| Address | string, `127.0.0.1` | Database host without a port. |
| Port | int, 1433 | Database port. |
| User | string, `root` | Database user. Specify a dedicated account with read access only to the required data. |
| Password | string, empty | Database password. The example reads it from the process environment. Restrict access to configuration files and runtime logs. |
| DataBase | string, empty | Name of the database to connect to. |
| DialTimeOutMs | int, 5000 | Connection establishment timeout in milliseconds. Converted to whole seconds for the driver. |
| ReadTimeOutMs | int, 5000 | Passed to the driver as `connection timeout` after conversion to whole seconds. This does not limit the duration of a single query. |
| ConnectionRetryTime | int, 3 | Number of connection attempts at initialization. A SQL statement preparation failure ends the attempts immediately. |
| ConnectionRetryWaitMs | int, 5000 | Wait after a failed connection attempt, in milliseconds. |
| StateMent | string, required | A single query. With checkpoints enabled, use `?` to receive the saved column value, for example `WHERE id > ? ORDER BY id`. |
| ColumnsHash | map[string]string, empty | Map result column names to output field names. |
| IntervalMs | int, 0 | Synchronization interval in milliseconds. Set a positive integer explicitly to avoid continuous queries. |
| Limit | bool, `false` | Enable pagination. When enabled with a positive `PageSize`, the plugin appends [`OFFSET ... ROW FETCH NEXT ... ROW ONLY`](https://learn.microsoft.com/sql/t-sql/queries/select-order-by-clause-transact-sql). Order by a unique key and omit the trailing semicolon. |
| PageSize | int, 0 | Rows per page. Applies only with `Limit: true` and a positive value. |
| MaxSyncSize | int, 0 | Row threshold per synchronization cycle with pagination. Set to 0 for no limit. The plugin checks after each page, so actual rows can exceed the threshold. |
| CheckPoint | bool, `false` | Use a checkpoint for incremental queries. When disabled, the same query runs on each cycle. |
| CheckPointColumn | string, empty | Result column used for checkpoints. When using `ColumnsHash`, specify the mapped field name. |
| CheckPointColumnType | string, empty | Checkpoint type identifier, such as `int` or `time`. On recovery, the plugin compares column name and type, then passes the saved value to the driver as a string. |
| CheckPointStart | string, empty | Starting value when no matching checkpoint exists. Must be compatible with the query predicate. |
| CheckPointSavePerPage | bool, `false` | Save a checkpoint after every page. By default, the plugin saves it after completing all pages in the cycle. |

The plugin updates the checkpoint using the selected column in the **last row** of the result. Choose a non-null, unique, strictly increasing column whose values become visible in commit order. Query in ascending order by that column. Unstable ordering, duplicate timestamps or late rows may cause missed records. When using `MaxSyncSize` to cap each cycle, also enable checkpoints to avoid rereading the first pages.

The current implementation fails to load values from `PasswordPath` and `StateMentPath` even when the file read succeeds. Use `Password` and `StateMent`. The current connection string sets `encrypt=disable`. Use the plugin only in a controlled environment that meets your data protection requirements.

Choose nonsensitive identifiers for both the first column and the checkpoint column. The plugin uses the first column if no checkpoint column is specified. When checkpointing is enabled but the named column is missing, the plugin logs a `no checkpoint column` alarm and falls back to the first column. This can skip or repeat rows. Verify the column name and checkpoint value after the first run.

`CheckPoint: false` disables only incremental querying. When a query returns rows, the current implementation may still save a checkpoint and log the corresponding column value from the last row. Restrict access to logs and checkpoint files.

## Examples

Run the following DDL in a separate test database named `collector_demo`. Grant `collector_reader` read access to the table and set `LOONG_MSSQL_PASSWORD` before starting the collector. First confirm that this account can read all three sample rows.

* Test data

```sql
CREATE TABLE dbo.collector_example (
  id bigint IDENTITY(1, 1) PRIMARY KEY,
  message nvarchar(128) NOT NULL
);
INSERT INTO dbo.collector_example (message) VALUES (N'first'), (N'second'), (N'third');
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: service_mssql
    Address: 127.0.0.1
    Port: 1433
    DataBase: collector_demo
    User: collector_reader
    Password: "${LOONG_MSSQL_PASSWORD}"
    IntervalMs: 5000
    StateMent: "SELECT id, message FROM dbo.collector_example WHERE id > ? ORDER BY id"
    Limit: true
    PageSize: 2
    CheckPoint: true
    CheckPointColumn: id
    CheckPointColumnType: int
    CheckPointStart: "0"
    CheckPointSavePerPage: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

With an empty checkpoint, the first cycle returns three logs on two pages. Only the application fields of the first log are shown below.

```json
{
  "id": "1",
  "message": "first"
}
```

Insert another row. The next cycle should emit only the new row. Keep the checkpoint directory when restarting with the same configuration.
