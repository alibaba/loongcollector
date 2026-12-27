# Timestamped Bash history

[Chinese version](linux-bash-history.md)

## Contributor

[`messixukejia`](https://github.com/messixukejia)

## Description

When a user exits an interactive shell, Bash typically saves the command history to `.bash_history` in the user's home directory.

Use this example only with a sanitized test copy. Session settings determine whether and when Bash writes history to a file and whether it includes timestamps. Bash can rewrite the history file, so it cannot provide a complete command audit trail.

History can contain passwords, tokens, and command arguments. Do not point this example at a user's history file. The examples below use fictitious commands. Each entry starts with a `#` followed by a 10-digit Unix timestamp in seconds. Subsequent lines form the command text.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/bash-history.log`. End the last line with a newline. Allow time for the collector to flush the last multiline event.

```text
#1685803902
pwd
#1685803906
printf '%s\n' \
  sample
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). Each object represents a separate event.

```json
[
  {
    "epoch": "1685803902",
    "cmd": "pwd",
    "utc_time": "2023-06-03T14:51:42Z"
  },
  {
    "epoch": "1685803906",
    "cmd": "printf '%s\\n' \\\n  sample",
    "utc_time": "2023-06-03T14:51:46Z"
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/bash-history.log
    Multiline:
      StartPattern: '^#\d{10}$'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^#(\d{10})\n([\s\S]+)$'
    Keys: [epoch, cmd]
  - Type: processor_gotime
    SourceKey: epoch
    SourceFormat: seconds
    DestKey: utc_time
    DestFormat: "2006-01-02T15:04:05Z07:00"
    DestLocation: 0
    SetTime: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

The rule cannot identify command boundaries reliably if the timestamp lines are absent or a command includes a line that matches the timestamp pattern.
