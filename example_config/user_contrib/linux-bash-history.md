# 带时间戳的 Bash 历史记录

[English version](linux-bash-history.en.md)

## 提供者

[`messixukejia`](https://github.com/messixukejia)

## 描述

Bash 通常会在用户退出交互式 Shell 时，将命令历史保存到用户主目录下的 `.bash_history` 文件中。

本例仅解析已脱敏的测试副本。Bash 历史记录是否写入文件、何时写入以及是否包含时间戳取决于会话设置。历史文件可能被重写，不能用它保证命令审计的完整性。

历史记录可能含有密码、令牌和命令参数。请勿将示例直接指向用户的历史文件。下方使用虚构命令，按以 `#` 开头的 10 位 Unix 秒值识别每条记录的起始行，其余各行合并到命令正文中。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/bash-history.log` 追加以下 UTF-8 文本，最后一行也要带换行符。末条多行记录可能需要等待刷新。

```text
#1685803902
pwd
#1685803906
printf '%s\n' \
  sample
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。两个对象分别对应两条事件。

```json
[
  {
    "epoch": "1685803902",
    "cmd": "pwd",
    "utc_time": "2023-06-03T14:51:42Z"
  },
  {
    "epoch": "1685803906",
    "cmd": "printf '%s\\n' \\\n  sample",
    "utc_time": "2023-06-03T14:51:46Z"
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/bash-history.log
    Multiline:
      StartPattern: '^#\d{10}$'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^#(\d{10})\n([\s\S]+)$'
    Keys: [epoch, cmd]
  - Type: processor_gotime
    SourceKey: epoch
    SourceFormat: seconds
    DestKey: utc_time
    DestFormat: "2006-01-02T15:04:05Z07:00"
    DestLocation: 0
    SetTime: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

如果没有时间戳行，或命令自身包含与起始行相同格式的文本，此规则无法正确确定命令边界。
