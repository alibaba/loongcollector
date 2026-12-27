# Git 提交日志

[English version](Git-commit-log.en.md)

## 提供者

[LH0310](https://github.com/LH0310)

## 描述

每个 Git 仓库都有自己的提交历史，通常可以通过 `git log` 命令查看。执行新的提交操作后，Git 会更新提交历史，但不会自动生成可供采集的文本日志。

下面的 `post-commit` 钩子将当前仓库中新创建的提交追加到专用文件，便于采集。它不回填已有历史，也不会在其他克隆中自动生效。

请先在测试仓库中检查 `core.hooksPath`。未自定义钩子目录时，可用 `git rev-parse --git-path hooks/post-commit` 查看位置。保留已有钩子，合并下列逻辑后授予执行权限。实际接入时，将钩子中的 `log_file` 和 YAML 中的 `FilePaths` 设为同一个绝对路径，预先创建父目录。`umask 077` 使新文件仅对创建者可读写。如果钩子和采集器由不同账号运行，请单独授予采集账号目录遍历和文件读取权限。作者名和提交标题可能含敏感信息，请限制日志的访问权限。

```sh
#!/bin/sh
(
  set -eu
  umask 077
  log_file=/opt/loongcollector/samples/gitlog.txt
  git -c log.showSignature=false log -1 --no-color --no-decorate \
    --format='commit %H%nAuthor: %an%nDate: %aI%n%n    %s' >>"$log_file"
)
```

格式中的 `%H` 是完整提交 ID，`%an` 为作者名，`%aI` 为带时区的作者时间，`%s` 只输出提交标题。下方固定样本可独立使用，无需安装钩子。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/gitlog.txt` 追加以下 UTF-8 文本，最后一行也要带换行符。末条多行记录可能需要等待刷新。

```text
commit 73669da2a51694cac0563fd1c93a79394bfc2e60
Author: Lee
Date: 2023-07-06T19:14:56+08:00

    Document the log format
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。

```json
{
  "hash": "73669da2a51694cac0563fd1c93a79394bfc2e60",
  "author": "Lee",
  "date": "2023-07-06T19:14:56+08:00",
  "message": "Document the log format"
}
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/gitlog.txt
    Multiline:
      StartPattern: '^commit (?:[0-9a-f]{40}|[0-9a-f]{64})$'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^commit ([0-9a-f]{40}|[0-9a-f]{64})\nAuthor: ([^\n]+)\nDate: ([^\n]+)\n\n    (.*)$'
    Keys: [hash, author, date, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
