# rsync 文件同步日志

[English version](rsync-log-file.en.md)

## 提供者

[`idawnlight`](https://github.com/idawnlight)

## 描述

使用 `--log-file` 时，rsync 会在消息前写入时间和进程 ID。以下命令用 `%i` 表示变更类型、`%n` 表示文件名、`%L` 表示链接目标。示例按 UTC+8 解析本地时间。

可用以下 Bash 命令在临时目录生成测试日志。需要支持 `--log-file-format` 的 rsync 版本。命令会显示日志路径。要验证这些日志，请将配置中的路径改为该文件的绝对路径。也可以直接使用下方固定样本。

```bash
(
  set -eu
  work=$(mktemp -d)
  cd "$work"
  mkdir in out
  printf '%s\n' 'log sample' >'in/hello world.txt'
  ln -s 'hello world.txt' in/latest
  rsync -a --itemize-changes --log-file="$PWD/rsync.log" \
    --log-file-format='%i %n%L' in/ out/
  printf '%s\n' "$PWD/rsync.log"
)
```

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/rsync.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
2023/07/11 23:01:36 [89634] building file list
2023/07/11 23:01:36 [89634] >f+++++++++ hello world.txt
2023/07/11 23:01:36 [89634] cL+++++++++ latest -> hello world.txt
2023/07/11 23:01:36 [89634] .d..t.... output/
2023/07/11 23:01:36 [89634] *deleting old file.txt
2023/07/11 23:01:36 [89634] hf+++++++++ saved => hello world.txt
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。后三条是补充的固定样本，用来检查短标记、删除记录和硬链接。上方命令只在临时目录中复制文件和符号链接。

```json
[
  {
    "log_time": "2023/07/11 23:01:36",
    "pid": "89634",
    "message": "building file list",
    "utc_time": "2023-07-11T15:01:36Z"
  },
  {
    "pid": "89634",
    "itemize": ">f+++++++++",
    "path": "hello world.txt"
  },
  {
    "pid": "89634",
    "itemize": "cL+++++++++",
    "path": "latest",
    "link_target": "hello world.txt"
  },
  {
    "itemize": ".d..t....",
    "path": "output/"
  },
  {
    "itemize": "*deleting",
    "path": "old file.txt"
  },
  {
    "itemize": "hf+++++++++",
    "path": "saved",
    "link_target": "hello world.txt"
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/rsync.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}) \[(\d+)\] (.*)$'
    Keys: [log_time, pid, message]
  - Type: processor_regex
    SourceKey: message
    Regex: '^([<>ch.][fdLDS]\S{7}(?:\S{2})?|\*deleting) +(.+?)(?: (?:->|=>) (.+))?$'
    Keys: [itemize, path, link_target]
    KeepSource: true
    NoMatchError: false
  - Type: processor_gotime
    SourceKey: log_time
    SourceFormat: "2006/01/02 15:04:05"
    SourceLocation: 8
    DestKey: utc_time
    DestFormat: "2006-01-02T15:04:05Z07:00"
    DestLocation: 0
    SetTime: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

规则兼容样本中的 9 位和 11 位变更标记，也识别 `*deleting`。文件名本身含有带空格的 `->` 或 `=>` 分隔符时，请按实际命名规则修改解析方式。用于其他时区时，请调整 `SourceLocation`。
