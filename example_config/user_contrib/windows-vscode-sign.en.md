# VS Code Microsoft authentication logs on Windows

[Chinese version](windows-vscode-sign.md)

## Contributor

[`SuperGoodGame`](https://github.com/SuperGoodGame)

## Description

This example parses text exported from the Microsoft authentication output channel in VS Code. Save the sample as UTF-8 and remove account identifiers, tokens, and other sensitive data. The value in brackets after the timestamp is the severity.

Export the log as UTF-8 without a BOM. The following rules accept LF and CRLF line endings.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/vscode-auth.log`. End the last line with a newline.

```text
2023-07-04 13:20:00.352 [info] Got 0 stored sessions
2023-07-04 13:20:00.353 [info] Getting sessions for all scopes...
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). Each object represents a separate event.

```json
[
  {
    "time": "2023-07-04 13:20:00.352",
    "severity": "info",
    "msg": "Got 0 stored sessions"
  },
  {
    "time": "2023-07-04 13:20:00.353",
    "severity": "info",
    "msg": "Getting sessions for all scopes..."
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/vscode-auth.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+) \[([A-Za-z]+)\] (.*?)\r?$'
    Keys: [time, severity, msg]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

To [send these logs to SLS](../../docs/en/plugins/flusher/native/flusher-sls.md), use a separate destination and access policy and verify the redacted output.
