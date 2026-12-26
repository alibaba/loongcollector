# 键值对

## 简介

`processor_split_key_value` 通过切分键值对的方式提取字段。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件做键值对切分，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.5.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| ---------------------------- | ------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Type | string | 是 | 固定为 `processor_split_key_value`。 |
| SourceKey | string | 否 | 源字段名。省略时读取第一个内容字段。建议显式填写，避免依赖字段顺序。 |
| Delimiter | string | 否 | 键值对之间的分隔符，默认为制表符 `\t`。 |
| Separator | string | 否 | 每个键值对中键和值之间的分隔符，默认为冒号 `:`。 |
| KeepSource | bool | 否 | 是否保留源字段，默认 `true`。 |
| ErrIfKeyIsEmpty | bool | 否 | 当 key 为空字符串时是否告警。如果未添加该参数，则默认使用 true，表示告警。 |
| EmptyKeyPrefix | string | 否 | 空键使用的字段名前缀，默认为 `empty_key_`。序号从 0 开始。 |
| DiscardWhenSeparatorNotFound | bool | 否 | 是否丢弃没有 `Separator` 的项。默认为 `false`。 |
| NoSeparatorKeyPrefix | string | 否 | 未找到 `Separator` 且保留该项时，为该项生成字段名。默认前缀为 `no_separator_key_`，序号从 0 开始。 |
| ErrIfSourceKeyNotFound | bool | 否 | 无匹配的原始字段时是否告警。如果未添加该参数，则默认使用 true，表示告警。 |
| ErrIfSeparatorNotFound | bool | 否 | 当指定的分隔符（Separator）不存在时是否告警。如果未添加该参数，则默认使用 true，表示告警。 |
| Quote | string | 否 | 包裹值的引用符，支持多个字符，默认禁用。包裹范围内的分隔符不参与切分。值中用反斜杠转义的引用符连同反斜杠一起保留。 |

缺少分隔符和空键的告警可能包含源字段值。已知输入包含没有键名的独立项时，可以像下面的引用符示例一样设置 `ErrIfSeparatorNotFound: false`。该选项只控制告警，是否保留这些项由 `DiscardWhenSeparatorNotFound` 决定。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

### 按制表符切分键值对

采集 `/home/test-log/` 路径下的 `key_value.log` 文件，并按照键值对间分隔符为制表符 `\t`，键值对中的分隔符为冒号 `:` 的格式进行日志解析。

* 输入

```bash
printf 'class:main\tuserid:123456\tmethod:get\tmessage:"wrong user"\n' >> /home/test-log/key_value.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/key_value.log
processors:
  - Type: processor_split_key_value
    SourceKey: content
    Delimiter: "\t"
    Separator: ":"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "class": "main",
    "userid": "123456",
    "method": "get",
    "message": "\"wrong user\""
}
```

### 包含引用符的切分键值对

用空格分隔各项，用冒号分隔键和值。以下示例演示引用符如何保留值内的空格。

* 输入

```bash
printf 'class:main http_user_agent:"User Agent" "中文" "hello\t\\"loongcollector\\"\tworld"\n' >> /home/test-log/key_value.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/key_value.log
processors:
  - Type: processor_split_key_value
    SourceKey: content
    Delimiter: " "
    Separator: ":"
    ErrIfSeparatorNotFound: false
    Quote: "\""
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "class": "main",
    "http_user_agent": "User Agent",
    "no_separator_key_0": "中文",
    "no_separator_key_1": "hello\t\\\"loongcollector\\\"\tworld"
}
```

### 包含多字符引用符的切分键值对

用空格分隔各项，用冒号分隔键和值。以下示例演示引用符如何保留值内的空格。

* 输入

```bash
printf 'class:main http_user_agent:"""User Agent""" """中文"""\n' >> /home/test-log/key_value.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/key_value.log
processors:
  - Type: processor_split_key_value
    SourceKey: content
    Delimiter: " "
    Separator: ":"
    ErrIfSeparatorNotFound: false
    Quote: "\"\"\""
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "class": "main",
    "http_user_agent": "User Agent",
    "no_separator_key_0": "中文"
}
```
