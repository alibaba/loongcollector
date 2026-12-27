# 丢弃字段

## 简介

`processor_drop` 丢弃日志字段。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件丢弃指定字段，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| -------- | -------- | -------- | -------------------------------- |
| Type | string | 是 | 插件类型。 |
| DropKeys | string[] | 是 | 指定待丢弃的字段，支持配置多个。 |

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下的 `json.log` 文件，并按 JSON 格式解析，然后对解析后的字段进行丢弃。

* 输入

```bash
echo '{"key1": 123456, "key2": "abcd"}' >> /home/test-log/json.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/json.log
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: false
    ExpandDepth: 1
    ExpandConnector: ""
  - Type: processor_drop
    DropKeys:
      - key1
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "key2": "abcd"
}
```
