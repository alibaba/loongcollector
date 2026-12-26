# tcpdump 文本日志

[English version](linux-tcpdump.en.md)

## 提供者

[`jyf111`](https://github.com/jyf111)

## 描述

本例仅处理已脱敏的 tcpdump 文本，不读取二进制抓包文件。用 `processor_filter_regex` 保留 `Flags` 中含 `S`（SYN）或 `F`（FIN）的行，也能识别同时带有 ACK 的组合标志。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/tcpdump.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
13:45:51.894506 IP 192.0.2.10.30001 > 192.0.2.20.80: Flags [S], seq 100, win 64240, length 0
13:45:51.895010 IP 192.0.2.20.80 > 192.0.2.10.30001: Flags [.], ack 1, win 8192, length 0
13:45:51.900007 IP 192.0.2.10.30001 > 192.0.2.20.80: Flags [F.], seq 3, ack 7, win 4100, length 0
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。单独的 ACK 行被过滤。

```json
[
  {
    "flags": "S",
    "endpoints": "192.0.2.10.30001 > 192.0.2.20.80"
  },
  {
    "flags": "F.",
    "endpoints": "192.0.2.10.30001 > 192.0.2.20.80"
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/tcpdump.log
processors:
  - Type: processor_filter_regex
    Include:
      content: ' Flags \[[^\]]*[SF][^\]]*\]'
  - Type: processor_regex
    SourceKey: content
    Regex: '^\S+ IP6? (.+ > .+): Flags \[([^\]]+)\], .*$'
    Keys: [endpoints, flags]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
