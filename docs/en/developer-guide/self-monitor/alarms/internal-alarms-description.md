# Internal alarm reference

LoongCollector summarizes collection, processing, and delivery errors as log events. Use [`input_internal_alarms`](../../../plugins/input/native/input-internal-alarms.md) to send these events to a separate file or downstream system. Configure only one alarm pipeline per instance and use this input on its own.

## Fields and counting rules

| Field | Meaning |
| --- | --- |
| `alarm_type` | Alarm type. Search by its original, case-sensitive value. |
| `alarm_level` | The strings `1`, `2`, and `3` indicate a warning, an error, and a critical error, respectively. |
| `alarm_message` | Details of one occurrence in this summary. Redact file paths and configuration data before sharing. |
| `alarm_count` | Number of occurrences in the summary, stored as a string. Convert it to an integer before summing counts. |
| `ip`, `os`, `ver` | Host IP address, operating system, and collector version. |
| `project_name`, `category`, `config` | Associated SLS Project, Logstore, and collection configuration name. Omitted when the corresponding context is unavailable. |

Repeated alarms with the same region, type, Project, Logstore, configuration, and severity are counted together. The self-monitoring service checks for pending alarms about every 3 seconds. The normal send interval for a given region and type is controlled by `logtail_alarm_interval` and defaults to 30 seconds. The collector does not write empty records during quiet periods. Alarm counts do not directly measure lost log records.

## Troubleshoot common alarms

| Type | What to check first |
| --- | --- |
| `CATEGORY_CONFIG_ALARM` | Use `config` to locate the configuration. Check plugin types, parameter names, value types, and combination rules. The main process log indicates whether loading failed or a parameter fell back to its default. |
| `OPEN_LOGFILE_FAIL_ALARM`, `LOGDIR_PERMISSION_ALARM` | As the collector user, verify that you can traverse parent directories and read the file. Also check container mounts. |
| `REGEX_MATCH_ALARM`, `PARSE_TIME_FAIL_ALARM` | Use a sanitized raw record to check the source field, regular expression capture groups, time format, and time zone. |
| `READ_LOG_DELAY_ALARM`, `PROCESS_QUEUE_BUSY_ALARM` | Compare file growth, read rate, and delivery rate. Use queue backlogs to locate the bottleneck. |
| `SEND_DATA_FAIL_ALARM`, `SEND_QUOTA_EXCEED_ALARM` | Check downstream response codes, connectivity, write permissions, and quotas. Verify retries and the final write result. |
| `DISCARD_DATA_ALARM`, `SKIP_READ_LOG_ALARM` | Identify affected files, time ranges, and pipeline stages from the details. Preserve the original logs and checkpoints before planning a backfill. |

If the destination file has no new entries, check the [runtime logs](../../../configuration/logging.md) for alarm pipeline startup, output path, and write permissions. Use [internal metrics](../metrics/how-to-collect-internal-metrics.md) to confirm the collector is running. Keep the alarm output directory outside the paths watched for application logs to prevent reingestion.

See [AlarmManager.cpp](https://github.com/alibaba/loongcollector/blob/main/core/monitor/AlarmManager.cpp) and [SelfMonitorServer.cpp](https://github.com/alibaba/loongcollector/blob/main/core/monitor/SelfMonitorServer.cpp) for field definitions and aggregation logic.
