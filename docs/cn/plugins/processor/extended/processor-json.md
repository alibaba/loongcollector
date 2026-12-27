# Json

## 简介

`processor_json` 解析 JSON 格式的日志，并将解析出的字段添加到日志事件中。

备注：当作为第一个日志解析插件且追求原生性能时，可改用原生插件 [JSON 解析](../native/processor-parse-json-native.md)。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.8.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| ---------------------- | ------- | ---- | ------------------------------------------------- |
| Type | string | 是 | 固定为 `processor_json`。 |
| SourceKey | string | 是 | 原始字段名 |
| NoKeyError | bool | 否 | 无匹配字段时是否报错。如果未添加该参数，则默认使用 true，表示报错。 |
| ExpandDepth | int | 否 | JSON 展开的深度。如果未添加该参数，则默认为 0，表示不限制。1 表示当前层级，以此类推。 |
| ExpandConnector | string | 否 | JSON 展开时的连接符，可以为空。如果未添加该参数，则默认使用下划线（\_）。 |
| Prefix | string | 否 | JSON 展开时对字段附加的前缀。如果未添加该参数，则默认为空。 |
| KeepSource | bool | 否 | 默认 `true`，保留源字段。设为 `false` 时，成功解析后移除源字段。如果提取的字段与源字段同名，提取结果会覆盖原值。 |
| UseSourceKeyAsPrefix | bool | 否 | 是否将原始字段名作为所有 JSON 展开字段名的前缀。如果未添加该参数，则默认使用 false，表示否。 |
| KeepSourceIfParseError | bool | 否 | 仅在 `KeepSource` 为 `false` 时生效。解析失败时是否保留源字段，默认 `true`。 |
| IgnoreFirstConnector | bool | 否 | 是否省略第一层字段前的连接符，默认为 `false`。例如 `ExpandConnector` 为 `.` 且无前缀时，`{"a":{"b":1}}` 默认得到 `.a.b`，设为 `true` 时得到 `a.b`。 |
| ExpandArray | bool | 否 | 默认 `false`。设为 `true` 时展开对象内的数组字段，生成如 `items[0]` 的索引键。根节点请使用 JSON 对象。 |

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下的 `json.log` 文件，并按 JSON 格式解析。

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
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "key1": "123456",
    "key2": "abcd"
}
```
