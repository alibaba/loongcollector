# 飞天解析原生处理插件

## 简介

`processor_parse_apsara_native` 插件解析飞天格式日志行，提取时间并拆解基础字段（级别、线程、文件、行号），并将剩余 `key:value` 形式字段写入事件。

源代码：[ProcessorParseApsaraNative.cpp](https://github.com/alibaba/loongcollector/blob/main/core/plugin/processor/ProcessorParseApsaraNative.cpp)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.1.4 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型。固定为 `processor_parse_apsara_native`。 |
| SourceKey | string | 是 | / | 源字段名（整行 Apsara 文本）。 |
| Timezone | string | 否 | 空 | 日志时间所属时区，格式 `GMT+HH:MM` 或 `GMT-HH:MM`。 |
| KeepingSourceWhenParseFail | bool | 否 | false | 解析失败时是否保留源字段。 |
| KeepingSourceWhenParseSucceed | bool | 否 | false | 解析成功时是否保留源字段。 |
| RenamedSourceKey | string | 否 | `SourceKey` | 当保留源字段时用于存储的字段名，默认与 SourceKey 相同。 |
| CopingRawLog | bool | 否 | false | 仅用于兼容旧配置。解析失败且保留源字段时，将原文另存到 `__raw_log__`。新配置请使用 `KeepingSourceWhenParseFail`。 |

## 产出字段

插件用行首的时间更新事件时间，并写入 `microtime`（Unix 时间戳，单位为微秒）。日志头中的级别、线程、文件名和行号分别对应 `__LEVEL__`、`__THREAD__`、`__FILE__` 和 `__LINE__`。其余字段按制表符分隔，每个字段以冒号分隔键和值。

解析失败时，默认移除源字段。如果没有其他有效字段，整条事件会被丢弃。排查格式问题时可以开启 `KeepingSourceWhenParseFail`。

## 示例

先加载以下配置，再执行示例命令。`printf` 会写入实际的制表符和当前 UTC 时间，避免固定日期的旧日志被过滤。

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /tmp/loongcollector-apsara.log
processors:
  - Type: processor_parse_apsara_native
    SourceKey: content
    Timezone: GMT+00:00
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

```bash
printf '[%s.123456]\t[INFO]\t[17283]\t[main.cpp:123]\tkey1:val1\tkey2:val2\n' "$(date -u '+%Y-%m-%d %H:%M:%S')" >> /tmp/loongcollector-apsara.log
```

在标准输出中检查以下字段。`microtime` 随输入时间变化，本例的末六位为 `123456`。

```json
{
  "__LEVEL__": "INFO",
  "__THREAD__": "17283",
  "__FILE__": "main.cpp",
  "__LINE__": "123",
  "key1": "val1",
  "key2": "val2"
}
```
