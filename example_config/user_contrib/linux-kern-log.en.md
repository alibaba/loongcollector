# Linux kernel logs

[Chinese version](linux-kern-log.md)

## Contributor

[`sunrisefromdark`](https://github.com/sunrisefromdark)

## Description

The kernel manages system resources at the core of the operating system. On Ubuntu and similar systems, the system logging service can write kernel messages to `/var/log/kern.log`.

This example parses a traditional syslog prefix and the kernel time in brackets. `uptime_seconds` is relative to boot time. Do not interpret it as a Unix timestamp. On hosts that use only the systemd journal, see [Collect journal entries](../../docs/en/plugins/input/extended/service-journal.md).

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/kern.log`. End the last line with a newline.

```text
Jul 16 17:24:45 demo-host kernel: [    5.638951] device ready
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md).

```json
{
  "datetime": "Jul 16 17:24:45",
  "host": "demo-host",
  "uptime_seconds": "5.638951",
  "message": "device ready"
}
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/kern.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^([A-Za-z]{3}\s+\d{1,2} \d{2}:\d{2}:\d{2}) (\S+) kernel:\s+\[\s*(\d+(?:\.\d+)?)\]\s+(.*)$'
    Keys: [datetime, host, uptime_seconds, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
