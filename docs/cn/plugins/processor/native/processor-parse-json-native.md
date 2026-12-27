# JSON 解析原生处理插件

## 简介

`processor_parse_json_native` 将指定字段中的 JSON 对象解析为日志字段。嵌套对象和数组以 JSON 字符串保存。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本为 LoongCollector v3.1.5 及以上。

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型，固定为 `processor_parse_json_native`。 |
| SourceKey | string | 是 | / | 源字段名。 |
| KeepingSourceWhenParseFail | bool | 否 | false | 当解析失败时，是否保留源字段。 |
| KeepingSourceWhenParseSucceed | bool | 否 | false | 当解析成功时，是否保留源字段。 |
| RenamedSourceKey | string | 否 | 空 | 当源字段被保留时，用于存储源字段的字段名。若不填，默认不改名。 |
| CopingRawLog | bool | 否 | false | 仅用于兼容旧配置。解析失败且保留源字段时，将原文另存到 `__raw_log__`。新配置请使用 `KeepingSourceWhenParseFail`。 |

`KeepingSourceWhenParseFail` 默认为 `false`。解析失败时会移除源字段。如果日志只包含该字段，整条事件可能被丢弃。调试规则时可暂时设置 `KeepingSourceWhenParseFail: true`，核对未解析的原始内容后再决定是否保留。请避免将含有敏感信息的原文写入未受保护的输出端。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 JSON 格式文件 `/home/test-log/json.log`，解析日志内容并提取字段，将结果写入标准输出。

* 输入

```json
{"url": "POST /PutData?Category=YunOsAccountOpLog HTTP/1.1", "ip": "10.200.98.220", "user-agent": "aliyun-sdk-java", "request": {"status": "200", "latency": "18204"}, "time": "07/Jul/2022:10:30:28"}
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/json.log
processors:
  - Type: processor_parse_json_native
    SourceKey: content
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "url": "POST /PutData?Category=YunOsAccountOpLog HTTP/1.1",
    "ip": "10.200.98.220",
    "user-agent": "aliyun-sdk-java",
    "request": "{\"status\":\"200\",\"latency\":\"18204\"}",
    "time": "07/Jul/2022:10:30:28"
}
```
