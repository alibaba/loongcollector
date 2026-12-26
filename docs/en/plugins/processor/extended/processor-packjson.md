# Pack fields

## Overview

`processor_packjson` packs one or more selected fields into a single JSON string field.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Packs fields in each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Parameter reference |
| ----------------- | ------ | -------- | ------------------------------------------- |
| Type | string | Yes | Set to `processor_packjson`. |
| SourceKeys | array | Yes | Array of field names to pack. |
| DestKey | string | Yes | Destination key. |
| KeepSource | bool | No | Keep the source fields. Defaults to true. |
| AlarmIfIncomplete | bool | No | Warn if one or more source fields are missing. Defaults to true. |

## Examples

This example packs `a` and `b` into the JSON field `d_key`.

* Input

```json
{"a": "1", "b": "2"}
```

* Configuration

```yaml
processors:
  - Type: processor_packjson
    SourceKeys:
      - "a"
      - "b"
    DestKey: d_key
    KeepSource: true
    AlarmIfIncomplete: true
```

* Expected output

```json
{
    "a": "1",
    "b": "2",
    "d_key": "{\"a\":\"1\",\"b\":\"2\"}"
}
```
