# Group by context

## Overview

`aggregator_context` groups events by source and sends them in batches. Use it when you need to preserve source information.

## Event support

See [Event support](../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Beta](../stability-level.md)

## Recommended version

* Use iLogtail v1.2.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `aggregator_context`. |
| MaxLogGroupCount | int | No | Maximum number of event groups buffered per source before a submission. Defaults to 2. |
| MaxLogCount | int | No | Maximum number of events per group. Defaults to 1024. |
| PackFlag | bool | No | Whether to add the `__pack_id__` tag to event groups. Enabled by default. |
| ContextPreservationToleranceSize | int | No | Defaults to 10. When the source count exceeds this threshold, the plugin periodically removes sequence numbers for inactive sources. Cleanup runs at least 10 minutes apart. |
| Topic | string | No | Topic for the output event group. The input group's `__topic__` tag or `topic` metadata takes precedence. |

## Examples

Collect `*.log` files under `/home/test-log/`, group logs from the same source and print the results to stdout.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
aggregators:
  - Type: aggregator_context
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

With `Tags: true`, group information marked `[Event]` appears before the events. Verify that logs from different sources appear in separate groups and inspect the `__pack_id__` group tag.
