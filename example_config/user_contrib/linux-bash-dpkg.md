# Debian 和 Ubuntu 的 dpkg 日志

[English version](linux-bash-dpkg.en.md)

## 提供者

[Lr-Young](https://github.com/Lr-Young)

## 描述

`dpkg` 是 Debian 和基于 Debian 的系统中主要的**包管理工具**之一，可以用来安装、构建、卸载和管理 `deb` 格式的软件包。`dpkg.log` 记录了使用 dpkg 管理软件包的过程。

`/var/log/dpkg.log` 中的记录有多种格式。本例处理带软件包名称和版本的操作与状态行。`status` 后的状态可能包含连字符。新旧版本同时出现时，第二个版本保存在 `extra` 中。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/dpkg.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
2023-07-08 10:44:34 upgrade git:amd64 1:2.25.1-1ubuntu3.10 1:2.25.1-1ubuntu3.11
2023-07-08 10:44:35 status half-configured git:amd64 1:2.25.1-1ubuntu3.11
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。两个对象分别对应两条事件。

```json
[
  {
    "date": "2023-07-08",
    "time": "10:44:34",
    "action": "upgrade",
    "package": "git:amd64",
    "version": "1:2.25.1-1ubuntu3.10",
    "extra": "1:2.25.1-1ubuntu3.11"
  },
  {
    "date": "2023-07-08",
    "time": "10:44:35",
    "action": "status half-configured",
    "package": "git:amd64",
    "version": "1:2.25.1-1ubuntu3.11"
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/dpkg.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2}) (\d{2}:\d{2}:\d{2}) (status [\w-]+|install|upgrade|configure|remove|purge|trigproc) (\S+) (\S+)(?: (.+))?$'
    Keys: [date, time, action, package, version, extra]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
