# Plugin documentation guidelines

Plugin documentation should help readers decide whether a plugin fits their needs, configure it independently, and verify the pipeline with observable results.

## Formatting guidelines

### Page content

#### File names

For new pages, replace underscores in the plugin's `Type` with hyphens. For example, `metric_mock` maps to `docs/cn/plugins/input/extended/metric-mock.md`. Use the same relative path under `docs/en`. Keep existing paths when updating pages.

#### Title

Use a clear plugin name in Chinese. Keep the corresponding product names and technical terms in English titles.

#### Overview

Give the exact `Type`, describe the use case, and link to the source. List event types, operating systems, external dependencies, and permissions. See the [plugin overview](../../../plugins/overview.md#event-support) for the symbols and columns in the event support table.

#### Version requirements

State the plugin's [stability level](../../../plugins/stability-level.md). Check [release history](https://github.com/alibaba/loongcollector/releases) and the source for the corresponding version to verify the minimum version for the example. If a parameter appeared later than the plugin, specify its version separately. Identify branch-only features by branch name, then replace that note with the verified version after release.

#### Configuration parameters

1. For each parameter, document the exact spelling and case, type, required conditions, default, and meaning. Include nested objects, array element types, and map key and value types.
2. Distinguish a missing default, an inherited global value, an empty string `""`, an empty array `[]`, and an empty map `{}`. Specify numbers and units for durations, sizes, and rates.
3. List enum values, legal ranges, mutually exclusive options, activation conditions, and failure behavior. Keep external service credentials out of examples.

#### Examples

List prerequisites, a complete collection configuration, steps to generate input, and expected results in that order. Label configuration blocks `yaml` and command blocks `bash`. Write one object per line for NDJSON input. For output, you can separate objects with blank lines in one `json` block. State whether the example omits fields or displays debug bytes as text.

#### References

See [metric_mock](../../../plugins/input/extended/metric-mock.md) and [service_journal](../../../plugins/input/extended/service-journal.md).

### Index pages

Keep links, order, and event support consistent across the plugin category page, `plugins/overview.md`, and `SUMMARY.md` in each language. Run the following checks at the repository root with Python 3 and PyYAML.

```bash
python3 scripts/check_docs_cn_relative_links.py
python3 scripts/validate_docs_cn_plugin_samples.py
```

These scripts check relative links and plugin example syntax in the Chinese documentation. Also load the configuration and verify the output.

## Documentation template

This example uses `metric_mock`. The template contains absolute links. When writing the plugin page, you can replace them with paths relative to that page.

````markdown
# Mock metrics for debugging

## Overview

`metric_mock` generates mock metrics at regular intervals to test processing, aggregation, and output settings. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/input/mock/input_mock.go)

## Event support

See [Event support](https://github.com/alibaba/loongcollector/blob/main/docs/en/plugins/overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## Stability

[Stable](https://github.com/alibaba/loongcollector/blob/main/docs/en/plugins/stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required, no default | Set to `metric_mock`. |
| GroupMeta | map[string]string, `{}` | Event group metadata for downstream aggregation or filtering. |
| GroupTags | map[string]string, `{}` | Event group tags. |
| IntervalMs | int, inherited from global settings | Metric generation interval in milliseconds. |
| Tags | map[string]string, `{}` | Event tags for each metric. |
| Fields | map[string]any, `{}` | Custom fields for the multivalue metric. Supports numbers, booleans, and strings. |
| Index | int64, `0` | Initial counter value. The first output is `Index + 1`. |

## Examples

Each collection emits a single-value counter `single_metrics_mock` and a multivalue metric `multi_values_metrics_mock` containing `Index` and the configured fields. The following configuration increments from `Index: 100` and prints events to stdout. To simulate logs, use [`service_mock`](https://github.com/alibaba/loongcollector/blob/main/docs/en/plugins/input/extended/service-mock.md).

```yaml
enable: true
inputs:
  - Type: metric_mock
    Index: 100
    Tags:
      service: example
    Fields:
      temperature: 20.5
      healthy: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

The first collection produces the output below. Only relevant fields are shown. The counter increases by 1 after each collection and starts from the configured value when the plugin instance is recreated.

```json
{"name":"single_metrics_mock","tags":{"service":"example"},"metricType":"Counter","value":101}

{"name":"multi_values_metrics_mock","tags":{"service":"example"},"metricType":"Untyped","values":{"temperature":20.5,"Index":101,"healthy":true}}
```
````
