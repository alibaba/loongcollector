# 日志限速

## 简介

`processor_rate_limit` 使用令牌桶对日志限速。桶初始为满，每放行一条日志消耗一个令牌，令牌按设定速率持续补充。桶内令牌不足时，新日志被丢弃。

例如设置 `Fields: [ip]` 和 `Limit: "10/s"` 后，同一 IP 的不同请求共享一个桶。空闲后可突发放行最多十条日志，随后随着令牌补充继续放行。任意一秒内的实际放行量可能超过十条。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件按索引限速，超限的 Log 被丢弃，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v2.0.4 及以上

## 配置参数

| 参数 | 类型，默认值 | 说明 |
| ---------------------- | ------- | ------------------------------------------------- |
| Type | string，必填 | 固定为 `processor_rate_limit`。 |
| Fields | []string，`[]` | 按字段名字典序排列，再用 `_` 拼接各字段值作为令牌桶的键。缺失的字段按空字符串处理。字段值中也含 `_` 时，不同组合可能共用一个桶。省略时所有日志共用一个桶。 |
| Limit | string，必填 | 形式为 `数量/单位`，支持 `s`、`m`、`h`，分别表示秒、分钟、小时。桶容量取数量值，请使用不小于 1 的数值。例如每分钟一条写成 `1/m`。 |

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

* 输入

连续写入下面三条日志。若它们在一个令牌的补充时间内到达，只有第一条会通过。若写入或处理间隔较长，输出条数可能增加。

```bash
echo '{"ip": "10.**.**.**", "method": "POST", "browser": "aliyun-sdk-java"}' >> /home/test-log/processor-rate-limit.log
echo '{"ip": "10.**.**.**", "method": "POST", "browser": "aliyun-sdk-java"}' >> /home/test-log/processor-rate-limit.log
echo '{"ip": "10.**.**.**", "method": "POST", "browser": "aliyun-sdk-java"}' >> /home/test-log/processor-rate-limit.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/processor-rate-limit.log
processors:
  - Type: processor_json
    SourceKey: content
    KeepSource: false
    ExpandDepth: 1
    ExpandConnector: ""
  - Type: processor_rate_limit
    Fields:
      - "ip"
    Limit: "1/s"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
  "browser": "aliyun-sdk-java",
  "ip": "10.**.**.**",
  "method": "POST"
}
```
