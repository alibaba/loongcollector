# Django 应用调试日志

[English version](django-user-debug-log.en.md)

## 提供者

[mattquminzhi](https://github.com/quminzhi)

## 描述

Django 应用的服务日志包括系统调试日志、开发者自定义调试日志、RESTful 访问日志等。本样例主要展示如何使用 LoongCollector 采集开发者自定义的应用日志。

本例处理由应用日志格式器写出的单行消息，时间和级别各占一对方括号。先筛选 `DEBUG`、`INFO`、`WARNING`、`ERROR` 和 `CRITICAL` 消息，再提取字段。HTTP 访问行不符合此格式。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/django-app.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
[11/Jul/2023 21:37:50] [INFO] Starting example application
[11/Jul/2023 21:37:54] "GET /status HTTP/1.1" 200 82
[11/Jul/2023 21:37:55] [ERROR] Missing template
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。两个对象分别对应两条事件。

```json
[
  {
    "time": "11/Jul/2023 21:37:50",
    "severity": "INFO",
    "message": "Starting example application"
  },
  {
    "time": "11/Jul/2023 21:37:55",
    "severity": "ERROR",
    "message": "Missing template"
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/django-app.log
processors:
  - Type: processor_filter_regex
    Include:
      content: '^\[[^\]]+\] \[(DEBUG|INFO|WARNING|ERROR|CRITICAL)\] '
  - Type: processor_regex
    SourceKey: content
    Regex: '^\[([^\]]+)\] \[([A-Z]+)\] (.*)$'
    Keys: [time, severity, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
