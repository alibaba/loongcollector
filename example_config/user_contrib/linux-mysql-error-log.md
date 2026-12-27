# MySQL 错误日志

[English version](linux-mysql-error-log.en.md)

## 提供者

[`alph00`](https://github.com/alph00)

## 描述

错误日志（Error Log）是 MySQL 中最常用的一种日志，主要记录 MySQL 服务器启动和停止过程中的信息，以及服务器在运行过程中发生的故障和异常情况。例如，mysqld 检测到某个表需要检查或修复时，可能会将相关信息写入错误日志。

以下规则适用于带 UTC 时间、线程 ID、优先级、错误码和子系统的 MySQL 文本日志。提取字段后，只排除成功解析出 `priority` 且值为 `System` 的消息。未匹配的行没有该字段，默认仍会保留原文。使用其他日志格式时请先调整解析规则。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/mysql-error.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
2023-07-08T17:51:01.873571Z 1 [System] [MY-013576] [InnoDB] InnoDB initialization has started.
2023-07-08T17:51:03.209853Z 0 [Warning] [MY-010068] [Server] CA certificate ca.pem is self signed.
2023-07-08T17:51:03.209889Z 0 [System] [MY-013602] [Server] Channel mysql_main configured to support TLS.
service manager: test message
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。两条 `System` 日志被排除。`Warning` 消息和不符合此格式的测试行均保留，原文字节按文本展示。

```json
[
  {
    "logged": "2023-07-08T17:51:03.209853Z",
    "thread_id": "0",
    "priority": "Warning",
    "error_code": "MY-010068",
    "subsystem": "Server",
    "info": "CA certificate ca.pem is self signed."
  },
  {
    "content": "service manager: test message"
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/mysql-error.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d+Z) (\d+) \[(\w+)\] \[(MY-\d+)\] \[([^\]]+)\] (.*)$'
    Keys: [logged, thread_id, priority, error_code, subsystem, info]
  - Type: processor_filter_regex
    Exclude:
      priority: '^System$'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
