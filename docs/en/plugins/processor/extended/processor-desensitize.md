# Mask sensitive data

## Overview

`processor_desensitize` redacts sensitive data in text logs using regular expressions. [Source code](https://github.com/alibaba/loongcollector/tree/main/plugins/processor/desensitize/processor_desensitize.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Redacts each log event. Metrics and spans pass through unchanged.

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use iLogtail v1.6.0 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required, no default | Set to `processor_desensitize`. |
| SourceKey | string, required, no default | Log field name. |
| Method | string, `const` | `const` replaces content with a fixed string. `md5` replaces it with the corresponding MD5 digest. |
| Match | string, `full` | `full` processes the entire field value. `regex` processes only matching text. |
| ReplaceString | string, no default | Required when `Method` is `const` or omitted. Must be nonempty. |
| RegexBegin | string, no default | Required when `Match` is `regex`. Matches the prefix before the sensitive content. |
| RegexContent | string, no default | Required when `Match` is `regex`. Matches the content to replace. Avoid patterns that match empty strings. |
| RegexTimeoutMs | int, 100 | Regular expression timeout per log in milliseconds. Nonpositive values select the default. |

Remove sensitive values such as passwords at the source whenever possible. The `md5` method produces a stable digest that can be used for correlation and is unsuitable for password protection. When using a regular expression, check unmatched input for residual sensitive data.

Include separators and any expected whitespace in `RegexBegin` so that the text to replace immediately follows the prefix. Replacement starts at the end of the prefix. If `RegexContent` skips text before matching, the replacement may occur at the wrong position. Use nonempty matches and test with synthetic inputs covering different spacing, empty values, multiple target fields, and malformed data.

**A timeout does not stop delivery.** Downstream plugins may receive the original or a partially redacted event. Timeout warnings may also include the original source field. Check both output and runtime logs, restrict access, and redact data before sharing it.

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read `processor-desensitize.log` from `/home/test-log/`. The examples show full replacement, partial replacement, and hashing of sensitive values. Run the examples separately.

* Input

```bash
echo "[{'account':'1812213231432969','password':'04a23f38'}, {'account':'1812213685634','password':'123a'}]" >> /home/test-log/processor-desensitize.log
```

* Collection configuration 1

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-desensitize.log
processors:
  - Type: processor_desensitize
    SourceKey: content
    Method: "const"
    Match: "full"
    ReplaceString: "********"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output 1

```json
{
  "content": "********"
}
```

* Collection configuration 2

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-desensitize.log
processors:
  - Type: processor_desensitize
    SourceKey: content
    Method: "const"
    Match: "regex"
    ReplaceString: "********"
    RegexBegin: "'password':'"
    RegexContent: "[^']+"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output 2

```json
{
  "content": "[{'account':'1812213231432969','password':'********'}, {'account':'1812213685634','password':'********'}]"
}
```

* Collection configuration 3

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-desensitize.log
processors:
  - Type: processor_desensitize
    SourceKey: content
    Method: "md5"
    Match: "regex"
    RegexBegin: "'password':'"
    RegexContent: "[^']+"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output 3

```json
{
  "content": "[{'account':'1812213231432969','password':'9c525f463ba1c89d6badcd78b2b7bd79'}, {'account':'1812213685634','password':'1552c03e78d38d5005d4ce7b8018addf'}]"
}
```
