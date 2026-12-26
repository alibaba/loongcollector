# Thunderbird high-performance computing system logs

[Chinese version](hpc-thunderbird-log-info.md)

## Contributor

[`Jiang-Weibo`](https://github.com/Jiang-Weibo)

## Description

This example uses the format of the Thunderbird logs in [Loghub](https://github.com/logpai/loghub). The sample contains a timestamp, date, host, local time, source, and message. The first column retains the timestamp as text. The third column is the hostname. Because messages can contain colons, the first colon and space after the source separate the message from the prefix.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/thunderbird.log`. End the last line with a newline.

```text
1131566491 2005.11.09 eadmin1 Nov 9 12:01:31 src@eadmin1 crond(pam_unix)[1205]: session closed for user root
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md).

```json
{
  "epoch": "1131566491",
  "date": "2005.11.09",
  "host": "eadmin1",
  "time": "Nov 9 12:01:31",
  "source": "src@eadmin1 crond(pam_unix)[1205]",
  "details": "session closed for user root"
}
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/thunderbird.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d+)\s+(\d{4}\.\d{2}\.\d{2})\s+(\S+)\s+([A-Za-z]{3}\s+\d{1,2} \d{2}:\d{2}:\d{2})\s+(.+?): (.*)$'
    Keys: [epoch, date, host, time, source, details]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
