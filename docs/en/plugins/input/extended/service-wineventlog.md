# Windows Event Log

## Overview

`service_wineventlog` continuously collects Windows event logs. It reads the `Application` channel by default and resumes from the last saved checkpoint when LoongCollector restarts. The plugin saves its position roughly every three seconds while processing events and again on a clean shutdown. An unexpected exit can cause some recent events to be collected again.

The plugin prefers the Windows Event Log API, which supports filtering by event ID, level, and provider. It uses the legacy Event Logging API only if the newer API is unavailable and the legacy one is available. If the channel fails to open, the plugin retries. The fallback cannot bypass channel permissions.

See the [input_wineventlog source code](https://github.com/alibaba/loongcollector/tree/main/plugins/input/input_wineventlog).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Prerequisites

- Use a Windows build that includes `service_wineventlog`. The current Go toolchain requires Windows 10 or Windows Server 2016 or later. See [Go requirements for Windows](https://go.dev/wiki/Windows).
- The configured channel must exist, and the account running LoongCollector must have permission to read it.
- When filtering by `EventID`, `Level`, or `Provider`, check the startup logs to confirm that the plugin uses the `wineventlog` API.

## Configuration parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `service_wineventlog`. |
| Name | string | No | `Application` | Windows event log channel to read, such as `Application`, `System`, `Security`, or `Microsoft-Windows-PowerShell/Operational`. |
| IgnoreOlder | uint | No | `0` | Ignore events older than this many seconds. Set to `0` to disable time filtering. |
| EventID | string | No | Empty | Comma-separated event IDs to include or exclude. Specify individual IDs such as `4624`, inclusive ranges in ascending order such as `4700-4800`, or individual exclusions such as `-4735`. Requires the Windows Event Log API. |
| Level | string | No | `information,warning,error,critical` | Comma-separated list of levels. Valid values are `verbose`/`5`, `information`/`info`/`4`, `warning`/`warn`/`3`, `error`/`err`/`2`, `critical`/`crit`/`1`, and `0`. Each of `information`, `info`, and `4` matches both level 0 and level 4. Use `0` alone to match only level 0. Requires the Windows Event Log API. |
| Provider | string[] | No | Empty | List of provider (source) names. Leave empty to collect from all providers. Requires the Windows Event Log API. |
| IgnoreZeroValue | bool | No | `false` | Omit output fields whose value is an empty string or the number `0`. |
| WaitInterval | uint | No | `1` | Seconds to wait before reading again when no events are available. |

> With the legacy Event Logging API, `IgnoreOlder` still applies, but filtering by `EventID`, `Level`, and `Provider` is unavailable.

## Output fields

The plugin writes each event as a log record with string values. With `IgnoreZeroValue=false`, the output also includes empty fields.

| Field | Description |
| --- | --- |
| `type` | API used to read the event, either `wineventlog` or `eventlogging`. |
| `log_name` | Windows event log channel name. |
| `source_name` | Event provider (source) name. |
| `computer_name` | Name of the computer that generated the event. |
| `record_number` | Event record number. |
| `event_id` | Windows event ID. |
| `xml` | XML representation of the event. Populated only when the Windows Event Log API can generate XML. |
| `provider_guid` | Event provider GUID. |
| `version` | Event version. |
| `level` | Event level. |
| `task` | Event task category. |
| `opcode` | Event opcode. |
| `keywords` | Event keywords. |
| `message` | Event message rendered by Windows. |
| `message_error` | Error encountered while rendering the event message. |
| `activity_id` | Activity ID. |
| `related_activity_id` | Related parent activity ID. |
| `process_id` | ID of the process that generated the event. |
| `thread_id` | ID of the thread that generated the event. |
| `processor_id` | ID of the processor that generated the event. |
| `session_id` | Windows session ID. |
| `kernel_time` | Kernel execution time. |
| `user_time` | User-mode execution time. |
| `processor_time` | Processor execution time. |
| `user_identifier` | User SID. |
| `user_name` | Resolved user name. |
| `user_domain` | Resolved user domain. |
| `user_type` | User account type. |
| `event_data` | JSON object containing event data. Unnamed `Data` elements use keys such as `Data1` and `Data2`. |
| `user_data` | JSON object containing user data, including `xml_name`. |

## Examples

### Collect error and critical events from Application and System

```yaml
enable: true
inputs:
  - Type: service_wineventlog
    Name: Application
    Level: error,critical
    WaitInterval: 1
  - Type: service_wineventlog
    Name: System
    Level: error,critical
    WaitInterval: 1
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

### Collect Windows security logon events

Enable auditing for successful and failed logons. The following configuration uses the Windows Event Log API to collect successful logons (4624) and failed logons (4625) from the `Security` channel. Run the collector under an account that can read this channel.

```yaml
enable: true
inputs:
  - Type: service_wineventlog
    Name: Security
    EventID: 4624,4625
    Provider:
      - Microsoft-Windows-Security-Auditing
    IgnoreZeroValue: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

### Collect PowerShell operational logs

Check that the channel is enabled. Enable module logging (4103) or script block logging (4104) as needed. Review data protection requirements before collecting these logs because scripts can contain sensitive information.

```yaml
enable: true
inputs:
  - Type: service_wineventlog
    Name: Microsoft-Windows-PowerShell/Operational
    EventID: 4103,4104
    Level: verbose,information,warning,error,critical
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
