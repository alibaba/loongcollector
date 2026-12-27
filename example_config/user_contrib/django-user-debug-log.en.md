# Django application debug logs

[Chinese version](django-user-debug-log.md)

## Contributor

[mattquminzhi](https://github.com/quminzhi)

## Description

Django applications can produce framework debug logs, custom debug messages, and access logs for RESTful APIs. This example shows how to collect custom application logs with LoongCollector.

This example handles single-line messages whose formatter encloses the timestamp and severity in separate pairs of square brackets. It selects messages at the `DEBUG`, `INFO`, `WARNING`, `ERROR`, and `CRITICAL` levels before extracting fields. HTTP access lines do not match this format.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/django-app.log`. End the last line with a newline.

```text
[11/Jul/2023 21:37:50] [INFO] Starting example application
[11/Jul/2023 21:37:54] "GET /status HTTP/1.1" 200 82
[11/Jul/2023 21:37:55] [ERROR] Missing template
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). Each object represents a separate event.

```json
[
  {
    "time": "11/Jul/2023 21:37:50",
    "severity": "INFO",
    "message": "Starting example application"
  },
  {
    "time": "11/Jul/2023 21:37:55",
    "severity": "ERROR",
    "message": "Missing template"
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/django-app.log
processors:
  - Type: processor_filter_regex
    Include:
      content: '^\[[^\]]+\] \[(DEBUG|INFO|WARNING|ERROR|CRITICAL)\] '
  - Type: processor_regex
    SourceKey: content
    Regex: '^\[([^\]]+)\] \[([A-Z]+)\] (.*)$'
    Keys: [time, severity, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
