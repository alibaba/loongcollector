# 数据脱敏

## 简介

`processor_desensitize` 插件可以通过正则表达式匹配并实现文本日志中敏感数据的脱敏。[源代码](https://github.com/alibaba/loongcollector/tree/main/plugins/processor/desensitize/processor_desensitize.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件进行脱敏，Metric/Span 事件原样透传。

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.6.0 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，无默认值(必填) | 插件类型，固定为 `processor_desensitize` |
| SourceKey | string，无默认值(必填) | 日志字段名称。 |
| Method | string，`const` | `const` 使用固定字符串替换，`md5` 使用对应的 MD5 摘要替换。 |
| Match | string，`full` | `full` 处理整个字段值，`regex` 只处理正则匹配的内容。 |
| ReplaceString | string，无默认值 | 当 `Method` 为 `const` 或未指定时必填，值不能为空。 |
| RegexBegin | string，无默认值 | `Match` 为 `regex` 时必填，匹配敏感内容的前缀。 |
| RegexContent | string，无默认值 | `Match` 为 `regex` 时必填，匹配待替换的内容。请避免匹配空字符串。 |
| RegexTimeoutMs | int，100 | 单条日志正则匹配的超时时间，单位为毫秒。非正数按默认值处理。 |

密码等敏感信息应优先在源头移除。`md5` 生成可关联的固定摘要，不能用于保护密码。使用正则时需检查未匹配的输入是否仍含敏感信息。

`RegexBegin` 应包含分隔符和可能出现的空白，使待替换的内容紧跟在前缀之后。插件从前缀结束处开始替换。如果 `RegexContent` 跳过了一段文本才匹配，替换位置可能不正确。请使用非空匹配，并用不同空白、空值、多个目标字段和异常格式的合成数据检查结果。

**超时不会阻止发送。** 原文或仅完成部分替换的事件仍可能传给后续插件，超时告警也可能包含源字段的原文。请同时检查输出和运行日志，限制访问并在分享前脱敏。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下包含敏感数据的 `processor-desensitize.log` 文件，分别演示全文替换、局部替换和摘要处理。请单独运行各个示例。

* 输入

```bash
echo "[{'account':'1812213231432969','password':'04a23f38'}, {'account':'1812213685634','password':'123a'}]" >> /home/test-log/processor-desensitize.log
```

* 采集配置 1

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-desensitize.log
processors:
  - Type: processor_desensitize
    SourceKey: content
    Method: "const"
    Match: "full"
    ReplaceString: "********"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出 1

```json
{
  "content": "********"
}
```

* 采集配置 2

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-desensitize.log
processors:
  - Type: processor_desensitize
    SourceKey: content
    Method: "const"
    Match: "regex"
    ReplaceString: "********"
    RegexBegin: "'password':'"
    RegexContent: "[^']+"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出 2

```json
{
  "content": "[{'account':'1812213231432969','password':'********'}, {'account':'1812213685634','password':'********'}]"
}
```

* 采集配置 3

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-desensitize.log
processors:
  - Type: processor_desensitize
    SourceKey: content
    Method: "md5"
    Match: "regex"
    RegexBegin: "'password':'"
    RegexContent: "[^']+"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出 3

```json
{
  "content": "[{'account':'1812213231432969','password':'9c525f463ba1c89d6badcd78b2b7bd79'}, {'account':'1812213685634','password':'1552c03e78d38d5005d4ce7b8018addf'}]"
}
```
