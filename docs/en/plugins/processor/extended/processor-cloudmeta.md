# Add cloud resource metadata

## Overview

`processor_cloud_meta` adds cloud instance metadata to event group tags for downstream plugins.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

> Adds cloud metadata to PipelineEventGroup tags for all event types. The events themselves pass through unchanged.

## Stability

[Alpha](../../stability-level.md)

## Recommended version

* Use iLogtail v1.4.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `processor_cloud_meta`. |
| Metadata | string array | Yes | Nonempty list of metadata tags to add. |
| Platform | string | No | The default `auto` detects the cloud platform. Use `alibaba_cloud_ecs` for Alibaba Cloud ECS or `mock` for test data. Events continue through the pipeline even if no supported platform is detected. |
| RenameMetadata | map[string]string | No | Map metadata tag names to output tag names. Other tags retain their original names. |
| ReadOnce | bool | No | Set to `true` to read metadata once. With the default `false`, reads are at least one second apart while events flow through the processor. |

## Supported metadata tags

| Tags | Description |
|---------------------------|------------------------------------------------------------------------------------------|
| `__cloud_instance_id__` | Cloud instance ID |
| `__cloud_instance_name__` | Instance name |
| `__cloud_zone__` | Availability zone |
| `__cloud_region__` | Region |
| `__cloud_instance_type__` | Instance type |
| `__cloud_vswitch_id__` | vSwitch ID |
| `__cloud_vpc_id__` | VPC ID |
| `__cloud_image_id__` | Image ID |
| `__cloud_max_ingress__` | Maximum inbound bandwidth on the private network |
| `__cloud_max_egress__` | Maximum outbound bandwidth on the private network |
| `__cloud_instance_tags__` | Prefix for custom instance tags. If you rename the prefix to `cloud`, the instance tag `team=ops` appears as `cloud_team=ops`. |

## JSONPath compatibility

`JSONPath` is retained only for older configurations. The current plugin leaves JSON fields unchanged. Read the metadata from event group tags and verify that your flusher preserves them.

## Examples

The examples use `mock` and require no cloud connection. Set `flusher_stdout.Tags: true` and look for the tags on the group information line containing `[Event]`. Each example generates two logs. The excerpts show relevant fields from one log and display raw bytes as text.

### Plain text

```yaml
enable: true
inputs:
  - Type: service_mock
    LogsPerSecond: 1
    MaxLogCount: 2
    Fields:
      content: "abc"
processors:
  - Type: processor_cloud_meta
    Platform: mock
    Metadata: [__cloud_instance_id__, __cloud_instance_tags__]
    RenameMetadata:
      __cloud_instance_id__: instance_id_name
      __cloud_instance_tags__: instance_tag_prefix
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

The group tags should include `instance_id_name:id_xxx` and `instance_tag_prefix_tag_key:tag_val`. The log body stays unchanged.

```json
{"content":"abc"}
```

### JSON text

```yaml
enable: true
inputs:
  - Type: service_mock
    LogsPerSecond: 1
    MaxLogCount: 2
    Fields:
      content: '{"a":{"b":{}}}'
processors:
  - Type: processor_cloud_meta
    Platform: mock
    Metadata: [__cloud_zone__]
    RenameMetadata:
      __cloud_zone__: zone
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

The group tags should include `zone:zone_xxx`. The object in `content` stays unchanged.

```json
{"content":"{\"a\":{\"b\":{}}}"}
```
