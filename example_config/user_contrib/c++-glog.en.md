# C++ glog logs

[Chinese version](c++-glog.md)

## Contributor

[`jyf111`](https://github.com/jyf111)

## Description

Google's `glog` is a C++ logging library with a stream-based API.

This example parses glog entries with a full year, month, and day. The first character indicates severity, followed by the date, time, thread ID, source file, line number, and message. If your prefix includes only the month and day, adjust the number of date digits in both `StartPattern` and `Regex`.

The [file input](../../docs/en/plugins/input/native/input-file.md) uses the log prefix to group stack trace lines into a single event. The regular expression uses `[\s\S]` to match line breaks and stores the entire stack trace in `Message`.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/glog.log`. End the last line with a newline. Allow time for the collector to flush the last multiline event.

```text
I20220926 21:37:44.070065 3276269 main.cpp:25] print function stack:
#0 worker()
#1 main()
W20220926 21:37:45.112000   923 parser.cpp:11] empty input
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). Each object represents a separate event.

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

## Collection configuration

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
