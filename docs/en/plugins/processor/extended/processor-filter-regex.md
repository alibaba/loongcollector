# Filter logs

## Overview

`processor_filter_regex` filters logs by field value. A log must satisfy all `Include` conditions and none of the `Exclude` conditions. Regular expressions can match substrings. Use both `^` and `$` to match the entire value.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Filters each log event by field value. Drops nonmatching logs and passes metrics and spans through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| ---------------------- | ------- | ------------------------------------------------- |
| Include | map[string]string, `{}` | Map of field names to regular expressions. Keep the log only when every specified field is present and its value matches. |
| Exclude | map[string]string, `{}` | Map of field names to regular expressions. Drop the log if any specified field value matches. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Parse `/home/test-log/processor-filter-regex.log` as JSON. Keep only logs whose `ip` starts with `10.` and whose `method` equals `POST`. Exclude logs whose `browser` starts with `aliyun`.

* Input

```bash
echo '{"ip": "10.**.**.**", "method": "POST", "browser": "aliyun-sdk-java"}' >> /home/test-log/processor-filter-regex.log
echo '{"ip": "10.**.**.**", "method": "POST", "browser": "chrome"}' >> /home/test-log/processor-filter-regex.log
echo '{"ip": "192.168.**.**", "method": "POST", "browser": "aliyun-sls-loongcollector"}' >> /home/test-log/processor-filter-regex.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-filter-regex.log
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: false
    ExpandDepth: 1
    ExpandConnector: ""
  - Type: processor_filter_regex
    Include:
      ip: '^10\.'
      method: '^POST$'
    Exclude:
      browser: '^aliyun'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
  "browser": "chrome",
  "ip": "10.**.**.**",
  "method": "POST"
}
```
