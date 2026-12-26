# 按事件组元数据聚合

## 简介

`aggregator_metadata_group` 根据事件组元数据重新分组。只有目标 Logstore、组标签和指定的元数据值均相同的事件才会合并。

## 事件能力

列含义见 [概览 · 事件能力列说明](../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## 版本

[Alpha](../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.4.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `aggregator_metadata_group`。 |
| GroupMetadataKeys | string 数组 | 否 | 用于分组并保留的元数据键，默认为空。为空时输出组不保留元数据。 |
| GroupMaxEventLength | int | 否 | 每组允许的最大事件数，必须为正整数，默认 1024。 |
| GroupMaxByteLength | int | 否 | 每组字节数组事件的字节数上限，必须为正整数，默认 3145728（3 MiB）。其他事件只计条数。 |
| DropOversizeEvent | bool | 否 | 单个字节数组事件超过上述字节数上限时是否丢弃，默认 `true`。 |

## 样例

在本机 `8086` 端口准备一个可接收 POST 请求的 HTTP 服务。加载下方采集配置后，再发送测试请求。`service_http_server` 将查询参数 `db` 放入组元数据。聚合器保留此键，`flusher_http` 用它构造目标地址 `/write?db=mydb`。这里用换行符拼接同一组中的多个请求体。

* 输入

```bash
curl --request POST 'http://127.0.0.1:12345?db=mydb' --data 'test,host=server01,region=cn value=0.1'
```

* 采集配置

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
