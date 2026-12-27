# Linux auth.log authentication logs

[Chinese version](linux-var-log-auth.md)

## Contributor

[`shouao.chen`](https://github.com/shouao)

## Description

On Linux systems that use `/var/log/auth.log`, the file typically contains several kinds of authentication records.

- Login events record successful and failed logins.
- The su command records switches between accounts.
- The sudo command records the use of elevated privileges.
- SSH logs cover successful and failed connections.
- PAM (Pluggable Authentication Modules) logs cover user authentication, account management, and related events.
- Authentication errors include incorrect passwords and locked accounts.
- Successful authentication records show when users authenticated.

The `auth.log` file is valuable for auditing and security analysis. It can help operators trace unusual access and identify intrusions.

This example processes sanitized text exported from `/var/log/auth.log`. Each line must include a full date, hostname, program tag, and message. The example interprets the time as UTC+8. For traditional syslog dates with only a month and day, see [Linux secure logs](linux-secure-log.en.md).

Check the time format and time zone first. `SourceLocation` specifies the source offset from UTC in hours. Set `DestLocation` to 0 to generate a UTC time string.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/auth.log`. End the last line with a newline.

```text
2023-07-11 23:48:03 test-host sshd[2408098]: session opened for demo
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md).

```json
{
  "time": "2023-07-11 23:48:03",
  "hostname": "test-host",
  "logtag": "sshd[2408098]",
  "msg": "session opened for demo",
  "utc_time": "2023-07-11T15:48:03Z"
}
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/auth.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) (\S+) (\S+): (.+)$'
    Keys: [time, hostname, logtag, msg]
  - Type: processor_gotime
    SourceKey: time
    SourceFormat: "2006-01-02 15:04:05"
    SourceLocation: 8
    DestKey: utc_time
    DestFormat: "2006-01-02T15:04:05Z07:00"
    DestLocation: 0
    SetTime: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

If you switch to [SLS output](../../docs/en/plugins/flusher/native/flusher-sls.md), restrict access to the destination and test delivery with sanitized data and current timestamps.
