# Django HTTP access logs

[Chinese version](django-api-access-log.md)

## Contributor

[mattquminzhi](https://github.com/quminzhi)

## Description

Django applications can produce framework debug logs, custom debug messages, and access logs for RESTful APIs. This example shows how to collect RESTful API access logs with LoongCollector.

This example selects access records with a double-quoted request line, then extracts the request time, method, request target, HTTP version, status code, and response size in bytes. Remove sensitive query parameters from the request target first.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/django-access.log`. End the last line with a newline.

```text
[11/Jul/2023 21:37:50] [INFO] Starting example application
[11/Jul/2023 21:37:54] "GET /status HTTP/1.1" 200 82
[11/Jul/2023 21:37:55] [ERROR] Missing template
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). Only one of the three input lines is an access record.

```json
{
  "time": "11/Jul/2023 21:37:54",
  "method": "GET",
  "target": "/status",
  "http_version": "HTTP/1.1",
  "status_code": "200",
  "bytes": "82"
}
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/django-access.log
processors:
  - Type: processor_filter_regex
    Include:
      content: '^\[[^\]]+\] "[A-Z]+ '
  - Type: processor_regex
    SourceKey: content
    Regex: '^\[([^\]]+)\] "([A-Z]+) (\S+) (HTTP/[^"]+)" (\d{3}) (\d+|-)$'
    Keys: [time, method, target, http_version, status_code, bytes]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
