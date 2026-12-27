# Native timestamp parser

## Overview

`processor_parse_timestamp_native` parses a time field in a log and updates the event timestamp. If the field is missing or parsing fails, the event passes through unchanged. After a successful parse, the processor drops events whose Unix timestamp has a whole-second component of 0 or less.

By default, continuous collection also drops events older than 43,200 seconds (`ilogtail_discard_old_data` and `ilogtail_discard_interval`). To import historical logs, use [one-time file collection](../../input/native/input-static-file-onetime.md), which skips this age check.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v2.0.0 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `processor_parse_timestamp_native`. |
| SourceKey | string | Yes | / | Name of the source field. |
| SourceFormat | string | Yes | / | Time format to match at the start of the field. See Table 1. A match can leave trailing text unparsed. |
| SourceTimezone | string | No | Empty | Calendar dates and times default to the collector's local time zone. Specify a fixed offset in `GMT+HH:MM` or `GMT-HH:MM` format, such as `GMT+08:00`. Leave this empty for Unix timestamps in seconds. |
| SourceYear | int | No | -1 | The year in the log takes precedence. If the year is missing, the default value of `-1` leaves it unspecified, which can cause the processor to drop the event. Set a positive year explicitly or use `0` to infer the year from the collector's local date. |

`SourceYear: 0` normally uses the current year. On December 31, it assigns January 1 to the following year. On January 1, it assigns December 31 to the previous year. Specify the year explicitly when importing historical logs.

* Table 1. Time formats

| **Time format** | **Description** | **Example** |
| --- | --- | --- |
| %a | Abbreviated English weekday name. | Fri |
| %A | Full English weekday name. | Friday |
| %b, %h | Abbreviated English month name. | Jan |
| %B | Full English month name. | January |
| %d, %e | Day of the month from 1 to 31, optionally padded with a leading zero. Include a space in the format string if the day has a leading space. | 7, 07, 31 |
| %H, %k | Hour on a 24-hour clock, from 0 to 23. | 22 |
| %I, %l | Hour on a 12-hour clock, from 1 to 12. Use with `%p`. | 11 |
| %m | Month from 1 to 12. | 08 |
| %M | Minutes from 0 to 59. | 59 |
| %n, %t | Zero or more whitespace characters. | Space or tab |
| %p | AM or PM after the hour on a 12-hour clock. | AM, PM |
| %r | Equivalent to `%I:%M:%S %p`. | 11:59:59 AM |
| %R | Equivalent to `%H:%M`. | 23:59 |
| %S | Seconds, typically from 0 to 59. | 59 |
| %y | Two-digit year. Without an explicit century, 00 through 68 map to 2000 through 2068 and 69 through 99 map to 1969 through 1999. | 04, 98 |
| %Y | Four-digit year. | 2004, 1998 |
| %C | Century. Can be combined with `%y`. | 20 |
| %j | Day of the year from 1 to 366. | 365 |
| %u | Day of the week from 1 (Monday) to 7 (Sunday). | 2 |
| %U | Week number from 00 to 53, with weeks starting on Sunday. | 23 |
| %V | ISO week number, with weeks starting on Monday. | 24 |
| %g, %G | Two-digit or full ISO week-numbering year. | 20, 2020 |
| %w | Day of the week from 0 (Sunday) to 6 (Saturday). | 5 |
| %W | Week number from 00 to 53, with weeks starting on Monday. | 23 |
| %c | Equivalent to `%a %b %d %H:%M:%S %Y`. | Fri Nov 20 14:12:58 2020 |
| %x, %D | Equivalent to `%m/%d/%y`. | 11/20/20 |
| %F | Equivalent to `%Y-%m-%d`. | 2020-11-20 |
| %X, %T | Equivalent to `%H:%M:%S`. | 11:59:59 |
| %s | Unix timestamp in seconds. The value `0` fails to parse and leaves the original event timestamp unchanged. | 1476187251 |
| %f | Fractional seconds with at least one digit. The parser keeps the first nine digits. Include the decimal point separately in the format string, as in `%s.%f`. | 187340 |
| %z, %Z | Offset or time zone indicator in the input. Set `SourceTimezone` explicitly to specify the fixed offset to use for conversion. | +0800, UTC |
| %% | Match a literal `%`. | % |

Include the month and day in calendar dates. The parser does not derive them from the week number, weekday, or day of the year. For timestamps with a time zone suffix, relying on `%z`, `%Z`, or a trailing offset alone can give an incorrect result. Extract the date and time first and use separate pipelines for different offsets. See [Strptime.cpp](https://github.com/alibaba/loongcollector/blob/main/core/common/Strptime.cpp) and [TimeUtil.cpp](https://github.com/alibaba/loongcollector/blob/main/core/common/TimeUtil.cpp) for details.

## Examples

Write the sample input to `/home/test-log/reg.log` before saving the configuration in `conf/onetime_pipeline_config/local/`. The regular expression extracts `time` and the timestamp parser interprets it as UTC with microsecond precision.

* Input

```plain
127.0.0.1 - - [2023-12-28T08:07:12.187340] "POST /PutData?Category=YunOsAccountOpLog" 0.024 18204 200 37 "-" "aliyun-sdk-java"
```

* Collection configuration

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

* Output

The following excerpt shows `timestamp` in nanoseconds.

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
