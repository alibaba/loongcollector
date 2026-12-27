# Group by event group metadata

## Overview

`aggregator_metadata_group` regroups events by event group metadata. It combines events only when the destination Logstore, group tags and selected metadata values all match.

## Event support

See [Event support](../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Alpha](../stability-level.md)

## Recommended version

* Use iLogtail v1.4.0 or later.

## Configuration parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| Type | string | Yes | Set to `aggregator_metadata_group`. |
| GroupMetadataKeys | string array | No | Metadata keys to group by and retain. Defaults to an empty list. With an empty list, output groups retain no metadata. |
| GroupMaxEventLength | int | No | Maximum number of events per group. Must be a positive integer. Defaults to 1024. |
| GroupMaxByteLength | int | No | Maximum total size in bytes of byte array events per group. Must be a positive integer. Defaults to 3145728 (3 MiB). Other event types count only toward the event limit. |
| DropOversizeEvent | bool | No | Whether to drop an individual byte array event that exceeds the byte limit. Defaults to `true`. |

## Examples

Start an HTTP server that accepts POST requests on local port `8086`. Load the configuration below before sending test requests. `service_http_server` stores the `db` query parameter in group metadata. The aggregator retains this key, and `flusher_http` uses it to build the destination URL `/write?db=mydb`. This example joins request bodies in each group with a newline.

* Input

```bash
curl --request POST 'http://127.0.0.1:12345?db=mydb' --data 'test,host=server01,region=cn value=0.1'
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: service_http_server
    Format: raw
    Address: "http://127.0.0.1:12345"
    QueryParams:
      - db
aggregators:
  - Type: aggregator_metadata_group
    GroupMetadataKeys:
      - db
flushers:
  - Type: flusher_http
    RemoteURL: "http://127.0.0.1:8086/write"
    Query:
      db: "%{metadata.db}"
    Convert:
      Protocol: raw
      Encoding: custom
      Separator: "\n"
```
