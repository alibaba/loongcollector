# Map field values

## Overview

`processor_dict_map` maps a field value using a lookup table.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Maps field values in each log event. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type | Required | Parameter reference |
| ------------- | ------ | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Type | string | Yes | Set to `processor_dict_map`. |
| DictFilePath | string | No | Local CSV file with exactly two columns per row, the source value followed by the destination value. Use commas as delimiters and double quotes for quoting. Omit the header. A source value cannot map to different destination values. |
| MapDict | map[string]string | No | Inline mapping. Specify this option, `DictFilePath`, or both. If both contain data, the plugin still checks the size of `MapDict` but uses only the file mapping. |
| SourceKey | string | Yes | Name of the source field in the log. |
| DestKey | string | No | Destination field name. If omitted or equal to `SourceKey`, a match overwrites the source even when `Mode` is `fill`. |
| HandleMissing | bool | No | Use `Missing` to populate the destination only when the source field is absent. Defaults to `false`. If the source exists but has no dictionary match, the log remains unchanged. |
| Missing | string | No | Value to use for a missing source field. Defaults to `"Unknown"`. |
| Mode | string | No | When the destination differs from the source, `overwrite` (default) replaces an existing destination value. The `fill` mode writes only if the destination field is absent. |
| MaxDictSize | int | No | Defaults to `1000`. An oversized `MapDict` causes initialization to fail. The CSV loop reads up to `MaxDictSize + 1` records and ignores subsequent rows. Check that the record count is within the configured limit before loading the file. |

## Examples

### Collection configuration

The following snippet assumes structured logs with an `_ip_` field. Supply at least one of `DictFilePath` and `MapDict`. When both are set, the file takes precedence.

```yaml
processors:
  - Type: processor_dict_map
    SourceKey: _ip_
    DestKey: _processed_ip_
    DictFilePath: /home/ipExample.csv
    Mode: overwrite
    HandleMissing: true
    Missing: "Not Detected"
```

### Example dictionary file

Save the following content in a UTF-8 file at `/home/ipExample.csv` and grant the collector read access. Each row contains the original value followed by the mapped value. Omit the header. Keep the file outside the installation directory to prevent overwrites during upgrades.

```csv
"127.0.0.1","localhost"
"192.168.0.1","gateway"
```

### Example log processing

The three logs below show a dictionary match, a missing dictionary entry, and a missing source field, respectively.

```json
{"_ip_":"192.168.0.1","Index":"1"}
{"_ip_":"192.0.2.1","Index":"2"}
{"Index":"3"}
```

### Expected output

```json
{"_ip_":"192.168.0.1","Index":"1","_processed_ip_":"gateway"}
{"_ip_":"192.0.2.1","Index":"2"}
{"Index":"3","_processed_ip_":"Not Detected"}
```

`HandleMissing` applies only when the source field is absent. If the field exists but its value has no dictionary entry, the plugin leaves `Missing` unused.
