# 日志过滤

## 简介

`processor_filter_regex` 按字段值筛选日志。每条日志必须满足所有 `Include` 条件且不满足任何 `Exclude` 条件。正则表达式可以匹配子串。要匹配整个值，请同时使用 `^` 和 `$`。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件按字段值正则过滤，不匹配的 Log 被丢弃，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| ---------------------- | ------- | ------------------------------------------------- |
| Include | map[string]string，`{}` | 字段名到正则表达式的映射。只有所有指定字段都存在且各自的值都匹配时才保留日志。 |
| Exclude | map[string]string，`{}` | 字段名到正则表达式的映射。任一指定字段的值匹配时即丢弃日志。 |

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

将 `/home/test-log/processor-filter-regex.log` 解析为 JSON。只保留 `ip` 以 `10.` 开头且 `method` 等于 `POST` 的日志，并排除 `browser` 以 `aliyun` 开头的日志。

* 输入

```bash
echo '{"ip": "10.**.**.**", "method": "POST", "browser": "aliyun-sdk-java"}' >> /home/test-log/processor-filter-regex.log
echo '{"ip": "10.**.**.**", "method": "POST", "browser": "chrome"}' >> /home/test-log/processor-filter-regex.log
echo '{"ip": "192.168.**.**", "method": "POST", "browser": "aliyun-sls-loongcollector"}' >> /home/test-log/processor-filter-regex.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-filter-regex.log
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: false
    ExpandDepth: 1
    ExpandConnector: ""
  - Type: processor_filter_regex
    Include:
      ip: '^10\.'
      method: '^POST$'
    Exclude:
      browser: '^aliyun'
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
  "browser": "chrome",
  "ip": "10.**.**.**",
  "method": "POST"
}
```
