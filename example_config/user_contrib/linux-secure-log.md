# Linux secure 日志

[English version](linux-secure-log.en.md)

## 提供者

[epicZombie](https://github.com/EpicZombie)

## 描述

本例从已脱敏的 `/var/log/secure` 样本提取传统 syslog 时间、主机、进程名、进程 ID 和正文。`sshd` 后方括号里的数字是进程 ID。此规则要求存在进程 ID，请在受控环境中验证后再接入实际数据。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/secure.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
Jul 13 18:55:11 test-host sshd[17022]: session closed for user demo
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。

```json
{
  "time": "Jul 13 18:55:11",
  "host": "test-host",
  "process": "sshd",
  "pid": "17022",
  "message": "session closed for user demo"
}
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/secure.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^([A-Za-z]{3}\s+\d{1,2} \d{2}:\d{2}:\d{2}) (\S+) ([^\s\[]+)\[(\d+)\]: (.*)$'
    Keys: [time, host, process, pid, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
