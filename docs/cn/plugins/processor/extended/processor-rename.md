# 重命名字段

## 简介

`processor_rename` 将日志字段重命名。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 事件标签 | 事件标签 |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| ---------- | -------- | -------- | --------------------------------------------------------------------- |
| Type | string | 是 | 插件类型。 |
| NoKeyError | bool | 否 | 无匹配字段时是否报错。如果未添加该参数，则默认使用 false，表示不报错。 |
| SourceKeys | string[] | 是 | 待重命名的原始字段。 |
| DestKeys | string[] | 是 | 重命名后的字段。 |

`SourceKeys` 与 `DestKeys` 必须非空且长度相同，按下标一一对应。日志事件会重命名正文字段，其他事件会重命名事件标签。避免将目标键同时用作另一条规则的源键。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下的 `json.log` 文件，并按 JSON 格式解析，然后对解析后的字段进行重命名。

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
  - Type: processor_rename
    SourceKeys:
      - key1
    DestKeys:
      - new_key1
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "new_key1": "123456",
    "key2": "abcd"
}
```
