# Windows 上的 VS Code Microsoft 身份验证日志

[English version](windows-vscode-sign.en.md)

## 提供者

[`SuperGoodGame`](https://github.com/SuperGoodGame)

## 描述

本例处理从 VS Code 的 Microsoft 身份验证输出通道导出的文本。先将样本保存为 UTF-8 文件，并移除账号标识、令牌等敏感信息。时间后的方括号表示日志级别。

导出时使用不带 BOM 的 UTF-8。以下规则兼容 LF 和 CRLF 行尾。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/vscode-auth.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
2023-07-04 13:20:00.352 [info] Got 0 stored sessions
2023-07-04 13:20:00.353 [info] Getting sessions for all scopes...
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。两个对象分别对应两条事件。

```json
[
  {
    "time": "2023-07-04 13:20:00.352",
    "severity": "info",
    "msg": "Got 0 stored sessions"
  },
  {
    "time": "2023-07-04 13:20:00.353",
    "severity": "info",
    "msg": "Getting sessions for all scopes..."
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/vscode-auth.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d+) \[([A-Za-z]+)\] (.*?)\r?$'
    Keys: [time, severity, msg]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

如需[发送到 SLS](../../docs/cn/plugins/flusher/native/flusher-sls.md)，请为这类日志选择独立的目标和访问策略，并核对脱敏结果。
