# 分隔符

## 简介

`processor_split_char` 按单字节分隔符切分日志。启用引号后，引号包围的字段中可以包含分隔符。

`processor_split_string` 按字符串切分日志，适用于多字节分隔符（例如中文标点），不识别引号。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件按分隔符切分字段（输入 Log 输出 Log，对应 processor_split_char 与 processor_split_string），Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

### `processor_split_char`配置

| 参数 | 类型 | 是否必选 | 说明 |
| ------------ | -------- | ---- | ---------------------------------------- |
| Type | string | 是 | 固定为 `processor_split_char`。 |
| SourceKey | string | 否 | 源字段名。省略时读取第一个内容字段。含多个字段时建议显式指定，避免依赖字段顺序。 |
| SplitSep | string | 否 | 单字节分隔符，默认为换行符 `\n`。例如 YAML 中的 `"\u0001"`。 |
| SplitKeys | []string | 是 | 按切分顺序指定字段名，例如 `["ip", "time", "method"]`。 |
| QuoteFlag | bool | 否 | 是否识别带引号的字段，默认 `false`。 |
| Quote | string | 条件必选 | 启用 `QuoteFlag` 时显式指定引号，例如 `Quote: '"'`。插件只使用首个字节，省略时不会自动使用双引号。 |
| PreserveOthers | bool | 否 | 是否将多余部分写入 `_split_preserve_`，默认 `true`。 |
| NoKeyError | bool | 否 | 找不到源字段时是否记录告警，默认 `false`。 |
| NoMatchError | bool | 否 | 字段数少于 `SplitKeys` 数量时是否告警，默认 `false`。 |
| KeepSource | bool | 否 | 是否保留源字段，默认 `false`。 |
| KeepSourceIfParseError | bool | 否 | 默认 `true`，解析失败时保留源字段。字段数不足也会被视为切分成功，不受此项保护。 |

### `processor_split_string`配置

| 参数 | 类型 | 是否必选 | 说明 |
| --------------- | -------- | ---- | ----------------------------------------------------------------- |
| Type | string | 是 | 固定为 `processor_split_string`。 |
| SourceKey | string | 否 | 源字段名。省略时读取第一个内容字段。含多个字段时建议显式指定，避免依赖字段顺序。 |
| SplitSep | string | 否 | 分隔字符串，默认为换行符 `\n`。支持多字节字符和字符串，例如 `"\u0001\u0002"`。 |
| SplitKeys | []string | 是 | 按切分顺序指定字段名，例如 `["ip", "time", "method"]`。 |
| PreserveOthers | bool | 否 | 保留超过 `SplitKeys` 数量的部分，默认 `true`。默认将剩余内容写入 `_split_preserve_`。 |
| ExpandOthers | bool | 否 | 默认 `false`。只有 `PreserveOthers` 为 `true` 时，开启此项才会为多余内容逐项生成字段。 |
| ExpandKeyPrefix | string | 否 | 展开字段名的前缀，后接从 1 开始的序号。例如 `expand_` 会得到 `expand_1`、`expand_2`。 |
| NoKeyError | bool | 否 | 找不到源字段时是否记录告警，默认 `false`。 |
| NoMatchError | bool | 否 | 字段数少于 `SplitKeys` 数量时是否告警，默认 `false`。 |
| KeepSource | bool | 否 | 是否保留源字段，默认 `false`。 |

两个插件在字段数不足时仍写入已有字段，默认会删除源字段。若希望核对原始日志，请设置 `KeepSource: true`。字段数过多时，使用 `PreserveOthers` 控制是否保留剩余内容。启用告警时请注意运行日志可能包含原始字段值。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下的 `delimiter.log` 文件，使用竖线 `|` 作为分隔符提取日志的字段值。

* 输入

```bash
echo "127.0.0.1|10/Aug/2017:14:57:51 +0800|POST|PutData?Category=YunOsAccountOpLog|0.024|18204|200|37|-|aliyun-sdk-java" >> /home/test-log/delimiter.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/delimiter.log
processors:
  - Type: processor_split_char
    SourceKey: content
    SplitSep: "|"
    SplitKeys:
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
    "time": "10/Aug/2017:14:57:51 +0800",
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
