# Linux 内核日志

[English version](linux-kern-log.en.md)

## 提供者

[`sunrisefromdark`](https://github.com/sunrisefromdark)

## 描述

内核是操作系统的核心组件，负责管理系统资源。Ubuntu 等系统可以通过系统日志服务将内核消息写入 `/var/log/kern.log`。

本例解析传统 syslog 前缀和方括号内的内核时间。`uptime_seconds` 是相对时间，请勿把它当作 Unix 时间戳。只有 systemd 日志的主机可参考 [Journal 采集](../../docs/cn/plugins/input/extended/service-journal.md)。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/kern.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
Jul 16 17:24:45 demo-host kernel: [    5.638951] device ready
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。

```json
{
  "datetime": "Jul 16 17:24:45",
  "host": "demo-host",
  "uptime_seconds": "5.638951",
  "message": "device ready"
}
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/kern.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^([A-Za-z]{3}\s+\d{1,2} \d{2}:\d{2}:\d{2}) (\S+) kernel:\s+\[\s*(\d+(?:\.\d+)?)\]\s+(.*)$'
    Keys: [datetime, host, uptime_seconds, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
