# Replace strings

## Overview

`processor_string_replace` replaces literal strings or regular expression matches in a log field. It can also decode escape sequences.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Replaces text in each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.6.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| ------------ | -------- | ---- | ------------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_string_replace`. |
| SourceKey | string | Yes | Name of the field to match |
| Method | string | Yes | `const` replaces all occurrences of a literal substring. `regex` replaces regular expression matches. `unquote` decodes escape sequences. |
| Match | string | Conditional | Supply a nonempty substring for `const` or a regular expression for `regex`. The `unquote` method ignores this option. |
| RegexTimeoutMs | int | No | Regular expression timeout per log in milliseconds. Defaults to 100. Nonpositive values select the default. |
| ReplaceString | string | No | Defaults to an empty string. Supplies the replacement for `const` and `regex`. The `regex` method supports capture group references. The `unquote` method ignores this option. |
| DestKey | string | No | If omitted or empty, modify the source field in place. Specify a different field to store the result and retain the source. |

If matching times out or `unquote` fails, the processor writes the original value to the destination. Warnings may also include the original text. When processing sensitive fields, check the source, the destination, and the runtime logs.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

### Example 1. Replace a literal string

Read `string_replace.log` from `/home/test-log/` and remove a literal substring.

* Input

```bash
echo 'hello,how old are you? nice to meet you' >> /home/test-log/string_replace.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/string_replace.log
processors:
  - Type: processor_string_replace
    SourceKey: content
    Method: const
    Match: 'how old are you?'
    ReplaceString: ''
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "hello, nice to meet you"
}
```

### Example 2. Replace regular expression matches

Read `string_replace.log` from `/home/test-log/` and replace text matching a regular expression.

* Input

```bash
printf '%s\n' '2022-09-16 09:03:31.013 \u001b[32mINFO \u001b[0;39m \u001b[34m[TID: N/A]\u001b[0;39m [\u001b[35mThread-30\u001b[0;39m] \u001b[36mc.s.govern.polygonsync.job.BlockTask\u001b[0;39m : Block collection------finished------' >> /home/test-log/string_replace.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/string_replace.log
processors:
  - Type: processor_string_replace
    SourceKey: content
    Method: regex
    Match: \\u\w+\[\d{1,3};*\d{1,3}m|N/A
    ReplaceString: ''
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "2022-09-16 09:03:31.013 INFO  [TID: ] [Thread-30] c.s.govern.polygonsync.job.BlockTask : Block collection------finished------"
}
```

### Example 3. Use capture groups and write to a new field

Read `string_replace.log` from `/home/test-log/` and use capture groups to build the replacement.
In `ReplaceString`, reference capture groups with `$1`, `$2`, and so on. This example keeps the text up to and including the last period, appends `*/24`, and leaves the source field unchanged.

* Input

```bash
echo '10.10.239.16' >> /home/test-log/string_replace.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/string_replace.log
processors:
  - Type: processor_string_replace
    SourceKey: content
    Method: regex
    Match: (\d.*\.)\d+
    ReplaceString: $1*/24
    DestKey: new_ip
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "10.10.239.16",
    "new_ip": "10.10.239.*/24"
}
```

### Example 4. Decode escape sequences

Read `string_replace.log` from `/home/test-log/` and decode escape sequences.

* Input

```bash
printf '%s\n' '{\x22UNAME\x22:\x22\x22,\x22GID\x22:\x22\x22,\x22PAID\x22:\x22\x22,\x22UUID\x22:\x22\x22,\x22STARTTIME\x22:\x22\x22,\x22ENDTIME\x22:\x22\x22,\x22UID\x22:\x222154212790\x22,\x22page_num\x22:1,\x22page_size\x22:10}' >> /home/test-log/string_replace.log
printf '%s\n' 'caf\u00e9' >> /home/test-log/string_replace.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/string_replace.log
processors:
  - Type: processor_string_replace
    SourceKey: content
    Method: unquote
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "{\"UNAME\":\"\",\"GID\":\"\",\"PAID\":\"\",\"UUID\":\"\",\"STARTTIME\":\"\",\"ENDTIME\":\"\",\"UID\":\"2154212790\",\"page_num\":1,\"page_size\":10}"
}

{
    "content": "café"
}
```
