# Mock logs for debugging

## Overview

`service_mock` generates test logs at a specified rate so you can verify processors and flushers. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/input/mockd/input_mockd.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required, no default | Set to `service_mock`. |
| Tags | map[string]string, `{}` | Log event tags. Check the `tags` object on stdout. |
| Fields | map[string]string, `{}` | Fixed fields for each log. Quote numbers and boolean values. |
| File | string, `""` | Reads the entire file at initialization. Nonempty file content sets or replaces `Fields.content`. If the file is empty or no data is read, the original value is retained. |
| Index | int64, `0` | The `Index` field starts at the initial value plus one and is emitted as a decimal string. |
| LogsPerSecond | int, `0` | Number of logs in each one-second batch. The default `0` generates no logs. Set a positive integer. |
| MaxLogCount | int, `0` | Cumulative limit checked at the end of each batch. Set to 0 for no limit. The last batch can exceed the limit if it is not a multiple of the batch size. |
| Block | bool, `false` | Blocking switch for tests. Setting it to `true` blocks the generation loop and may prevent normal shutdown. |

## Examples

* Collection configuration

```yaml
enable: true
inputs:
  - Type: service_mock
    Index: 100
    Tags:
      tag1: tag1
      tag2: tag2
    Fields:
      field1: field1
      field2: field2
    LogsPerSecond: 1
    MaxLogCount: 3
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

The plugin generates three logs with `Index` values of `"101"`, `"102"` and `"103"`. The following excerpt shows the main fields of the first log.

```json
{
    "eventType": "log",
    "tags": {"tag1": "tag1", "tag2": "tag2"},
    "field1": "field1",
    "field2": "field2",
    "Index": "101"
}
```
