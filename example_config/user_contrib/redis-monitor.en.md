# Redis MONITOR logs

[Chinese version](redis-monitor.md)

## Contributor

[`YangZhang-dev`](https://github.com/YangZhang-dev)

## Description

This example extracts Unix time in seconds, database number, client IPv4 address, port, and full command text from sanitized Redis `MONITOR` output. It keeps all command arguments in a single field to avoid losing earlier arguments.

`MONITOR` can affect service performance and expose sensitive data. Use the simulated input below. This rule does not cover Unix domain sockets, IPv6 addresses, or other client identifiers produced by scripts.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/redis-monitor.log`. End the last line with a newline.

```text
1688222331.238859 [11 192.0.2.10:60531] "PING"
1688222332.151250 [11 192.0.2.10:60531] "SET" "sample" "hello world"
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). Each object represents a separate event.

```json
[
  {
    "epoch": "1688222331.238859",
    "db": "11",
    "ip": "192.0.2.10",
    "port": "60531",
    "command": "\"PING\""
  },
  {
    "epoch": "1688222332.151250",
    "db": "11",
    "ip": "192.0.2.10",
    "port": "60531",
    "command": "\"SET\" \"sample\" \"hello world\""
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/redis-monitor.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d+\.\d+) \[(\d+) ([0-9.]+):(\d+)\] (".*")$'
    Keys: [epoch, db, ip, port, command]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
