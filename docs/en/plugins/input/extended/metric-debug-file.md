# Text logs for debugging

## Overview

`metric_debug_file` reads a file at initialization, joins the lines with newline characters and repeatedly sends the same log at each collection interval. It ignores later appends. For continuous file collection, use [`input_file`](../native/input-file.md). [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/input/debugfile/input_debug_file.go)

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

| Parameter | Type | Required | Description |
| ----------------- | ------- | ---- | -------------------------------------------------------------------------- |
| Type | string | Yes | Set to `metric_debug_file`. |
| InputFilePath | string | Yes | Path to the input file. |
| FieldName | string | No | Field that holds the joined text. Defaults to `content`. |
| LineLimit | int | No | Number of lines to read from the start of the file. Defaults to 1000. A zero or negative value removes the limit. |

Use short lines for testing. The plugin uses Go's default `bufio.Scanner`. A line of roughly 64 KiB or more can stop scanning early, leaving subsequent lines unread. Increasing `LineLimit` does not raise the per-line limit.

## Examples

* Input

Create a temporary file and start the test instance in the same terminal with [environment variable substitution](../../../configuration/collection-config.md) enabled. Resolve any file creation or write errors before proceeding.

```bash
DEMO_LOG=$(mktemp /tmp/loongcollector-debug.XXXXXXXX) &&
  printf '%s\n' 'first line' 'second line' >"$DEMO_LOG" &&
  export DEMO_LOG
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: metric_debug_file
    InputFilePath: "${DEMO_LOG}"
    FieldName: HelloWorld
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* The `HelloWorld` field in the output

```json
{
  "HelloWorld": "first line\nsecond line"
}
```

After the test, stop the instance and run `rm -- "${DEMO_LOG:?}"` in the original terminal to remove the file created for this example.
