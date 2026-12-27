# SWIFT Alliance Gateway (SAG) audit logs

## Description

This example parses the illustrated `sag_control` messages. It extracts the date, time, operator, and the text following the operator name. The `event` field may contain a diagnostic reason.

The filter selects the exact process name `sag_control`, with or without a numeric process ID in brackets. If the description does not match the parsing rule, the event retains the original text. Use sanitized input and restrict access to diagnostic logs. Review unmatched records before enabling an external destination.

### Example Input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory, load the YAML below, and append the following UTF-8 lines to `./samples/swift-sag.log`. End the last line with a newline.

```text
May  25 16:11:19 Swift-SAG sag_control[111111]: Component: Sag:System|Event Number: 100|Event Severity: Information|Event Class: Security|Description: Operator 'jack' logged in (session ID 100000000000).
May  25 16:10:57 Swift-SAG sag_control[111111]: Component: Sag:System|Event Number: 100|Event Severity: Warning|Event Class: Security|Description: Failed to log in operator 'rose'.  The TOTP provided is invalid
May  18 11:06:25 Swift-SAG sag_control[111111]: Component: Sag:System|Event Number: 100|Event Severity: Warning|Event Class: Security|Description: Operator 'rose' does not exist
May 9 18:06:22 Swift-SAG sag_control[111111]: Component: Sag:System|Event Number: 100|Event Severity: Warning|Event Class: Security|Description: Failed to log in operator 'rose'.  The password provided is invalid
```

### Example Output

Each object below shows the application fields of one event. The [stdout flusher](../../docs/en/plugins/flusher/extended/flusher-stdout.md) also prints a time prefix and event metadata.

```json
[
  {
    "eventdate": "May  25",
    "eventtime": "16:11:19",
    "username": "jack",
    "event": "logged in"
  },
  {
    "eventdate": "May  25",
    "eventtime": "16:10:57",
    "username": "rose",
    "event": "The TOTP provided is invalid"
  },
  {
    "eventdate": "May  18",
    "eventtime": "11:06:25",
    "username": "rose",
    "event": "does not exist"
  },
  {
    "eventdate": "May 9",
    "eventtime": "18:06:22",
    "username": "rose",
    "event": "The password provided is invalid"
  }
]
```

## Configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/swift-sag.log
processors:
  - Type: processor_filter_regex
    Include:
      content: '^\w+ +\d+ \d+:\d+:\d+ [^ ]+ sag_control(?:\[\d+\])?: .*$'
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\w+ +\d+) (\d+:\d+:\d+) [^|]+\|[^|]+\|[^|]+\|[^|]+\|Description: (?:Operator |Failed to log in operator )''([^'']+)''(?:\. +| +)([A-Za-z][A-Za-z ]*?)(?: \(session ID \d+\)\.)?$'
    Keys:
      - eventdate
      - eventtime
      - username
      - event
    KeepSource: false
    KeepSourceIfParseError: true
    NoKeyError: false
    NoMatchError: false
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
