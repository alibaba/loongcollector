# 时间解析原生处理插件

## 简介

`processor_parse_timestamp_native` 解析日志中的时间字段并更新事件时间戳。字段不存在或解析失败时，保留原事件。成功解析后，若 Unix 时间戳的整数秒部分小于或等于 0，则丢弃该事件。

持续采集默认还会丢弃与当前时间相差超过 43200 秒的历史事件（`ilogtail_discard_old_data` 和 `ilogtail_discard_interval`）。导入历史日志时可使用[一次性文件采集](../../input/native/input-static-file-onetime.md)，该模式不按上述时间差丢弃事件。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v2.0.0 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型，固定为 `processor_parse_timestamp_native`。 |
| SourceKey | string | 是 | / | 源字段名。 |
| SourceFormat | string | 是 | / | 从字段开头匹配的时间格式，见表 1。匹配成功后，剩余文本可以不参与解析。 |
| SourceTimezone | string | 否 | 空 | 日历时间默认按采集器本地时区解析。可用 `GMT+HH:MM` 或 `GMT-HH:MM` 指定固定偏移，例如 `GMT+08:00`。解析 Unix 秒值时请留空。 |
| SourceYear | int | 否 | -1 | 已解析到年份时，以日志为准。缺少年份时，默认的 `-1` 不补年份，可能导致事件被丢弃。正数指定年份，`0` 按采集器本地日期推断年份。 |

`SourceYear: 0` 通常使用当年。12 月 31 日读到 1 月 1 日的日志时使用下一年，1 月 1 日读到 12 月 31 日的日志时使用上一年。导入历史日志时请明确指定年份。

* 表 1：时间格式

| **时间格式** | **说明** | **示例** |
| --- | --- | --- |
| %a | 英文星期缩写。 | Fri |
| %A | 英文星期全称。 | Friday |
| %b、%h | 英文月份缩写。 | Jan |
| %B | 英文月份全称。 | January |
| %d、%e | 月内日期，1 至 31，允许前导零。若日期前有空格，请在格式串中保留空格。 | 7, 07, 31 |
| %H、%k | 24 小时制的小时，0 至 23。 | 22 |
| %I、%l | 12 小时制的小时，1 至 12，配合 `%p` 使用。 | 11 |
| %m | 月份，1 至 12。 | 08 |
| %M | 分钟，0 至 59。 | 59 |
| %n、%t | 零个或多个空白字符。 | 空格或制表符 |
| %p | 上午或下午，放在 12 小时制的小时之后。 | AM, PM |
| %r | 等同于 `%I:%M:%S %p`。 | 11:59:59 AM |
| %R | 等同于 `%H:%M`。 | 23:59 |
| %S | 秒，通常为 0 至 59。 | 59 |
| %y | 两位年份。单独使用时，00 至 68 对应 2000 至 2068 年，69 至 99 对应 1969 至 1999 年。 | 04, 98 |
| %Y | 四位年份。 | 2004, 1998 |
| %C | 世纪数，可与 `%y` 组合。 | 20 |
| %j | 年内序号，1 至 366。 | 365 |
| %u | 星期序号，1 为周一，7 为周日。 | 2 |
| %U | 周序号，周日为一周的开始，00 至 53。 | 23 |
| %V | ISO 周序号，周一为一周的开始。 | 24 |
| %g、%G | 两位或完整的 ISO 周所属年份。 | 20, 2020 |
| %w | 星期序号，0 为周日，6 为周六。 | 5 |
| %W | 周序号，周一为一周的开始，00 至 53。 | 23 |
| %c | 等同于 `%a %b %d %H:%M:%S %Y`。 | Fri Nov 20 14:12:58 2020 |
| %x、%D | 等同于 `%m/%d/%y`。 | 11/20/20 |
| %F | 等同于 `%Y-%m-%d`。 | 2020-11-20 |
| %X、%T | 等同于 `%H:%M:%S`。 | 11:59:59 |
| %s | Unix 秒时间戳。值为 `0` 时解析失败，保留原事件时间。 | 1476187251 |
| %f | 秒的小数部分，至少一位数字，超过九位时只取前九位。小数点需单独写入格式串，例如 `%s.%f`。 | 187340 |
| %z、%Z | 时间中的偏移量或时区标记。请用 `SourceTimezone` 明确指定换算所用的固定偏移。 | +0800, UTC |
| %% | 匹配字面量 `%`。 | % |

使用日历时间时请包含月和日。解析器不会根据周序号、星期或年内序号推算月日。对于带时区后缀的日志，单靠 `%z`、`%Z` 或字段末尾的偏移量不能保证正确换算。建议先提取日期和时间，按偏移量分别配置采集任务。具体规则见 [Strptime.cpp](https://github.com/alibaba/loongcollector/blob/main/core/common/Strptime.cpp) 和 [TimeUtil.cpp](https://github.com/alibaba/loongcollector/blob/main/core/common/TimeUtil.cpp)。

## 样例

先将以下输入写入 `/home/test-log/reg.log`，再将示例保存到 `conf/onetime_pipeline_config/local/`。正则表达式提取 `time`，时间解析插件按 UTC 解析到微秒。

* 输入

```plain
127.0.0.1 - - [2023-12-28T08:07:12.187340] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"
```

* 采集配置

```yaml
enable: true
global:
  ExcutionTimeout: 600
  EnableTimestampNanosecond: true
inputs:
  - Type: input_static_file_onetime
    FilePaths:
      - /home/test-log/reg.log
processors:
  - Type: processor_parse_regex_native
    SourceKey: content
    Regex: '^(\S+) \S+ \S+ \[([^\]]+)\] "(\w+) ([^"]*)" ([\d.]+) (\d+) (\d+) (\d+|-) "([^"]*)" "([^"]*)"$'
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
  - Type: processor_parse_timestamp_native
    SourceKey: time
    SourceFormat: '%Y-%m-%dT%H:%M:%S.%f'
    SourceTimezone: GMT+00:00
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

以下为输出节选。`timestamp` 的单位为纳秒。

```json
{
    "ip": "127.0.0.1",
    "time": "2023-12-28T08:07:12.187340",
    "method": "POST",
    "url": "/PutData?Category=YunOsAccountOpLog",
    "request_time": "0.024",
    "request_length": "18204",
    "status": "200",
    "length": "37",
    "ref_url": "-",
    "browser": "aliyun-sdk-java",
    "timestamp": 1703750832187340000
}
```
