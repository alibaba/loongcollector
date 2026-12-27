# SPL 处理

## 简介

`processor_spl` 使用 SPL 语句处理日志。当前仅支持启用 `WITHSPL` 构建的 Linux 版本，实例参数 `enable_processor_spl` 必须为 `true`（默认值）。请使用原生输入，确保输入事件是日志，并将它作为 `processors` 列表中唯一的处理插件。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 固定为 `processor_spl`。 |
| Script | string | 是 | / | 处理日志的 SPL 语句。`input_file` 默认将原始日志放在 `content` 字段。 |
| TimeoutMilliSeconds | uint32 | 否 | 1000 | 单次 SPL 语句执行超时，单位为毫秒。 |
| MaxMemoryBytes | uint32 | 否 | 52428800 | SPL 引擎可用的最大内存，单位为字节，默认 50 MiB。 |

## 样例

采集文件 `/home/test-log/simple.log`，通过 SPL 解析日志内容并提取字段，将结果输出到标准输出。

* 输入

```plain
127.0.0.1 - - [07/Jul/2022:10:43:30 +0800] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"
```

* 采集配置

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

* 输出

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

更多样例可参考：[iLogtail 2.0 SPL Cookbook](https://cnops.com.cn/articles/prjroogmz6txw2dsqjdgl4u7)
