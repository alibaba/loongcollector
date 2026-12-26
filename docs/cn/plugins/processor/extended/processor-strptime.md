# 日志时间提取（Strptime）

## 简介

`processor_strptime` 插件可从指定字段中提取日志时间，时间格式为 [Linux strptime](https://man7.org/linux/man-pages/man3/strptime.3.html)。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件以 strptime 格式解析时间字段，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.7.0 及以上

## 配置参数

| 参数 | 类型 | 是否必选 | 参数说明 |
| ---------------------- | ------ | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Type | string | 是 | 插件类型，固定为 `processor_strptime`。 |
| SourceKey | string | 否 | 待解析的时间字段名，省略或为空时使用 `time`。 |
| Format | string | 是 | 解析指定字段所使用的时间格式。 |
| AdjustUTCOffset | bool | 否 | 默认 `false`。未指定时区且格式不为 `%s` 时，插件默认使用进程初始化时的本地时区偏移。设为 `true` 并配置 `UTCOffset` 可指定固定偏移。 |
| UTCOffset | int | 否 | 相对 UTC 的偏移秒数，范围为 -43200 至 50400。例如，`28800` 表示 UTC+8。 |
| AlarmIfFail | bool | 否 | 提取失败时是否告警，默认为 true。 |
| KeepSource | bool | 否 | 是否保留源字段，默认为 true。 |
| EnablePreciseTimestamp | bool | 否 | 默认 `false`。开启后还会将解析出的 Unix 时间戳以十进制字符串写入 `PreciseTimestampKey` 指定的字段。 |
| PreciseTimestampKey | string | 否 | 保存高精度时间戳的字段。默认值为 precise_timestamp 字段。 |
| PreciseTimestampUnit | string | 否 | 额外字段的单位。可选 `ms`（毫秒）、`us`（微秒）、`ns`（纳秒）。省略或值无法识别时使用 `ms`。 |

* 对于包含 `%z` 的时间或 Unix 时间戳 `%s`，请勿额外设置固定偏移，以免重复调整。
* `Format: "%s"` 只取前 10 个字节。请先确认输入为 10 位秒时间戳。较短的输入可能导致处理失败，较长的输入会丢失后续数字。要解析毫秒、微秒或纳秒整数，请使用 [`processor_gotime`](processor-gotime.md) 并指定对应单位。
* 事件时间的亚秒精度由 [`global.EnableTimestampNanosecond`](../../../configuration/collection-config.md) 控制，默认关闭。它与额外的高精度时间戳字段相互独立。

## 示例

### 示例 1

以格式 `%Y/%m/%d %H:%M:%S` 解析字段 `log_time` 的值作为日志时间，时区使用机器时区，此处假设为东八区。

配置详情及处理结果如下：

* 输入

```json
{"log_time": "2016/01/02 12:59:59"}
```

* 配置详情

```yaml
processors:
  - Type: processor_strptime
    SourceKey: log_time
    Format: "%Y/%m/%d %H:%M:%S"
```

* 配置后结果

```json
{
    "log_time": "2016/01/02 12:59:59",
    "Log.Time": 1451710799
}
```

（`Log.Time` 为解析得到的日志时间字段示意。）

### 示例 2

时间格式同示例 1，但是配置中指定日志时区为东七区。

配置详情及处理结果如下：

* 输入

```json
{"log_time": "2016/01/02 12:59:59"}
```

* 配置详情

```yaml
processors:
  - Type: processor_strptime
    SourceKey: log_time
    Format: "%Y/%m/%d %H:%M:%S"
    AdjustUTCOffset: true
    UTCOffset: 25200
```

* 配置后结果

```json
{
    "log_time": "2016/01/02 12:59:59",
    "Log.Time": 1451714399
}
```

（`Log.Time` 为按东七区调整后的日志时间示意。）
