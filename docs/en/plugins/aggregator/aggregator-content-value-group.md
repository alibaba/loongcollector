# Group by field value

## Overview

`aggregator_content_value_group` groups events by the values of specific fields and adds those fields to the event group tags.

## Event support

See [Event support](../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Selected metric fields | Pass through |

## Stability

[Alpha](../stability-level.md)

## Recommended version

* Use iLogtail v1.4.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `aggregator_content_value_group`. |
| GroupKeys | string array | Yes | A nonempty list of fields. The combination of their values determines the group. For logs, use body fields or `__tag__:<tag-name>`. For metrics, use `__name__`, `__time_nano__`, `__labels__` and, for single-value metrics, `__value__`. |
| EnablePackID | bool | No | Whether to add the `__pack_id__` tag to event groups. Defaults to `true`. |
| Topic | string | No | The `__topic__` tag for output event groups. Inherits the input group's value by default. |
| ErrIfKeyNotFound | bool | No | Whether to raise an alarm when a log lacks a grouping field. Defaults to `false`. Missing fields count as empty strings for grouping. The log is retained. |

Events other than logs pass through unchanged if none of the grouping fields match.

## Examples

Collect `/home/test-log/reg.log` and extract fields with `processor_regex`. Group records by the combination of `url` and `method`, then print them to stdout.

* Input

```bash
echo '127.0.0.1 - - [10/Aug/2017:14:57:51 +0800] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"' >> /home/test-log/reg.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/reg.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: ([\d\.]+) \S+ \S+ \[(\S+) \S+\] \"(\w+) ([^\\"]*)\" ([\d\.]+) (\d+) (\d+) (\d+|-) \"([^\\"]*)\" \"([^\\"]*)\"
    Keys:
      - ip
      - time
      - method
      - url
      - request_time
      - request_length
      - status
      - length
      - ref_url
      - browser
aggregators:
  - Type: aggregator_content_value_group
    GroupKeys:
      - url
      - method
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

With `Tags: true`, group information marked `[Event]` appears before the events. Append records with different `url` or `method` values and check that each combination appears in its own event group.
