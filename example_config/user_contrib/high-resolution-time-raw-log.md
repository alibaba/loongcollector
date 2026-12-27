# 提取毫秒时间并保留日志原文

[English version](high-resolution-time-raw-log.en.md)

## 描述

本例读取行首的本地时间，按 UTC+8 解析，将其设为事件时间，并在 `precise_timestamp` 中输出 Unix 毫秒字符串。`messages` 保留原文，便于对照。

[时间解析插件](../../docs/cn/plugins/processor/extended/processor-strptime.md)使用 `%f` 解析小数秒。`UTCOffset` 的单位是秒，`28800` 表示 UTC+8。`global.EnableTimestampNanosecond` 控制事件时间是否保留亚秒部分，`PreciseTimestampUnit` 单独控制附加字段的单位。

### 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/precise.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
2023-06-30 15:06:14.812 INFO [pool-1-thread-2] HttpServer:27 - Request 1 handled
```

### 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。事件的 `timestamp` 为 Unix 纳秒值 `1688108774812000000`。

```json
{
  "messages": "2023-06-30 15:06:14.812 INFO [pool-1-thread-2] HttpServer:27 - Request 1 handled",
  "time": "2023-06-30 15:06:14.812",
  "precise_timestamp": "1688108774812"
}
```

## 采集配置

```yaml
enable: true
global:
  EnableTimestampNanosecond: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/precise.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3}) .*$'
    Keys: [time]
    KeepingSourceWhenParseFail: true
    KeepingSourceWhenParseSucceed: true
    RenamedSourceKey: messages
  - Type: processor_strptime
    SourceKey: time
    Format: "%Y-%m-%d %H:%M:%S.%f"
    AdjustUTCOffset: true
    UTCOffset: 28800
    EnablePreciseTimestamp: true
    PreciseTimestampUnit: ms
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

若要发送到 SLS，请先核对目标服务允许写入的时间范围，并按[发送插件](../../docs/cn/plugins/flusher/native/flusher-sls.md)配置目标资源。历史样本用于本地验证，请用当前时间的日志验证远端写入。
