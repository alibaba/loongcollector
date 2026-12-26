# Linux auth.log 认证日志

[English version](linux-var-log-auth.en.md)

## 提供者

[`shouao.chen`](https://github.com/shouao)

## 描述

本例处理从 `/var/log/auth.log` 导出的脱敏文本。适用于包含完整日期、主机名、程序标签和消息的行，示例时间按 UTC+8 解释。传统 syslog 的月日格式可参考 [secure 日志](linux-secure-log.md)。

请先确认日志时间格式和时区。`SourceLocation` 指定源时区相对 UTC 的小时数，`DestLocation` 设为 0 时生成 UTC 时间字符串。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/auth.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
2023-07-11 23:48:03 test-host sshd[2408098]: session opened for demo
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。

```json
{
  "time": "2023-07-11 23:48:03",
  "hostname": "test-host",
  "logtag": "sshd[2408098]",
  "msg": "session opened for demo",
  "utc_time": "2023-07-11T15:48:03Z"
}
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/auth.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) (\S+) (\S+): (.+)$'
    Keys: [time, hostname, logtag, msg]
  - Type: processor_gotime
    SourceKey: time
    SourceFormat: "2006-01-02 15:04:05"
    SourceLocation: 8
    DestKey: utc_time
    DestFormat: "2006-01-02T15:04:05Z07:00"
    DestLocation: 0
    SetTime: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

若改用 [SLS 输出](../../docs/cn/plugins/flusher/native/flusher-sls.md)，请限制目标资源的访问权限，并使用当前时间的脱敏数据验证投递。
