# Thunderbird 高性能计算系统日志

[English version](hpc-thunderbird-log-info.en.md)

## 提供者

[`Jiang-Weibo`](https://github.com/Jiang-Weibo)

## 描述

本例选用 [Loghub](https://github.com/logpai/loghub) 中 Thunderbird 日志的文本格式。样本含时间戳、日期、主机、当地时间、来源和消息。首列按时间戳文本保留，第 3 列是主机名。不同程序的消息中可能出现冒号，因此用来源后的第一组冒号和空格分隔正文。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/thunderbird.log` 追加以下 UTF-8 文本，最后一行也要带换行符。

```text
1131566491 2005.11.09 eadmin1 Nov 9 12:01:31 src@eadmin1 crond(pam_unix)[1205]: session closed for user root
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。

```json
{
  "epoch": "1131566491",
  "date": "2005.11.09",
  "host": "eadmin1",
  "time": "Nov 9 12:01:31",
  "source": "src@eadmin1 crond(pam_unix)[1205]",
  "details": "session closed for user root"
}
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/thunderbird.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d+)\s+(\d{4}\.\d{2}\.\d{2})\s+(\S+)\s+([A-Za-z]{3}\s+\d{1,2} \d{2}:\d{2}:\d{2})\s+(.+?): (.*)$'
    Keys: [epoch, date, host, time, source, details]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
