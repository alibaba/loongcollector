# C++ glog 日志

[English version](c++-glog.en.md)

## 提供者

[`jyf111`](https://github.com/jyf111)

## 描述

`glog` 是 Google 的一个 C++ 日志库，提供流式风格的 API。

本例处理带完整年月日的 glog 文本。首字符表示严重程度，后面依次是日期、时间、线程 ID、源文件名、行号和正文。若实际前缀只有月日，请同时调整 `StartPattern` 和 `Regex` 中的日期位数。

[文件输入](../../docs/cn/plugins/input/native/input-file.md)按日志前缀合并堆栈行。正则用 `[\s\S]` 匹配换行符，把完整堆栈保存在 `Message` 中。

## 日志输入样例

在[快速开始](../../docs/cn/installation/quick-start.md)的测试实例中单独加载下方 YAML。预先在安装目录中创建 `samples/`，配置生效后向 `./samples/glog.log` 追加以下 UTF-8 文本，最后一行也要带换行符。末条多行记录可能需要等待刷新。

```text
I20220926 21:37:44.070065 3276269 main.cpp:25] print function stack:
#0 worker()
#1 main()
W20220926 21:37:45.112000   923 parser.cpp:11] empty input
```

## 日志输出样例

以下 JSON 仅展示[标准输出](../../docs/cn/plugins/flusher/extended/flusher-stdout.md)中的业务字段。两个对象分别对应两条事件。

```json
[
  {
    "Severity": "I",
    "Date": "20220926",
    "Time": "21:37:44.070065",
    "ThreadID": "3276269",
    "SourceFileName": "main.cpp",
    "LineNo": "25",
    "Message": "print function stack:\n#0 worker()\n#1 main()"
  },
  {
    "Severity": "W",
    "Date": "20220926",
    "Time": "21:37:45.112000",
    "ThreadID": "923",
    "SourceFileName": "parser.cpp",
    "LineNo": "11",
    "Message": "empty input"
  }
]
```

## 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/glog.log
    Multiline:
      StartPattern: '^[IWEF]\d{8} .*'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^([IWEF])(\d{8}) (\d{2}:\d{2}:\d{2}\.\d+)\s+(\d+) ([^:\n]+):(\d+)\] ([\s\S]*)$'
    Keys: [Severity, Date, Time, ThreadID, SourceFileName, LineNo, Message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
