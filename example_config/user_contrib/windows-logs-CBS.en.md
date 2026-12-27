# Windows CBS logs

[Chinese version](windows-logs-CBS.md)

## Contributor

[ChocoFairy](https://github.com/ChocoFairy)

## Description

`CBS.log` records details of Windows Component-Based Servicing. It helps diagnose problems with Windows updates, offline image servicing, and related operations.

Windows usually writes Component-Based Servicing logs to `C:\Windows\Logs\CBS\CBS.log`. This example parses exported UTF-8 text and extracts the time before the comma, severity, component, and message. Multiple spaces can separate the severity and component.

Export the log as UTF-8 without a BOM. The following rules accept LF and CRLF line endings.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/CBS.log`. End the last line with a newline.

```text
2023-07-02 10:44:52, Info                  CBS    Starting TrustedInstaller finalization.
2023-07-02 10:44:52, Info                  CBS    Lock: Lock removed: WinlogonNotifyLock, level: 8, total lock:6
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). Each object represents a separate event.

```json
[
  {
    "time": "2023-07-02 10:44:52",
    "log_level": "Info",
    "component": "CBS",
    "message": "Starting TrustedInstaller finalization."
  },
  {
    "time": "2023-07-02 10:44:52",
    "log_level": "Info",
    "component": "CBS",
    "message": "Lock: Lock removed: WinlogonNotifyLock, level: 8, total lock:6"
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/CBS.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}),\s+(\S+)\s+(\S+)\s+(.+?)\r?$'
    Keys: [time, log_level, component, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

Before reading the actual file on Windows, check its encoding and read permissions. You can enclose Windows paths in single quotes in YAML, as in `'C:\Windows\Logs\CBS\CBS.log'`.
