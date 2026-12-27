# 按字段值聚合

## 简介

配置 `aggregator_content_value_group` 后，聚合器将指定字段的值作为分组依据，并将这些字段写入事件组标签。

## 事件能力

列含义见 [概览 · 事件能力列说明](../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 指定指标字段 | 透传 |

## 版本

[Alpha](../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.4.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| --- | --- | --- | --- |
| Type | string | 是 | 固定为 `aggregator_content_value_group`。 |
| GroupKeys | string 数组 | 是 | 非空字段列表。按所有字段的值组合分组。日志支持正文中的字段和 `__tag__:标签名`，指标支持 `__name__`、`__time_nano__`、`__labels__` 及单值指标的 `__value__`。 |
| EnablePackID | bool | 否 | 是否为事件组添加 `__pack_id__` 标签，默认 `true`。 |
| Topic | string | 否 | 输出事件组的 `__topic__` 标签，默认沿用输入组中的值。 |
| ErrIfKeyNotFound | bool | 否 | 日志缺少分组字段时是否记录告警，默认 `false`。缺失的字段按空字符串分组，不会因此丢弃日志。 |

非日志事件如果没有匹配到任何分组字段，会直接传给下游。

## 样例

采集 `/home/test-log/reg.log`，使用 `processor_regex` 提取字段，按 `url` 和 `method` 的组合分组后打印到标准输出。

* 输入

```bash
echo '127.0.0.1 - - [10/Aug/2017:14:57:51 +0800] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"' >> /home/test-log/reg.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/reg.log
processors:
  - Type: processor_regex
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
aggregators:
  - Type: aggregator_content_value_group
    GroupKeys:
      - url
      - method
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

`Tags: true` 会在事件前输出以 `[Event]` 标识的组信息。分别追加 `url` 或 `method` 不同的日志，核对不同组合是否出现在不同的事件组中。
