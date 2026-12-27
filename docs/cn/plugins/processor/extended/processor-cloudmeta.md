# 添加云资产信息

## 简介

`processor_cloud_meta` 将云实例的元数据添加到事件组标签，供下游插件读取。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

> 将云资产元数据加入 PipelineEventGroup 的 Tag（对所有事件类型生效），事件本身透传不修改。

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.4.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `processor_cloud_meta`。 |
| Metadata | string 数组 | 是 | 要添加的元信息标签列表，不能留空。 |
| Platform | string | 否 | 默认 `auto` 自动探测云平台。`alibaba_cloud_ecs` 指定阿里云 ECS，`mock` 生成测试数据。未找到支持的平台时，事件仍会继续传递。 |
| RenameMetadata | map[string]string | 否 | 将元信息标签名映射为输出标签名，未指定的标签沿用原名。 |
| ReadOnce | bool | 否 | 设为 `true` 时只读取一次。默认 `false`，有事件经过时两次读取至少间隔一秒。 |

## 支持元信息标签

| 标签 | 说明 |
|---------------------------|------------------------------------------------------------------------------------------|
| `__cloud_instance_id__` | 云服务器实例 ID |
| `__cloud_instance_name__` | 云服务器实例名 |
| `__cloud_zone__` | 云服务器实例所在可用区 |
| `__cloud_region__` | 云服务器实例所在地域 |
| `__cloud_instance_type__` | 云服务器实例规格 |
| `__cloud_vswitch_id__` | 云服务器实例所属交换机 ID |
| `__cloud_vpc_id__` | 云服务器实例所属 VPC 的 ID |
| `__cloud_image_id__` | 云服务器实例镜像 ID |
| `__cloud_max_ingress__` | 云服务器实例最大内网入带宽 |
| `__cloud_max_egress__` | 云服务器实例最大内网出带宽 |
| `__cloud_instance_tags__` | 自定义实例标签的前缀。实例标签 `team=ops` 在前缀重命名为 `cloud` 后输出为 `cloud_team=ops`。 |

## JSONPath 兼容性

`JSONPath` 仅为兼容旧配置保留。当前插件不修改 JSON 字段。若下游依赖这些信息，请读取事件组标签，并确认发送插件会保留这些标签。

## 样例

下列示例均使用 `mock`，无需连接云平台。设置 `flusher_stdout.Tags: true` 后，在含 `[Event]` 的组信息行中查看标签。每个示例生成两条日志，下文仅展示一条的相关字段，字节内容按文本展示。

### 普通文本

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

组标签中应出现 `instance_id_name:id_xxx` 和 `instance_tag_prefix_tag_key:tag_val`。日志正文保持不变。

```json
{"content":"abc"}
```

### JSON 文本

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

组标签中应出现 `zone:zone_xxx`。`content` 中的对象保持不变。

```json
{"content":"{\"a\":{\"b\":{}}}"}
```
