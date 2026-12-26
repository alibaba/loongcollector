# 字段追加

## 简介

`processor_appender` 插件可为指定字段（可以不存在）追加特定的值，且支持模板参数。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件追加字段，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

插件类型（type）为 `processor_appender`。

| 参数 | 类型 | 是否必选 | 参数说明 |
| ---------- | ------ | -------- | ------------------------------------------------------------------------------ |
| Type | string | 是 | 插件类型，固定为 `processor_appender`。 |
| Key | string | 是 | Key 名称。 |
| Value | string | 是 | Value 值，该值支持模板参数替换，具体模板取值参考下表。 |
| SortLabels | bool | 否 | 默认关闭。打开后，按标签名排序采用 `key#$#value` 格式、用竖线分隔的日志字段，忽略格式不符的项。 |
| Platform | string | 否 | 云元数据来源。默认使用模拟值 `mock`。在阿里云 ECS 上使用 `alibaba_cloud_ecs`，也可用 `auto` 自动探测。 |
| ReadOnce | bool | 否 | 默认 `false`。设为 `true` 后只在初始化时读取实例名称、VPC、交换机及出入带宽等可变属性。 |

| 模板 | 说明 | 替换示例 |
| -------------- | --------------------------------- | --------------------------------------------------- |
| `{{__ip__}}` | 替换为 LoongCollector 的 IP 地址 | 10.112.31.40 |
| `{{__host__}}` | 替换为 LoongCollector 的主机名 | loongcollector-ds-xdfaf |
| `{{$xxxx}}` | 以 `$` 开头则会替换为环境变量的取值 | 例如存在环境变量 `key=value`，则 `{{$key}}` 为 value |
| `{{__cloud_instance_id__}}` | 云实例 ID。区域、可用区等其他占位符见[云元信息标签](processor-cloudmeta.md#支持元信息标签)，不支持实例自定义标签占位符。 | i-example |

## 示例

为 `__labels__` 追加一些本机特有的值：

* 输入

```json
{"__labels__": "a#$#b"}
```

* 配置详情

```yaml
processors:
  - Type: processor_appender
    Key: "__labels__"
    Value: "|host#$#{{__host__}}|ip#$#{{__ip__}}"
```

* 配置后结果

```json
{"__labels__": "a#$#b|host#$#david|ip#$#30.40.60.150"}
```
