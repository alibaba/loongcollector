# Loki

## 简介

`flusher_loki` 将每条记录转成 JSON 日志行，使用 Snappy 压缩的 Protobuf 请求发送至 [Loki 的推送接口](https://grafana.com/docs/loki/latest/reference/loki-http-api/)。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 日志记录 | 日志记录 |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.5.0 及以上

## 配置参数

| 参数 | 类型 | 是否必填 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `flusher_loki`。 |
| URL | string | 是 | 完整的推送 URL，包括路径 `/loki/api/v1/push`。 |
| TenantID | string | 否 | 租户 ID。单租户模式留空。 |
| Convert | object | 否 | 日志行的转换配置。 |
| Convert.Protocol | string | 否 | `custom_single`（默认）或 `custom_single_flatten`。 |
| Convert.Encoding | string | 否 | 使用默认值 `json`。 |
| Convert.TagFieldsRename | map[string]string | 否 | 将原始标签名映射为新名称，空字符串表示删除该标签。 |
| Convert.ProtocolFieldsRename | map[string]string | 否 | 重命名 `contents`、`tags`、`time`。平铺模式下仅 `time` 生效。 |
| Convert.OnlyContents | bool | 否 | 默认为 `false`。设为 `true` 时，`custom_single_flatten` 不写入标签，仍写入时间。 |
| MaxMessageWait | int64 | 否 | 发送一个批次前的最长等待时间，默认 1000000000 纳秒（1 秒）。 |
| MaxMessageBytes | int | 否 | 批次大小阈值，单位为字节，必须大于 0，默认 1048576。 |
| Timeout | int64 | 否 | 请求超时时间，默认 10000000000 纳秒（10 秒）。 |
| MinBackoff | int64 | 否 | 最短退避时间，默认 500000000 纳秒（500 毫秒）。 |
| MaxBackoff | int64 | 否 | 最长退避时间，默认 300000000000 纳秒（5 分钟）。 |
| MaxRetries | int | 否 | 最大重试次数，默认 10。 |
| DynamicLabels | []string | 与 StaticLabels 至少选一项 | 从正文或标签提取的字段名列表。 |
| StaticLabels | map[string]string | 与 DynamicLabels 至少选一项 | 应用于所有日志流的静态标签。 |

`ClientConfig` 是保留字段，当前发送路径未读取该配置。不要依赖它设置认证信息或证书。时间参数使用整数纳秒。

## 样例

以下示例假设本地单租户 Loki 在 `127.0.0.1:3100` 接收请求。每次只加载一份配置，再追加对应的测试行。远程服务请使用 HTTPS。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-loki-static.log
flushers:
  - Type: flusher_loki
    URL: http://127.0.0.1:3100/loki/api/v1/push
    StaticLabels:
      source: loongcollector
    MaxMessageWait: 1000000000
    Timeout: 10000000000
```

```bash
printf '%s\n' 'loki test' >> /tmp/loongcollector-loki-static.log
```

在 Grafana 中选择对应的 Loki 数据源，将查询时间范围调整到采集时刻，执行以下 LogQL 查询。

```plain
{source="loongcollector"} |= "loki test"
```

## 进阶配置

以下示例使用 `processor_regex` 提取日志时间、级别、应用、线程、类和消息。示例只将 `log_time` 保存为文本，事件时间仍为采集时间。写入 Loki 的日志行包含以下字段，省略了标签和采集时间。

```json
{
  "contents": {
    "log_time": "2026-06-01 10:19:23.684",
    "level": "ERROR",
    "application": "orders",
    "thread": "worker-1",
    "class": "com.example.Controller",
    "message": "order failed"
  }
}
```

### 动态 Label

用 `content.application` 提取正文中的应用名。插件移除 `content.` 前缀后，使用 `application` 作为标签名。每组不同的标签值都会产生独立的日志流，建议选择应用名、部署环境等[取值较少的字段](https://grafana.com/docs/loki/latest/get-started/labels/cardinality/)，避免使用请求 ID。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-loki-dynamic.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\S+ \S+) (\w+) \[([^\]]+)\] \[([^\]]+)\] (\S+) : (.*)$'
    Keys: [log_time, level, application, thread, class, message]
flushers:
  - Type: flusher_loki
    URL: http://127.0.0.1:3100/loki/api/v1/push
    StaticLabels:
      source: loongcollector
    DynamicLabels:
      - content.application
```

```bash
printf '%s\n' '2026-06-01 10:19:23.684 ERROR [orders] [worker-1] com.example.Controller : order failed' >> /tmp/loongcollector-loki-dynamic.log
```

查询 `{source="loongcollector", application="orders"}` 应返回包含 `order failed` 的日志。

### tag 重命名

用 `tag.` 读取事件组标签。下面先把 `__hostname__` 重命名为 `collector_host`，再用新名称生成 Loki 标签。标签名建议只使用字母、数字和下划线，且不要以数字开头。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-loki-rename.log
flushers:
  - Type: flusher_loki
    URL: http://127.0.0.1:3100/loki/api/v1/push
    StaticLabels:
      source: loongcollector
    DynamicLabels:
      - tag.collector_host
    Convert:
      TagFieldsRename:
        __hostname__: collector_host
```

```bash
printf '%s\n' 'loki test' >> /tmp/loongcollector-loki-rename.log
```

执行 `{source="loongcollector", collector_host=~".+"}` 查询，检查返回的主机名。若没有匹配结果，请先确认原始事件组中存在 `__hostname__`。
