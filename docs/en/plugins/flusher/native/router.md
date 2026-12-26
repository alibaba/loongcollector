# Routing

## Overview

Use `Match` to send an entire event group to one or more flushers based on event type or group tag. Every matching branch receives the group. If no conditions match and no unconditional output exists, the group is not delivered.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Restrictions

Routing is available only in all-native pipelines. Omit `Match` if you use any Go input, processor or flusher. Put each match rule in its flusher and omit the top-level `router`.

Set `Match` explicitly on each flusher where possible. A flusher without `Match` receives every event group. If you mix the two forms, list all conditional outputs first, followed by all unconditional outputs. Placing unconditional outputs first can cause the [current router](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/route/Router.cpp) to send a matched group to the wrong branch, resulting in duplicates or missing records. Verify counts and content at every destination before deployment.

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | enum | Yes | / | `event_type` or `tag`. |

* `Type: event_type` checks the type of the first event in a group and sends the whole group on a match. Unparsed file data may still be a raw event and fail to match `Value: log`. To route by log type, use a native parser to create log events first.

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Value | enum | Yes | / | `log` for logs, `metric` for metrics or `trace` for spans. |

* `Type: tag` matches an event group tag. It ignores log body fields with the same name.

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Key | string | Yes | / | Group tag name. |
| Value | string | Yes | / | Exact value to match against the specified group tag. |
| DiscardingTag | bool | No | false | Remove this key from the matching branch's group tags. Other branches can retain it. |

## Examples

**Local verification**

On an isolated test host, create an empty writable directory `/tmp/loongcollector-route-demo` accessible only to your user. Create an empty file named `app.log` and load the following configuration. The first branch matches logs by type. The second matches the file path and removes the path tag on delivery.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-route-demo/app.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '(.+)'
    Keys: [message]
flushers:
  - Type: flusher_file
    FilePath: /tmp/loongcollector-route-demo/by-type.jsonl
    Match:
      Type: event_type
      Value: log
  - Type: flusher_file
    FilePath: /tmp/loongcollector-route-demo/by-path.jsonl
    Match:
      Type: tag
      Key: __path__
      Value: /tmp/loongcollector-route-demo/app.log
      DiscardingTag: true
```

```bash
printf '%s\n' 'route-docs-check' >> /tmp/loongcollector-route-demo/app.log
```

Wait for the files to flush. Each output file should contain one record with `message` set to `route-docs-check`. Only `by-type.jsonl` should retain `__path__`. Both files are outside the input pattern to prevent a collection loop.

**Routing by Kubernetes namespace**

Deploy in Kubernetes, enable container discovery and verify that group tags include `_namespace_`. The example collects `/home/test-log/*.log` inside containers. It sends logs from the `default` and `test` namespaces to `test_logstore_1` and `test_logstore_2` respectively. Logs from other namespaces are skipped. Use your own region, endpoint, project and Logstores. Follow the [SLS flusher guide](flusher-sls.md) to configure credentials with write access.

```yaml
enable: true
inputs:
  - Type: input_file
    EnableContainerDiscovery: true
    FilePaths:
      - /home/test-log/*.log
flushers:
  - Type: flusher_sls
    Region: cn-hangzhou
    Endpoint: cn-hangzhou.log.aliyuncs.com
    Project: test-project
    Logstore: test_logstore_1
    Match:
      Type: tag
      Key: _namespace_
      Value: default
  - Type: flusher_sls
    Region: cn-hangzhou
    Endpoint: cn-hangzhou.log.aliyuncs.com
    Project: test-project
    Logstore: test_logstore_2
    Match:
      Type: tag
      Key: _namespace_
      Value: test
```
