# Redis MONITOR 日志

[English version](redis-monitor.en.md)

## 提供者

[`YangZhang-dev`](https://github.com/YangZhang-dev)

## 描述

本例处理已脱敏的 Redis `MONITOR` 输出，提取 Unix 秒值、数据库编号、客户端 IPv4 地址、端口和完整的命令文本。将全部命令参数作为一个字段保留，避免只取得最后一个参数。

`MONITOR` 可能影响服务性能，输出中也可能含有敏感数据。请直接使用下方模拟输入。此规则不适用于 Unix 域套接字、IPv6 地址或脚本产生的其他客户端标识。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/redis-monitor.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
1688222331.238859 [11 192.0.2.10:60531] "PING"
1688222332.151250 [11 192.0.2.10:60531] "SET" "sample" "hello world"
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。两个对象分别对应两条事件。

```json
[
  {
    "epoch": "1688222331.238859",
    "db": "11",
    "ip": "192.0.2.10",
    "port": "60531",
    "command": "\"PING\""
  },
  {
    "epoch": "1688222332.151250",
    "db": "11",
    "ip": "192.0.2.10",
    "port": "60531",
    "command": "\"SET\" \"sample\" \"hello world\""
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/redis-monitor.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d+\.\d+) \[(\d+) ([0-9.]+):(\d+)\] (".*")$'
    Keys: [epoch, db, ip, port, command]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
