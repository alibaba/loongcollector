# 分隔符解析原生处理插件

## 简介

`processor_parse_delimiter_native` 插件解析事件中分隔符格式字段内容并提取新字段。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型，固定为 `processor_parse_delimiter_native`。 |
| SourceKey | string | 是 | / | 源字段名。 |
| Separator | string | 是 | / | 非空分隔字符串，最长 4 个字节。`\t` 表示制表符。 |
| Quote | string | 否 | `"` | 仅单字节分隔符支持引用。默认使用双引号，指定时请用一个字节。与分隔符相同时不解析引用。 |
| Keys | []string | 是 | / | 按列顺序填写非空的字段名列表。`discard` 模式下可用 `_` 跳过对应的列。 |
| AllowingShortenedFields | bool | 否 | true | 是否允许提取的字段数量小于 Keys 的数量。若不允许，则此情景会被视为解析失败。 |
| OverflowedFieldsTreatment | string | 否 | extend | 多余列的处理方式。`extend` 为每列生成单独的字段，`keep` 将多余内容合入一个字段，`discard` 丢弃多余列。字段名使用从 0 开始的原始列号，详见下例。 |
| KeepingSourceWhenParseFail | bool | 否 | false | 当解析失败时，是否保留源字段。 |
| KeepingSourceWhenParseSucceed | bool | 否 | false | 当解析成功时，是否保留源字段。 |
| RenamedSourceKey | string | 否 | 空 | 当源字段被保留时，用于存储源字段的字段名。若不填，默认不改名。 |
| CopingRawLog | bool | 否 | false | 仅用于兼容旧配置。解析失败且保留源字段时，将原文另存到 `__raw_log__`。新配置请使用 `KeepingSourceWhenParseFail`。 |

例如，设置 `Keys: [first, second]` 和 `Separator: ","` 后，输入 `a,b,c,d` 的前两列分别写入 `first` 和 `second`。`extend` 还会生成 `__column2__` 和 `__column3__`，值分别为 `c` 和 `d`。`keep` 只额外生成 `__column2__`，值为 `,c,d`，包含开头的分隔符。`discard` 只保留前两列。

`KeepingSourceWhenParseFail` 默认为 `false`。解析失败时会移除源字段。如果日志只包含该字段，整条事件可能被丢弃。调试规则时可暂时设置 `KeepingSourceWhenParseFail: true`，核对未解析的原始内容后再决定是否保留。请避免将含有敏感信息的原文写入未受保护的输出端。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集分隔符格式文件 `/home/test-log/delimiter.log`，解析日志内容并提取字段，将结果写入标准输出。

* 输入

```plain
127.0.0.1,07/Jul/2022:10:43:30 +0800,POST,PutData?Category=YunOsAccountOpLog,0.024,18204,200,37,-,aliyun-sdk-java
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/delimiter.log
processors:
  - Type: processor_parse_delimiter_native
    SourceKey: content
    Separator: ','
    Quote: '"'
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
    "time": "07/Jul/2022:10:43:30 +0800",
    "method": "POST",
    "url": "PutData?Category=YunOsAccountOpLog",
    "request_time": "0.024",
    "request_length": "18204",
    "status": "200",
    "length": "37",
    "ref_url": "-",
    "browser": "aliyun-sdk-java"
}
```
