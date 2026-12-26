# Raw data

## Overview

`processor_default` passes events through unchanged. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/defaultone/processor_default.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| Pass through | Pass through | Pass through |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required, no default | Set to `processor_default`. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

Read `default.log` in `/home/test-log/` and retain the original log content.

* Input

```bash
echo "2022/07/14/11:32:47 test log" >> /home/test-log/default.log
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/default.log
processors:
  - Type: processor_default
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content":"2022/07/14/11:32:47 test log"
}
```
