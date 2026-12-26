# 脱敏原生处理插件

## 简介

`processor_desensitize_native` 插件对事件指定字段内容进行脱敏。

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
| Type | string | 是 | / | 插件类型，固定为 `processor_desensitize_native`。 |
| SourceKey | string | 是 | / | 源字段名。 |
| Method | string | 是 | / | `const` 用固定字符串替换，`md5` 用匹配内容的 MD5 摘要替换。 |
| ReplacingString | string | `Method` 为 `const` 时必填 | / | 用于替换敏感内容的常量字符串。 |
| ContentPatternBeforeReplacedString | string | 是 | / | 保留在输出中的前缀表达式，例如字段名和分隔符。 |
| ReplacedContentPattern | string | 是 | / | 紧随前缀的待替换内容表达式。 |
| ReplacingAll | bool | 否 | true | 默认替换所有匹配项。设为 `false` 时仅替换第一处。 |

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/sen.log`，将测试日志中的密码替换为 `******`，再写入标准输出。

插件使用 RE2，将前缀放入捕获组并保留，替换其后匹配的内容。以下表达式针对示例的紧凑 JSON 格式。空格、转义引号或字段名的变化都可能导致原文未被完全替换。请用合成数据测试输入变体，检查输出，优先在源头去除密码等敏感信息。

* 输入

```json
{"account":"1812213231432969","password":"04a23f38"}
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/sen.log
processors:
  - Type: processor_desensitize_native
    SourceKey: content
    Method: const
    ReplacingString: '******'
    ContentPatternBeforeReplacedString: 'password":"'
    ReplacedContentPattern: '[^"]+'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "content": "{\"account\":\"1812213231432969\",\"password\":\"******\"}"
}
```
