# CSV

## 简介

`processor_csv` 插件可以将指定字段的值按 CSV 格式解析，并将解析出的各字段以指定的键名写入日志。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/csv/processor_csv.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件将 SourceKey 值按 CSV 解析为多个字段，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.1.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| ---------------- | -------- | -------- | ------------------------------------------------------------------------------------------------------ |
| Type | string | 是 | 插件类型，固定为 `processor_csv`。 |
| SourceKey | string | 是 | 待解析 CSV 记录的原始字段名。 |
| SplitKeys | []string | 是 | 按 CSV 列顺序填写非空的字段名列表。字段名应唯一且与 `SourceKey` 不同，避免覆盖或删除结果。 |
| SplitSep | string | 否 | CSV 分隔符，必须为单个字符。默认 `,`。 |
| NoKeyError | bool | 否 | 找不到 SourceKey 时是否告警。默认 `false`，表示不告警。 |
| TrimLeadingSpace | bool | 否 | 是否忽略每个 CSV 字段前的空白字符。默认 `false`。 |
| PreserveOthers | bool | 否 | 当 CSV 字段数多于 SplitKeys 时，是否保留多余部分。默认 `false`。 |
| ExpandOthers | bool | 否 | 当 `PreserveOthers=true` 时，是否将多余字段继续展开。默认 `false`（不展开则整体存入 `_decode_preserve_`）。 |
| ExpandKeyPrefix | string | 否 | 展开多余列时的字段名前缀。默认空字符串，建议显式设置，例如 `expand_` 会生成 `expand_1`、`expand_2`。 |
| KeepSource | bool | 否 | 默认 `false`，读取成功时删除源字段。若 CSV 格式错误，保留原字段。 |

每个事件只读取第一条 CSV 记录。若一条事件含多条记录，请先切分。列数与 `SplitKeys` 数量不同时，插件会记录告警，按顺序写入能对应的列，并按 `PreserveOthers` 处理多余列。这种情况仍算解析成功。若需保留原文供排查，请设置 `KeepSource: true`。格式错误和列数不符的告警可能包含原文片段。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下的 `test.log` 文件，将字段 `content` 按逗号解析为 `time`、`level`、`msg` 三个字段。

* 输入

```bash
echo '2022-07-09,error,hello world' >> /home/test-log/test.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_csv
    SourceKey: content
    SplitSep: ","
    SplitKeys:
      - time
      - level
      - msg
    KeepSource: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "content": "2022-07-09,error,hello world",
    "time": "2022-07-09",
    "level": "error",
    "msg": "hello world"
}
```
