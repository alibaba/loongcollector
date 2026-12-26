# ODPS / MaxCompute

## Overview

The `flusher_aliyun_odps` flusher writes processed data to Alibaba Cloud MaxCompute through ODPS Tunnel.

[Source code in flusher_odps.go](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/odps/flusher_odps.go)

This configuration uses the Go event pipeline. See [Collection configuration](../../../configuration/collection-config.md) for the pipeline structure.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | As log records | As log records |

The plugin converts metrics and spans into structured fields before writing them. The fields must match the target table schema.

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.4.4 or later.

## Configuration parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| Type | string | Yes | None | Set to `flusher_aliyun_odps`. |
| Endpoint | string | Yes | None | MaxCompute endpoint, including the scheme and API path. |
| AccessKeyID | string | Yes | None | AccessKey ID for the target project. |
| AccessKeySecret | string | Yes | None | AccessKey secret paired with `AccessKeyID`. |
| SecurityToken | string | No | Empty | Security token for temporary STS credentials. Set it together with the temporary `AccessKeyID` and `AccessKeySecret`. Omit it for a long-term AccessKey pair. |
| ProjectName | string | Yes | None | Name of the target MaxCompute project. |
| SchemaName | string | No | Empty | Schema containing the target table. Omit to keep the SDK's default schema. |
| TableName | string | Yes | None | Target table name. |
| PartitionConfig | string | No | Empty | Destination partition expression. Leave empty for an unpartitioned table. Required for partitioned tables. Supports fixed values, time placeholders and data field placeholders as described below. |
| TimeRange | int | No | `15` | Time partition interval in minutes. When `PartitionConfig` is nonempty, this must be at least `15` and a multiple of `15`. Ignored for unpartitioned tables. |

## Usage

Create the table first. The plugin reads its schema, looks up event fields by column name and converts values to the destination types. Columns without matching fields receive `NULL`. Extra input fields are ignored. Log field values must be strings or byte sequences. For example, the file collection example below can write to a table with a string column named `content`.

The plugin reads credentials at initialization and does not renew them automatically. With STS, update both the temporary AccessKey pair and the security token before they expire. If you pass credentials through environment variables, restart the process with the updated environment. Changing variables in the original shell does not affect a running collector. Runtime logs may contain the expanded configuration. Restrict access and redact secrets before sharing logs.

### Unpartitioned tables

Omit `PartitionConfig` to create a Tunnel upload session without partition keys. There is no need to set `TimeRange`.

### Partitioned tables

Set `PartitionConfig` to an expression such as `ds={{%Y%m%d}},hh={{%H}},mm={{%M}}`. Partition column names must match the table. You can combine the following forms.

| Syntax | Meaning | Example |
| --- | --- | --- |
| Fixed value | Use the literal partition value from the configuration. | `region=cn_hangzhou` |
| Time placeholder | Derive the partition value from the event timestamp. | `ds={{%Y%m%d}},hh={{%H}},mm={{%M}}` |
| Data field placeholder | Read the corresponding field from the processed event. | `region={{region}}` |

The time placeholders `%Y`, `%m`, `%d`, `%H` and `%M` represent the year, month, day, hour and minute. The plugin rounds the event's Unix timestamp in seconds down to a multiple of `TimeRange × 60` seconds, then formats the partition value in the collector's local time zone. Use a consistent time zone on all nodes. For example, with `TimeRange: 15`, the minute partition for `15:17:23` is `15`.

Prepare fields referenced by placeholders before delivery. For example, `ds={{%Y%m%d}},region={{region}}` uses both the event date and the `region` field. The plugin inserts the field value directly and substitutes an empty string for a missing field. Validate the format and range of each value in advance. Avoid high-cardinality fields such as request IDs.

If the partition does not exist, the plugin requests its creation when opening the Tunnel session. Check that the account has the required permissions.

## Examples

Replace `Endpoint` and the project and table names with your own values. Set `ODPS_ACCESS_KEY_ID` and `ODPS_ACCESS_KEY_SECRET` before starting LoongCollector. For STS, add `SecurityToken: "${ODPS_SECURITY_TOKEN}"` to the same flusher and set the corresponding environment variable.

### Basic configuration for an unpartitioned table

Collect all files under `/home/test-log/` whose names match `*.log` and write the results to an unpartitioned table.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
flushers:
  - Type: flusher_aliyun_odps
    Endpoint: https://maxcompute.example.com/api
    AccessKeyID: "${ODPS_ACCESS_KEY_ID}"
    AccessKeySecret: "${ODPS_ACCESS_KEY_SECRET}"
    ProjectName: example_project
    TableName: example_table
```

### Partition settings

Write to a table partitioned by `ds`, `hh` and `mm`. Generate partition values from event timestamps in 15-minute intervals.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/*.log
flushers:
  - Type: flusher_aliyun_odps
    Endpoint: https://maxcompute.example.com/api
    AccessKeyID: "${ODPS_ACCESS_KEY_ID}"
    AccessKeySecret: "${ODPS_ACCESS_KEY_SECRET}"
    ProjectName: example_project
    SchemaName: example_schema
    TableName: example_partitioned_table
    PartitionConfig: "ds={{%Y%m%d}},hh={{%H}},mm={{%M}}"
    TimeRange: 15
```
