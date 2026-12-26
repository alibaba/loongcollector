# GroupInfoFilter FlushInterceptor 扩展

## 简介

`ext_groupinfo_filter` 实现 [FlushInterceptor 接口](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/flush_interceptor.go)，供 [HTTP 输出插件](../flusher/extended/flusher-http.md)在发送前按组筛选事件。

## 事件能力

列含义见 [概览 · 事件能力列说明](../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| 按组筛选 | 按组筛选 | 按组筛选 |

## 版本

[Alpha](../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.5.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
|-------|-----------------------|------|------------------------------------|
| Tags | map[string]Condition | 否 | 按事件组标签筛选。键为标签名，值为匹配条件。 |
| Metas | map[string]Condition | 否 | 按事件组元数据筛选。键为元数据名，值为匹配条件。 |

未设置条件时放行所有组。每个条件作用于一个组标签或元数据键，所有条件都满足才会发送该组。缺失键按空字符串匹配。要精确匹配值，请在正则表达式两端加上 `^` 和 `$`。

**Condition** 包含以下字段。

| 字段 | 类型 | 是否必填 | 说明 |
|---------|---------|------|---------------------------|
| Pattern | string | 是 | 匹配值的正则表达式。若为空字符串，会匹配任意值，包括缺失键。 |
| Reverse | bool | 否 | 默认为 `false`。设为 `true` 时保留不匹配 `Pattern` 的组。 |

## 样例

先在本机 8086 端口准备一个记录 POST 请求正文并返回 HTTP 200 的服务。以下两个 `metric_mock` 输入分别生成带 `tag1` 和 `tag2` 的组。把条件放在 `FlushInterceptor.Options` 下，检查 `/write` 收到的记录只包含 `tag1=tag1` 这组数据。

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

## 使用命名扩展

同一条流水线内需要配置多个同类型扩展时，用 `类型/名称` 区分实例，在引用处填写相同的全名。

下例在 `extensions` 中分别声明 `ext_groupinfo_filter/tag1` 和 `ext_groupinfo_filter/tag2`。两个输出分别引用对应的全名。请检查 `/write_select_tag1` 和 `/write_select_tag2` 收到的数据，确认每个地址只收到对应的组。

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
