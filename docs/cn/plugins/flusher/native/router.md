# 路由

## 简介

使用 `Match` 按事件类型或组标签将整个事件组投递给一个或多个输出。所有匹配的分支都会收到该组。没有条件命中且没有无条件输出时，这个组不会被投递。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 限制

仅支持全原生流程。使用 Go 输入、处理或输出插件时不能设置 `Match`。请将匹配规则写在对应的输出插件内，省略顶层 `router`。

建议每个输出都显式设置 `Match`。未配置 `Match` 的输出接收所有事件组。需要混用时，务必先列出所有带条件的输出，再列出所有无条件输出。当前[路由实现](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/route/Router.cpp)在无条件输出排在前面时可能将命中结果投递给错误的分支，造成重复或漏发。上线前请逐个目标核对记录数和内容。

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | enum | 是 | / | `event_type` 或 `tag`。 |

* `Type: event_type` 根据事件组中的第一个事件判断类型，匹配后发送整个组。未解析的文件内容可能仍为原始事件，无法命中 `Value: log`。需要按日志类型路由时，请先使用原生解析插件生成日志事件。

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Value | enum | 是 | / | `log`、`metric` 或 `trace`，分别匹配日志、指标和 Span。 |

* `Type: tag` 按事件组标签匹配。日志正文中的同名字段不参与匹配。

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Key | string | 是 | / | 组标签名。 |
| Value | string | 是 | / | 与指定组标签的值进行精确比较。 |
| DiscardingTag | bool | 否 | false | 命中时从该输出分支的组标签中移除此键，其他分支仍可保留它。 |

## 样例

**本机验证**

在隔离测试机上创建仅当前用户可访问的空目录 `/tmp/loongcollector-route-demo`，确保目录可写。预先创建空文件 `app.log`，然后加载以下配置。第一个分支匹配日志类型，第二个分支匹配文件路径，并在投递时移除该路径标签。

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

等待文件刷新。两个输出文件中应各有一条 `message` 为 `route-docs-check` 的记录。仅 `by-type.jsonl` 中应保留 `__path__`。输出文件不在输入匹配范围内，可避免循环采集。

**按 Kubernetes 命名空间分流**

在 Kubernetes 中部署并启用容器发现，确认组标签包含 `_namespace_`。下例采集容器内 `/home/test-log/*.log`，把 `default` 和 `test` 命名空间的日志分别发送到 `test_logstore_1` 和 `test_logstore_2`，其他命名空间的日志不投递。请替换为自己的地域、端点、项目和日志库，并按 [SLS 输出说明](flusher-sls.md)配置有写入权限的凭证。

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
