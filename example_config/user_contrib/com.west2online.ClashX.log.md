# ClashX TCP 访问日志

[English version](com.west2online.ClashX.log.en.md)

## 提供者

[liuw515](https://github.com/liuw515)

## 描述

`com.west2online.ClashX.log` 记录了使用 ClashX 连接网络节点时的访问日志，包括本机的 IP 地址和端口、访问域名以及使用的节点。日志文件可在用户主目录的 `Library/Logs/ClashX` 下查找。

从已导出的 `com.west2online.ClashX.log` 样本提取连接时间、源 IPv4 地址和端口、目标主机和端口、匹配规则与节点。示例只处理带 `[info] [TCP]` 前缀且包含 `match` 和 `using` 的记录。请先脱敏访问域名和节点名称。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/clashx.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
2023/07/13 12:33:52.881  [info] [TCP] 127.0.0.1:64873 --> api.example.org:443 match DomainSuffix(example.org) using Select[Node A]
2023/07/13 12:33:53.010  [info] [UDP] 127.0.0.1:64874 --> 192.0.2.1:53
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。解析后用 `Include` 保留提取到 `event_time` 的记录，未匹配的 UDP 行不会输出。

```json
{
  "event_time": "2023/07/13 12:33:52.881",
  "ip_address": "127.0.0.1",
  "port": "64873",
  "domain_accessed": "api.example.org",
  "destination_port": "443",
  "method": "DomainSuffix(example.org)",
  "internet_node": "Select[Node A]"
}
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/clashx.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}\.\d{3})\s+\[info\] \[TCP\] ([0-9.]+):(\d+) --> ([^:\s]+):(\d+) match (\S+) using (.+)$'
    Keys: [event_time, ip_address, port, domain_accessed, destination_port, method, internet_node]
    NoMatchError: false
  - Type: processor_filter_regex
    Include:
      event_time: '.+'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

`processor_regex` 默认可能保留未匹配的原文并在运行日志里写入片段。这里用 `NoMatchError: false` 关闭未匹配告警，过滤器会丢弃未匹配的行。请先用脱敏文本检查规则覆盖范围，限制日志访问权限。需要发送到 SLS 时，请先核对[目标资源与身份配置](../../docs/cn/plugins/flusher/native/flusher-sls.md)，再替换本地调试输出。
