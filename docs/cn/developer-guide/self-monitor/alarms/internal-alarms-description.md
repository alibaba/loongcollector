# 自监控告警说明

LoongCollector 把采集、处理和发送过程中的异常汇总为日志事件。用 [`input_internal_alarms`](../../../plugins/input/native/input-internal-alarms.md) 将这些事件写到单独的文件或下游系统。每个实例只配置一条告警采集流水线，且该输入必须单独使用。

## 字段与统计口径

| 字段 | 含义 |
| --- | --- |
| `alarm_type` | 告警类型。按原始值检索，保留大小写。 |
| `alarm_level` | 字符串 `1` 为警告，`2` 为错误，`3` 为严重错误。 |
| `alarm_message` | 本次汇总中的一条告警详情，可能含有文件路径或配置内容。对外分享前请脱敏。 |
| `alarm_count` | 本次汇总的发生次数，以字符串形式写入。统计频次时先转为整数再求和。 |
| `ip`、`os`、`ver` | 采集器所在主机的 IP、操作系统和采集器版本。 |
| `project_name`、`category`、`config` | 关联的 SLS Project、Logstore 和采集配置名。缺少相应上下文时省略。 |

同一地域、告警类型、Project、Logstore、配置和级别的重复告警会合并计数。自监控服务约每 3 秒检查一次待发送的告警，同一地域和类型的常规发送间隔由 `logtail_alarm_interval` 控制，默认 30 秒。没有新告警时不会定期写入空记录。告警数不能直接换算为丢失的日志条数。

## 排查常见告警

| 类型 | 先检查什么 |
| --- | --- |
| `CATEGORY_CONFIG_ALARM` | 对照 `config` 检查插件类型、参数名、值类型和组合规则。查看主进程日志，区分配置加载失败和参数回退。 |
| `OPEN_LOGFILE_FAIL_ALARM`、`LOGDIR_PERMISSION_ALARM` | 用采集进程的身份确认文件可读、父目录可访问。容器中还要核对挂载路径。 |
| `REGEX_MATCH_ALARM`、`PARSE_TIME_FAIL_ALARM` | 取一条脱敏后的原始日志，核对来源字段、正则捕获组、时间格式和时区。 |
| `READ_LOG_DELAY_ALARM`、`PROCESS_QUEUE_BUSY_ALARM` | 对比文件增长、读取和发送速率，结合队列积压判断瓶颈。 |
| `SEND_DATA_FAIL_ALARM`、`SEND_QUOTA_EXCEED_ALARM` | 检查下游返回码、网络、写入权限与配额，并核对重试和最终写入结果。 |
| `DISCARD_DATA_ALARM`、`SKIP_READ_LOG_ALARM` | 根据详情确定受影响的文件、时间范围和处理阶段，先保留原始日志与检查点，再评估补采。 |

若目标文件没有新记录，先核对[运行日志](../../../configuration/logging.md)中告警流水线的加载结果、输出路径与写权限，再结合[自监控指标](../metrics/how-to-collect-internal-metrics.md)判断采集器是否仍在运行。告警输出目录应避开业务日志的采集范围，以免重复采集。

字段定义和汇总逻辑见 [AlarmManager.cpp](https://github.com/alibaba/loongcollector/blob/main/core/monitor/AlarmManager.cpp) 和 [SelfMonitorServer.cpp](https://github.com/alibaba/loongcollector/blob/main/core/monitor/SelfMonitorServer.cpp)。
