# ServiceInput example plugin

## Overview

`service_input_example` demonstrates how to implement `ServiceInput`. It accepts HTTP requests at `/data` and generates a log only when the `test` header is nonempty. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/input/example/service_example.go)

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
| Type | string, required, no default | Set to `service_input_example`. |
| Address | string, `:19000` | HTTP listen address. Defaults to all available interfaces. Bind to the loopback address explicitly for local tests. |

## Examples

* Collection configuration

```yaml
enable: true
inputs:
  - Type: service_input_example
    Address: "127.0.0.1:19000"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Input

```bash
curl --header "test:val123" http://127.0.0.1:19000/data
```

* Output

```json
{
    "eventType":"log",
    "test":"val123"
}
```
