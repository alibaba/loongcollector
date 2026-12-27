# 过滤原生处理插件

## 简介

`processor_filter_regex_native` 插件根据事件字段内容来过滤事件。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v2.0.4 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型，固定为 `processor_filter_regex_native`。 |
| ConditionExp | object | 否 | 无 | 实验性条件表达式，支持 `and`、`or`、`not` 和 `regex`。例如 `{"operator":"and","operands":[{"key":"k1","type":"regex","exp":"v1"},{"key":"k2","type":"regex","exp":"v2"}]}`。 |
| FilterKey | []string | 条件必填 | 空 | 使用字段列表时填写。多个字段的条件必须同时满足。 |
| FilterRegex | []string | 条件必填 | 空 | 与 `FilterKey` 同时配置。两个非空列表必须等长，按位置对应。 |
| Include | map[string]string | 否 | 空 | 按字段名指定正则表达式。多个条件必须同时满足。 |
| DiscardingNonUTF8 | bool | 否 | false | 是否将字段中的非 UTF-8 字节替换为空格（键与值都会检查）。 |

一次只使用一组过滤规则。`ConditionExp` 优先级最高，其次是配对的 `FilterKey` 和 `FilterRegex`，最后是 `Include`。三组均未指定时放行所有事件。正则表达式使用 Boost 全匹配。例如，若要检查字段值是否包含 `error`，可使用 `.*error.*`。`DiscardingNonUTF8` 独立生效，作用于已经通过过滤的事件。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集文件 `/home/test-log/reg.log`，通过正则表达式解析日志内容并提取字段，然后只采集 method 为 POST 或 PUT 且状态码为 200 的日志，将结果写入标准输出。

* 输入

```plain
127.0.0.1 - - [07/Jul/2022:10:43:30 +0800] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"
127.0.0.1 - - [07/Jul/2022:10:44:30 +0800] "Get /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/reg.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: ([\d\.]+) \S+ \S+ \[(\S+) \S+\] \"(\w+) ([^\\"]*)\" ([\d\.]+) (\d+) (\d+) (\d+|-) \"([^\\"]*)\" \"([^\\"]*)\"
    Keys:
      - ip
      - time
      - method
      - url
      - request_time
      - request_length
      - status
      - length
      - ref_url
      - browser
  - Type: processor_filter_regex_native
    FilterKey:
      - method
      - status
    FilterRegex:
      - ^(POST|PUT)$
      - ^200$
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
