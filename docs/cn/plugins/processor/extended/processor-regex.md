# 正则

## 简介

`processor_regex` 使用正则表达式从文本日志中提取字段。

若这是流水线中的首个解析步骤，建议优先使用[正则解析原生处理插件](../native/processor-parse-regex-native.md)。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件以正则提取字段，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| ------------ | -------- | ---- | ------------------------------------------------------------------------- |
| Type | string | 是 | 固定为 `processor_regex`。 |
| SourceKey | string | 否 | 源字段名。省略时读取第一个内容字段。含多个字段时建议显式指定，避免依赖字段顺序。 |
| Regex | string | 是 | 使用圆括号标记要提取的捕获组。 |
| Keys | []string | 是 | 按捕获组顺序指定字段名，例如 `["ip", "time", "method"]`。捕获组数少于字段名数量时解析失败。 |
| NoKeyError | bool | 否 | 找不到源字段时是否记录告警，默认 `false`。 |
| NoMatchError | bool | 否 | 正则不匹配或捕获组不足时是否记录告警，默认 `true`。 |
| KeepSource | bool | 否 | 默认 `false`，匹配成功后移除源字段。设为 `true` 时仍应避免提取的字段与源字段同名，以免覆盖原值。 |
| FullMatch | bool | 否 | 默认 `false`，允许提取部分匹配结果。设为 `true` 时，匹配范围必须覆盖整个源字段值。 |
| KeepSourceIfParseError | bool | 否 | 当 `KeepSource` 为 `false` 时，解析失败是否保留源字段。默认 `true`。 |

可选捕获组未参与匹配时，不会生成该组对应的字段。整体匹配仍可成功，源字段会按 `KeepSource` 的设置处理。未匹配告警可能包含源字段的片段，请限制日志访问权限。

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

采集 `/home/test-log/` 路径下的 `reg.log` 文件，按正则表达式提取字段。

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
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "ip": "127.0.0.1",
    "time": "10/Aug/2017:14:57:51",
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
