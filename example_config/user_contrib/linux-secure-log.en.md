# Linux secure logs

[Chinese version](linux-secure-log.md)

## Contributor

[epicZombie](https://github.com/EpicZombie)

## Description

This example extracts the traditional syslog timestamp, hostname, process name, process ID, and message from a sanitized `/var/log/secure` sample. The number in brackets after `sshd` is the process ID. This rule requires a process ID. Test it in a controlled environment before using live data.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/secure.log`. End the last line with a newline.

```text
Jul 13 18:55:11 test-host sshd[17022]: session closed for user demo
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md).

```json
{
  "time": "Jul 13 18:55:11",
  "host": "test-host",
  "process": "sshd",
  "pid": "17022",
  "message": "session closed for user demo"
}
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/secure.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^([A-Za-z]{3}\s+\d{1,2} \d{2}:\d{2}:\d{2}) (\S+) ([^\s\[]+)\[(\d+)\]: (.*)$'
    Keys: [time, host, process, pid, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
