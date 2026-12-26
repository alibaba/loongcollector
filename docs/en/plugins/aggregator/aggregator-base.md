# Basic aggregation

## Overview

`aggregator_base` sends batches of events to the flusher. The aggregator also estimates batch size from event sizes and starts a new group when the estimate exceeds 3 MiB.

## Event support

See [Event support](../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Stable](../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `aggregator_base`. |
| MaxLogGroupCount | int | No | Maximum number of event groups to buffer before a submission. Must be a positive integer. Defaults to 4. |
| MaxLogCount | int | No | Maximum number of events per group. Must be a positive integer. Defaults to 1024. |
| PackFlag | bool | No | Whether to add the `__pack_id__` tag to event groups. Enabled by default. |
| Topic | string | No | The `__topic__` tag for output event groups. Inherits the input group's value by default. |

## Examples

Collect `*.log` files under `/home/test-log/`, set the topic of each event group to `file` and print the results to stdout.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
aggregators:
  - Type: aggregator_base
    Topic: file
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

With `Tags: true`, group information marked `[Event]` appears before the events. Check that `__topic__` is `file`.
