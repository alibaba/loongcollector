# Elasticsearch

## 简介

`flusher_elasticsearch` 使用 Elasticsearch 8 客户端，通过 [Bulk API](https://www.elastic.co/docs/api/doc/elasticsearch/operation/operation-bulk) 批量写入文档。请先创建目标索引并授予写权限，或为采集账号配置与目标索引匹配的自动创建权限。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 日志记录 | 日志记录 |

## 版本

[Alpha](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v2.0.0 及以上

## 配置参数

| 参数 | 类型 | 是否必填 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `flusher_elasticsearch`。 |
| Addresses | []string | 是 | 非空的节点 URL 列表，包含协议、主机名和端口。 |
| Index | string | 是 | 目标索引名或动态索引表达式。 |
| Convert | object | 否 | 单条文档的转换配置。 |
| Convert.Protocol | string | 否 | `custom_single`（默认）或 `custom_single_flatten`。 |
| Convert.Encoding | string | 否 | 使用默认值 `json`。 |
| Convert.TagFieldsRename | map[string]string | 否 | 将原始标签名映射为新名称，空字符串表示删除该标签。 |
| Convert.ProtocolFieldsRename | map[string]string | 否 | 重命名 `contents`、`tags`、`time`。平铺模式下仅 `time` 生效。 |
| Authentication | object | 是 | 连接身份和 TLS 配置。 |
| Authentication.PlainText.Username | string | 是 | 非空用户名。 |
| Authentication.PlainText.Password | string | 是 | 非空密码。建议通过环境变量注入。 |
| Authentication.TLS.Enabled | bool | 否 | 加载自定义 TLS 配置，默认为 `false`。启用时应同时使用 `https://` 地址。 |
| Authentication.TLS.CAFile | string | 否 | 验证服务端的 CA 证书文件路径。 |
| Authentication.TLS.CertFile | string | 否 | 客户端证书路径，必须与 `KeyFile` 成对提供。 |
| Authentication.TLS.KeyFile | string | 否 | 客户端私钥路径。 |
| Authentication.TLS.InsecureSkipVerify | bool | 否 | 跳过服务端证书验证。请保留默认值 `false`。 |
| Authentication.TLS.MinVersion | string | 否 | 最低 TLS 版本，默认 `"1.2"`。 |
| Authentication.TLS.MaxVersion | string | 否 | 最高 TLS 版本，默认由 Go `crypto/tls` 决定。版本字符串可取 `"1.0"`、`"1.1"`、`"1.2"`、`"1.3"`。 |
| HTTPConfig.MaxIdleConnsPerHost | int | 否 | 每个主机可保留的最大空闲连接数。默认使用 Go HTTP 客户端的设置。 |
| HTTPConfig.ResponseHeaderTimeout | string | 否 | 等待响应头的最长时间，默认为无限制。只接受 `Nanosecond`、`Microsecond`、`Millisecond`、`Second`、`Minute`、`Hour`，值为对应的一个时间单位。 |

## Elasticsearch 动态索引格式化

`Index` 可以组合以下表达式。将用于索引的业务字段限定为少量、已验证的小写值，避免生成非法索引名或过多索引。

* `%{content.application}` 读取正文中的 `application` 字段。
* `%{tag.env}` 读取标签 `env`。字段不存在时，格式化函数可能将 `content.application` 或 `tag.env` 等键名直接写入索引名。
* `${APP_ENV}` 在加载配置时替换为进程环境变量。
* `%{+yyyy.MM.dd}` 按天格式化。发送插件对同一批次使用发送时的本地时间，补采旧日志也会写入发送日期对应的索引。

[发送插件](https://github.com/alibaba/loongcollector/blob/main/plugins/flusher/elasticsearch/flusher_elasticsearch.go) 将提取的字段、索引模板和当前时间戳（秒）传给 [FormatIndex](https://github.com/alibaba/loongcollector/blob/main/pkg/fmtstr/format_index.go)。

```go
func FormatIndex(targetValues map[string]string, indexPattern string, indexTimestamp uint32) (*string, error)
```

## 样例

以下示例分别加载，假定本机 `127.0.0.1:9200` 提供仅供测试的 HTTP 服务。启动 LoongCollector 前，请在其进程环境中设置 `ES_USERNAME` 和 `ES_PASSWORD`。远程连接请改用 HTTPS 并验证服务端证书。加载配置后执行对应的追加命令。

### 常规索引

将 JSON 日志写入固定索引 `orders-logs`。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-es-fixed.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_elasticsearch
    Addresses:
      - http://127.0.0.1:9200
    Index: "orders-logs"
    Authentication:
      PlainText:
        Username: "${ES_USERNAME}"
        Password: "${ES_PASSWORD}"
    HTTPConfig:
      MaxIdleConnsPerHost: 10
      ResponseHeaderTimeout: Minute
```

```bash
printf '%s\n' '{"application":"orders","level":"info","message":"order accepted"}' >> /tmp/loongcollector-es-fixed.log
```

### 动态索引

若采集进程在本地时间 2026 年 6 月 1 日发送这条日志，目标索引为 `logs-orders-2026.06.01`。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-es-dynamic.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_elasticsearch
    Addresses:
      - http://127.0.0.1:9200
    Index: "logs-%{content.application}-%{+yyyy.MM.dd}"
    Authentication:
      PlainText:
        Username: "${ES_USERNAME}"
        Password: "${ES_PASSWORD}"
```

```bash
printf '%s\n' '{"application":"orders","level":"info","message":"order accepted"}' >> /tmp/loongcollector-es-dynamic.log
```

### 数据平铺写入

平铺模式按正文、标签、时间的顺序写入同一个对象。后写入的同名字段会覆盖前面的值。可用 `Convert.ProtocolFieldsRename` 重命名时间字段以避免冲突。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-es-flat.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_elasticsearch
    Addresses:
      - http://127.0.0.1:9200
    Index: "orders-flat"
    Authentication:
      PlainText:
        Username: "${ES_USERNAME}"
        Password: "${ES_PASSWORD}"
    Convert:
      Protocol: custom_single_flatten
      Encoding: json
      ProtocolFieldsRename:
        time: collected_at
```

```bash
printf '%s\n' '{"application":"orders","level":"info","message":"order accepted"}' >> /tmp/loongcollector-es-flat.log
```

常规索引示例的文档结构如下，仅展示部分标签和示例时间。

```json
{
  "contents": {"application": "orders", "level": "info", "message": "order accepted"},
  "tags": {"__hostname__": "demo-host"},
  "time": 1780272000
}
```

平铺后的对应文档如下。

```json
{
  "application": "orders",
  "level": "info",
  "message": "order accepted",
  "__hostname__": "demo-host",
  "collected_at": 1780272000
}
```

请在目标索引中核对写入条数。前两个示例查询 `contents.message`，平铺示例查询 `message`。Bulk 请求即使返回 HTTP 200，也可能有单条写入失败。当前插件检查 HTTP 错误状态，未逐项检查响应中的 `items`。
