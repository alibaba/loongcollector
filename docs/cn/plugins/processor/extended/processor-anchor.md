# 锚点

## 简介

`processor_anchor` 插件可以通过指定的起始和结束锚点从原始字段中提取子串，并将结果作为新字段写入日志（支持将 JSON 子串展开为多个字段）。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/anchor/anchor.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件按起止锚点从 SourceKey 值中提取字段，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --------------- | ---------------- | -------- | ---------------------------------------------------------------------------------------- |
| Type | string | 是 | 插件类型，固定为 `processor_anchor`。 |
| SourceKey | string | 是 | 待处理的原始字段名，必须为非空字符串。 |
| Anchors | object 数组 | 是 | 锚点配置数组，每个元素定义一次提取规则，具体字段见下表。 |
| NoKeyError | bool | 否 | 找不到 SourceKey 时是否告警。默认 `false`，表示不告警。 |
| NoAnchorError | bool | 否 | 找不到起始或结束锚点时是否告警。默认 `false`，表示不告警。 |
| KeepSource | bool | 否 | 默认 `false`。插件读取源字段后会先删除该字段再尝试提取，即使没有锚点匹配或 JSON 解析失败，原文也不会恢复。需要保留时请设为 `true`。 |

`Anchors` 数组中每个锚点对象的字段如下：

| 参数 | 类型 | 是否必选 | 说明 |
| --------------- | ------ | -------- | -------------------------------------------------------------------------------------------------------------------------- |
| Start | string | 否 | 从起始锚点之后开始截取。省略或为空时从字段开头截取。 |
| Stop | string | 否 | 到结束锚点之前停止截取。省略或为空时截取到字段末尾。 |
| FieldName | string | 是 | 提取结果写入的字段名（`FieldType` 为 `json` 时作为展开字段的前缀）。 |
| FieldType | string | 否 | 提取值的类型，可选 `string` 或 `json`。默认按 `string` 处理。 |
| ExpondJSON | bool | 否 | `FieldType: json` 时是否递归展开对象。默认 `false`，仍提取第一层键值，嵌套对象保存为字符串。 |
| IgnoreJSONError | bool | 否 | 解析 JSON 失败时是否忽略错误（不告警）。默认 `false`。 |
| ExpondConnecter | string | 否 | 展开 JSON 时用于拼接前缀与子键的连接符。默认 `_`。 |
| MaxExpondDepth | int | 否 | 递归展开的最大深度。默认 `0`，内部按 100 层处理。设为 `1` 时仅提取第一层，即使 `ExpondJSON` 为 `true` 也不递归。 |

参数名中的 `Expond` 和 `Connecter` 为插件实际使用的拼写。以 `FieldName: payload` 和默认连接符为例，`{"user":{"id":1}}` 默认生成 `payload_user` 字段。开启递归展开并允许至少两层时可提取 `payload_user_id`。

锚点未命中和 JSON 解析错误的告警可能包含原文。请限制运行日志的访问权限，分享前先脱敏。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下的 `test.log` 文件，从 `content` 字段中按锚点提取 `time` 和 `level` 两个字段。

* 输入

```bash
echo 'time:2022-07-09 level:error msg:hello' >> /home/test-log/test.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_anchor
    SourceKey: content
    KeepSource: true
    Anchors:
      - Start: "time:"
        Stop: " level:"
        FieldName: time
        FieldType: string
      - Start: "level:"
        Stop: " msg:"
        FieldName: level
        FieldType: string
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "content": "time:2022-07-09 level:error msg:hello",
    "time": "2022-07-09",
    "level": "error"
}
```
