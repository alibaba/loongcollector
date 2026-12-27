# MySQL slow query logs

[Chinese version](mysql-slow-log.md)

## Description

The MySQL slow query log records long-running SQL statements and related performance metrics. By analyzing these statements, database administrators and developers can identify bottlenecks and improve query plans, indexes, and database settings to reduce response times and use resources more efficiently.

This example uses `# Time:` to identify the start of each entry, groups multiline text, and extracts query time, lock wait time, rows sent, and rows examined. `query_sql` retains all text after the statistics line, including `SET timestamp` and multiline SQL statements.

The example matches the three-line header shown below and allows an empty hostname. Adjust the pattern if you enable extended statistics or change the log format. Slow query logs can contain application data. Redact sensitive information before deployment.

### Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/mysql-slow.log`. End the last line with a newline. Allow time for the collector to flush the last multiline event.

```text
# Time: 2023-08-02T16:48:16.725524Z
# User@Host: demo[demo] @  [192.0.2.10]  Id: 58839292
# Query_time: 2.598145  Lock_time: 0.000063 Rows_sent: 2  Rows_examined: 1856543
SET timestamp=1690994896;
SELECT id
FROM example_table LIMIT 2;
```

### Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md).

```json
{
  "start_time": "2023-08-02T16:48:16.725524Z",
  "user": "demo",
  "user_ip": "192.0.2.10",
  "thread_id": "58839292",
  "query_time": "2.598145",
  "lock_time": "0.000063",
  "rows_sent": "2",
  "rows_examined": "1856543",
  "query_sql": "SET timestamp=1690994896;\nSELECT id\nFROM example_table LIMIT 2;"
}
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/mysql-slow.log
    Multiline:
      StartPattern: '^# Time: .*'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^# Time: (\S+)\n# User@Host: [^\n\[]*\[([^\]]*)\] @\s*(\S*?)\s*\[([^\]]*)\]\s+Id:\s+(\d+)\n# Query_time:\s+([\d.]+)\s+Lock_time:\s+([\d.]+)\s+Rows_sent:\s+(\d+)\s+Rows_examined:\s+(\d+)\n([\s\S]+)$'
    Keys: [start_time, user, user_host, user_ip, thread_id, query_time, lock_time, rows_sent, rows_examined, query_sql]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
