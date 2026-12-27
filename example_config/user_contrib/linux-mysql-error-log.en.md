# MySQL error logs

[Chinese version](linux-mysql-error-log.md)

## Contributor

[`alph00`](https://github.com/alph00)

## Description

The error log is one of the most commonly used MySQL logs. It records server startup and shutdown, failures, and exceptions. For example, mysqld may write a message when it detects that a table needs checking or repair.

The following rules handle MySQL text logs with UTC time, thread ID, priority, error code, and subsystem. After parsing, the filter excludes only messages whose extracted `priority` is `System`. Unmatched lines lack that field and retain their original text by default. Adjust the parser before using another log format.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/mysql-error.log`. End the last line with a newline.

```text
2023-07-08T17:51:01.873571Z 1 [System] [MY-013576] [InnoDB] InnoDB initialization has started.
2023-07-08T17:51:03.209853Z 0 [Warning] [MY-010068] [Server] CA certificate ca.pem is self signed.
2023-07-08T17:51:03.209889Z 0 [System] [MY-013602] [Server] Channel mysql_main configured to support TLS.
service manager: test message
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). Both `System` entries are excluded. The `Warning` message and the unmatched test line are retained. The original bytes are shown as text.

```json
[
  {
    "logged": "2023-07-08T17:51:03.209853Z",
    "thread_id": "0",
    "priority": "Warning",
    "error_code": "MY-010068",
    "subsystem": "Server",
    "info": "CA certificate ca.pem is self signed."
  },
  {
    "content": "service manager: test message"
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/mysql-error.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d+Z) (\d+) \[(\w+)\] \[(MY-\d+)\] \[([^\]]+)\] (.*)$'
    Keys: [logged, thread_id, priority, error_code, subsystem, info]
  - Type: processor_filter_regex
    Exclude:
      priority: '^System$'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
