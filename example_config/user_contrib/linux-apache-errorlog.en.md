# Apache HTTP Server error logs

[Chinese version](linux-apache-errorlog.md)

## Contributor

[`Gump9`](https://github.com/Gump9)

## Description

The `Apache ErrorLog` records errors, warnings, and other diagnostic messages from Apache HTTP Server. Messages in the error log can have different severity levels.

This example uses [Grok](../../docs/en/plugins/processor/extended/processor-grok.md) to parse error entries with `pid`, `tid`, and client information. The `client` field keeps the address and port together to avoid splitting IPv6 addresses at colons. Adjust the pattern if your logs omit the thread ID or client information.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/apache-error.log`. End the last line with a newline.

```text
[Thu May 12 08:28:57.652118 2011] [core:error] [pid 8777:tid 4326490112] [client ::1:58619] File does not exist: /usr/local/apache2/htdocs/favicon.ico
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md).

```json
{
  "log_time": "Thu May 12 08:28:57.652118 2011",
  "module": "core",
  "severity": "error",
  "pid": "8777",
  "tid": "4326490112",
  "client": "::1:58619",
  "message": "File does not exist: /usr/local/apache2/htdocs/favicon.ico"
}
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/apache-error.log
processors:
  - Type: processor_grok
    SourceKey: content
    KeepSource: false
    Match:
      - >-
        ^\[%{DATA:log_time}\] \[%{WORD:module}:%{WORD:severity}\]
        \[pid %{NUMBER:pid}:tid %{NUMBER:tid}\] \[client %{DATA:client}\]
        %{GREEDYDATA:message}$
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
