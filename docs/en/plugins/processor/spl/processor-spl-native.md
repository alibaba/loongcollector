# SPL processing

## Overview

`processor_spl` processes logs with SPL statements. It requires a Linux build with `WITHSPL` and the instance setting `enable_processor_spl` set to `true` (the default). Use a native input that produces log events and make this plugin the only entry in `processors`.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `processor_spl`. |
| Script | string | Yes | / | The SPL statement to run. By default, `input_file` puts the raw log in the `content` field. |
| TimeoutMilliSeconds | uint32 | No | 1000 | Timeout in milliseconds for each execution of the SPL statement. |
| MaxMemoryBytes | uint32 | No | 52428800 | Maximum memory the SPL engine can use, in bytes. The default is 50 MiB. |

## Examples

Collect `/home/test-log/simple.log`, extract fields with SPL, and write the results to standard output.

* Input

```plain
127.0.0.1 - - [07/Jul/2022:10:43:30 +0800] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/simple.log
processors:
  - Type: processor_spl
    Script: |
      *
      | parse-regexp content, '([\d\.]+) \S+ \S+ \[(\S+) \S+\] \"(\w+) ([^\\"]*)\" ([\d\.]+) (\d+) (\d+) (\d+|-) \"([^\\"]*)\" \"([^\\"]*)\"' as ip, time, method, url, request_time, request_length, status, length, ref_url, browser
      | project-away content
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "ip": "127.0.0.1",
    "time": "07/Jul/2022:10:43:30",
    "method": "POST",
    "url": "/PutData?Category=YunOsAccountOpLog",
    "request_time": "0.024",
    "request_length": "18204",
    "status": "200",
    "length": "37",
    "ref_url": "-",
    "browser": "aliyun-sdk-java"
}
```

For more examples, see the [iLogtail 2.0 SPL Cookbook](https://cnops.com.cn/articles/prjroogmz6txw2dsqjdgl4u7).
