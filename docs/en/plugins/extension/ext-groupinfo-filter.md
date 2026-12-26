# GroupInfoFilter flush interceptor

## Overview

`ext_groupinfo_filter` implements the [FlushInterceptor interface](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/flush_interceptor.go). The [HTTP flusher](../flusher/extended/flusher-http.md) uses it to filter event groups before sending.

## Event support

See [Event support](../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| Filter by group | Filter by group | Filter by group |

## Stability

[Alpha](../stability-level.md)

## Recommended version

* Use iLogtail v1.5.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
|-------|-----------------------|------|------------------------------------|
| Tags | map[string]Condition | No | Filter by event group tags. Each key is a tag name and the value is a match condition. |
| Metas | map[string]Condition | No | Filter by event group metadata. Each key identifies a metadata field and the value is a match condition. |

With no conditions, all groups pass. Each condition applies to one group tag or metadata key. A group must meet every condition to pass. Missing keys are treated as empty strings. To match the entire value, anchor the regular expression with `^` and `$`.

**Condition** has the following fields.

| Field | Type | Required | Description |
|---------|---------|------|---------------------------|
| Pattern | string | Yes | Regular expression to match the value. An empty expression matches any value, including a missing key. |
| Reverse | bool | No | Defaults to `false`. Set to `true` to keep groups that do not match `Pattern`. |

## Examples

Run a service on local port 8086 that records POST bodies and returns HTTP 200. The two `metric_mock` inputs generate groups with `tag1` and `tag2` respectively. Configure the conditions under `FlushInterceptor.Options` and verify that `/write` receives only the group with `tag1=tag1`.

```yaml
enable: true
inputs:
  - Type: metric_mock
    GroupMeta:
      meta1: meta1
    GroupTags:
      tag1: tag1
  - Type: metric_mock
    GroupMeta:
      meta2: meta2
    GroupTags:
      tag2: tag2
flushers:
  - Type: flusher_http
    RemoteURL: "http://127.0.0.1:8086/write"
    Convert:
      Protocol: custom_single
      Encoding: json
    FlushInterceptor:
      Type: ext_groupinfo_filter
      Options:
        Tags:
          tag1:
            Pattern: '^tag1$'
```

## Using named extensions

To use several instances of the same extension in a pipeline, give each one a unique `type/name` and use the full name in references.

The following example declares `ext_groupinfo_filter/tag1` and `ext_groupinfo_filter/tag2` in `extensions`. Each flusher references the full name of its extension. Check the data received at `/write_select_tag1` and `/write_select_tag2`. Each endpoint should receive only its own group.

```yaml
enable: true
inputs:
  - Type: metric_mock
    GroupMeta:
      meta1: meta1
    GroupTags:
      tag1: tag1
  - Type: metric_mock
    GroupMeta:
      meta2: meta2
    GroupTags:
      tag2: tag2
flushers:
  - Type: flusher_http
    RemoteURL: "http://127.0.0.1:8086/write_select_tag1"
    Convert:
      Protocol: custom_single
      Encoding: json
    FlushInterceptor:
      Type: ext_groupinfo_filter/tag1
  - Type: flusher_http
    RemoteURL: "http://127.0.0.1:8086/write_select_tag2"
    Convert:
      Protocol: custom_single
      Encoding: json
    FlushInterceptor:
      Type: ext_groupinfo_filter/tag2
extensions:
  - Type: ext_groupinfo_filter/tag1
    Tags:
      tag1:
        Pattern: '^tag1$'
  - Type: ext_groupinfo_filter/tag2
    Tags:
      tag2:
        Pattern: '^tag2$'
```
