# Windows CBS 日志

[English version](windows-logs-CBS.en.md)

## 提供者

[ChocoFairy](https://github.com/ChocoFairy)

## 描述

`CBS.log` 记录 Windows 组件维护过程中的详细信息，通常用于排查 Windows 更新、脱机映像维护等操作中的故障。

Windows 组件维护日志通常位于 `C:\Windows\Logs\CBS\CBS.log`。本例处理导出的 UTF-8 文本，提取逗号前的时间、日志级别、组件和正文。级别与组件之间可以有多个空格。

导出时使用不带 BOM 的 UTF-8。以下规则兼容 LF 和 CRLF 行尾。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/CBS.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
2023-07-02 10:44:52, Info                  CBS    Starting TrustedInstaller finalization.
2023-07-02 10:44:52, Info                  CBS    Lock: Lock removed: WinlogonNotifyLock, level: 8, total lock:6
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。两个对象分别对应两条事件。

```json
[
  {
    "time": "2023-07-02 10:44:52",
    "log_level": "Info",
    "component": "CBS",
    "message": "Starting TrustedInstaller finalization."
  },
  {
    "time": "2023-07-02 10:44:52",
    "log_level": "Info",
    "component": "CBS",
    "message": "Lock: Lock removed: WinlogonNotifyLock, level: 8, total lock:6"
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/CBS.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}),\s+(\S+)\s+(\S+)\s+(.+?)\r?$'
    Keys: [time, log_level, component, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

在 Windows 上读取实际文件时，请先确认编码和读取权限。YAML 中的 Windows 路径可用单引号包围，例如 `'C:\Windows\Logs\CBS\CBS.log'`。
