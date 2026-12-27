# Go zap 日志

[English version](golang-zap.en.md)

## 提供者

[`jyf111`](https://github.com/jyf111)

## 描述

`zap` 是一个高性能的 Go 语言日志库，支持输出 JSON 格式的日志，并提供 Debug、Info、Warn、Error、Fatal、Panic 等日志级别。

以下示例适用于每行输出一个 JSON 对象的 zap 配置。发生 panic 时，运行时可能在 JSON 后追加纯文本堆栈。使用 `Multiline` 合并续行，先提取首行和可选堆栈，再用 `processor_json` 展开首行。

每个对象必须从行首的 `{` 开始，堆栈中的续行不能以相同的起始标记开头。为避免与事件属性重名，示例为 JSON 键添加 `zap.` 前缀。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/zap.log` 追加以下 UTF-8 文本，最后一行也要带换行符。末条多行记录可能需要等待刷新。

```text
{"level":"info","msg":"request complete","status":"ok"}
{"level":"panic","msg":"panic message"}
panic: panic message

goroutine 1 [running]:
main.main()
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。两个对象分别对应两条事件。

```json
[
  {
    "zap.level": "info",
    "zap.msg": "request complete",
    "zap.status": "ok"
  },
  {
    "zap.level": "panic",
    "zap.msg": "panic message",
    "stack": "panic: panic message\n\ngoroutine 1 [running]:\nmain.main()"
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/zap.log
    Multiline:
      StartPattern: '^\{.*\}$'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\{[^\n]*\})(?:\n([\s\S]+))?$'
    Keys: [payload, stack]
  - Type: processor_json
    SourceKey: payload
    Prefix: zap
    ExpandConnector: "."
    ExpandDepth: 1
    KeepSource: false
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
