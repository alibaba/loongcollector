# Append field values

## Overview

`processor_appender` appends a value to a specified field, creating it if needed. The value can use template variables.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Appends values to fields in each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

Set the plugin type to `processor_appender`.

| Parameter | Type | Required | Parameter reference |
| ---------- | ------ | -------- | ------------------------------------------------------------------------------ |
| Type | string | Yes | Set to `processor_appender`. |
| Key | string | Yes | Name of the destination field. |
| Value | string | Yes | Value to append. See the template variables below. |
| SortLabels | bool | No | Disabled by default. When enabled, sorts pipe-separated entries in the `key#$#value` format by label name and skips entries with a different format. |
| Platform | string | No | Cloud metadata source. Uses simulated values (`mock`) by default. Use `alibaba_cloud_ecs` on Alibaba Cloud ECS or `auto` for automatic detection. |
| ReadOnce | bool | No | Defaults to `false`. Set to `true` to read mutable properties such as the instance name, VPC, vSwitch, and inbound and outbound bandwidth only at initialization. |

| Template | Description | Example substitution |
| -------------- | --------------------------------- | --------------------------------------------------- |
| `{{__ip__}}` | LoongCollector IP address | 10.112.31.40 |
| `{{__host__}}` | LoongCollector hostname | loongcollector-ds-xdfaf |
| `{{$xxxx}}` | A leading `$` references an environment variable. | With the environment variable `key=value`, `{{$key}}` expands to value. |
| `{{__cloud_instance_id__}}` | Cloud instance ID. See [cloud metadata tags](processor-cloudmeta.md#supported-metadata-tags) for region, zone, and other variables. Custom instance tag placeholders are unsupported. | i-example |

## Example

Append host-specific values to `__labels__`.

* Input

```json
{"__labels__": "a#$#b"}
```

* Configuration

```yaml
processors:
  - Type: processor_appender
    Key: "__labels__"
    Value: "|host#$#{{__host__}}|ip#$#{{__ip__}}"
```

* Expected output

```json
{"__labels__": "a#$#b|host#$#david|ip#$#30.40.60.150"}
```
