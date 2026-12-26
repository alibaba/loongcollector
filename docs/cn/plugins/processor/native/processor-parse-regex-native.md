# 正则解析原生处理插件

## 简介

`processor_parse_regex_native` 插件通过正则匹配解析事件指定字段内容并提取新字段

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v2.0.0 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型，固定为 `processor_parse_regex_native`。 |
| SourceKey | string | 是 | / | 源字段名。 |
| Regex | string | 是 | 无 | 使用 Boost 正则表达式匹配整个字段值。请将要提取的部分放入捕获组。 |
| Keys | []string | 是 | 无 | 按捕获组顺序指定字段名。一般情况下，捕获组数少于字段名数量时解析失败。正则恰好为 `(.*)` 时按整行处理，请只指定一个字段名。 |
| KeepingSourceWhenParseFail | bool | 否 | false | 当解析失败时，是否保留源字段。 |
| KeepingSourceWhenParseSucceed | bool | 否 | false | 当解析成功时，是否保留源字段。 |
| RenamedSourceKey | string | 否 | 空 | 当源字段被保留时，用于存储源字段的字段名。若不填，默认不改名。 |
| CopingRawLog | bool | 否 | false | 仅用于兼容旧配置。解析失败且保留源字段时，将原文另存到 `__raw_log__`。新配置请使用 `KeepingSourceWhenParseFail`。 |

`KeepingSourceWhenParseFail` 默认为 `false`。解析失败时会移除源字段。如果日志只包含该字段，整条事件可能被丢弃。调试规则时可暂时设置 `KeepingSourceWhenParseFail: true`，核对未解析的原始内容后再决定是否保留。请避免将含有敏感信息的原文写入未受保护的输出端。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集文件 `/home/test-log/reg.log`，通过正则表达式解析日志内容并提取字段，将结果写入标准输出。

* 输入

```plain
127.0.0.1 - - [07/Jul/2022:10:43:30 +0800] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/reg.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: ([\d\.]+) \S+ \S+ \[(\S+) \S+\] \"(\w+) ([^\\"]*)\" ([\d\.]+) (\d+) (\d+) (\d+|-) \"([^\\"]*)\" \"([^\\"]*)\"
    Keys:
      - ip
      - time
      - method
      - url
      - request_time
      - request_length
      - status
      - length
      - ref_url
      - browser
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "ip": "127.0.0.1",
    "time": "07/Jul/2022:10:43:30",
    "method": "POST",
    "url": "/PutData?Category=YunOsAccountOpLog",
    "request_time": "0.024",
    "request_length": "18204",
    "status": "200",
    "length": "37",
    "ref_url": "-",
    "browser": "aliyun-sdk-java"
}
```
