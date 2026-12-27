# Apache HTTP Server 错误日志

[English version](linux-apache-errorlog.en.md)

## 提供者

[`Gump9`](https://github.com/Gump9)

## 描述

`Apache ErrorLog` 记录 Apache HTTP Server 运行时的错误、警告等诊断信息。错误日志中的消息有不同的严重级别。

本例用 [Grok](../../docs/cn/plugins/processor/extended/processor-grok.md) 解析含 `pid`、`tid` 和客户端信息的错误记录。`client` 保留地址和端口，避免按冒号切分 IPv6 地址。若实际日志缺少线程号或客户端信息，需要调整匹配模式。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/apache-error.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
[Thu May 12 08:28:57.652118 2011] [core:error] [pid 8777:tid 4326490112] [client ::1:58619] File does not exist: /usr/local/apache2/htdocs/favicon.ico
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。

```json
{
  "log_time": "Thu May 12 08:28:57.652118 2011",
  "module": "core",
  "severity": "error",
  "pid": "8777",
  "tid": "4326490112",
  "client": "::1:58619",
  "message": "File does not exist: /usr/local/apache2/htdocs/favicon.ico"
}
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/apache-error.log
processors:
  - Type: processor_grok
    SourceKey: content
    KeepSource: false
    Match:
      - >-
        ^\[%{DATA:log_time}\] \[%{WORD:module}:%{WORD:severity}\]
        \[pid %{NUMBER:pid}:tid %{NUMBER:tid}\] \[client %{DATA:client}\]
        %{GREEDYDATA:message}$
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
