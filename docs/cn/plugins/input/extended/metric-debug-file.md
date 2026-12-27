# 文本日志（debug）

## 简介

`metric_debug_file` 在初始化时读取文件，用换行符拼接各行，每个采集周期重复发送一条日志。它不会跟踪后续追加的内容。需要持续采集文件时，请使用 [`input_file`](../native/input-file.md)。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/input/debugfile/input_debug_file.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| ----------------- | ------- | ---- | -------------------------------------------------------------------------- |
| Type | string | 是 | 插件类型，固定为 `metric_debug_file`。 |
| InputFilePath | string | 是 | 要读入的文件路径。 |
| FieldName | string | 否 | 保存拼接结果的字段名，默认为 `content`。 |
| LineLimit | int | 否 | 读取文件开头的行数，默认 1000。小于或等于 0 时不限制行数。 |

建议只用短行测试。插件使用 Go 的默认 `bufio.Scanner`，遇到约 64 KiB 或更长的单行时可能提前停止读取，后续各行也会缺失。调大 `LineLimit` 无法提高单行长度上限。

## 样例

* 输入

在同一终端创建临时文件并启动测试实例，保持[环境变量替换](../../../configuration/collection-config.md)开启。文件创建或写入失败时请先排查。

```bash
DEMO_LOG=$(mktemp /tmp/loongcollector-debug.XXXXXXXX) &&
  printf '%s\n' 'first line' 'second line' >"$DEMO_LOG" &&
  export DEMO_LOG
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: metric_debug_file
    InputFilePath: "${DEMO_LOG}"
    FieldName: HelloWorld
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出中的 `HelloWorld` 字段

```json
{
  "HelloWorld": "first line\nsecond line"
}
```

测试完成并停止实例后，可在原终端运行 `rm -- "${DEMO_LOG:?}"` 删除本次创建的文件。
