# Journal logs

## Overview

[`service_journal`](https://github.com/alibaba/loongcollector/blob/main/plugins/input/journal/input_journal.go) reads the binary systemd journal on Linux and converts each record and its fields into a log event.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Stable](../../stability-level.md)

### Features

* Select a starting position, save the cursor periodically and resume from a checkpoint on restart.
* Filter by systemd unit, log identifier or journal fields, including kernel logs.
* Convert priority and facility numbers to readable names.
* Read the host journal through a read-only mount in a container.

### Limitations

* Linux only. The runtime requires `libsystemd` and the collector needs permission to read the target journal.
* The journal may contain command lines, user information and other sensitive material. Limit the scope of collection, retain only necessary fields and keep full records out of shared logs.

### Use cases

Send selected service logs and kernel events to downstream storage for search, analysis or alerts. Configure alert rules and retention in the destination system. The plugin leaves local logs in place.

## Recommended version

* Use iLogtail v1.0.27 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required | Set to `service_journal`. |
| JournalPaths | Array of strings, empty | Leave empty to open the local journal. You can specify one journal directory or one or more journal files. |
| SeekPosition | string, `tail` | Starting position without a checkpoint. `head` starts at the earliest available record. `tail` reads only new records. |
| Kernel | bool, `true` | Include a filter for kernel logs when `Units` is set. |
| Units | []string, `[]` | Systemd units to collect, for example `sshd.service`. Leave empty to collect without unit filtering. |
| ParseSyslogFacility | bool, `false` | Convert numeric `SYSLOG_FACILITY` values to names. For example, `1` becomes `user`. |
| ParsePriority | bool, `false` | Convert the numeric `PRIORITY` to a severity name as shown below. |
| UseJournalEventTime | bool, `false` | Use the journal event timestamp. Defaults to collection time. |
| CursorFlushPeriodMs | int, 5000 | Cursor save interval in milliseconds. A saved cursor takes precedence on restart. |
| ResetIntervalSecond | int, 3600 | Interval in seconds for reopening the journal to release memory. Use a positive value. |
| Identifiers | []string, `[]` | Filter by `SYSLOG_IDENTIFIER`, for example `["lc-docs"]`. |
| MatchPatterns | []string, `[]` | Add journal field matches, for example `["_TRANSPORT=kernel"]`. |

The plugin combines individual units in `Units`, conditions in `MatchPatterns`, and identifiers in `Identifiers` with [logical OR](https://www.freedesktop.org/software/systemd/man/latest/sd_journal_add_match.html). A record that matches any condition is collected. Specifying `Units` also includes kernel logs by default. For example, setting both `Units: [sshd.service]` and `Identifiers: [lc-docs]` includes records from other units that use the `lc-docs` identifier.

To collect records related to just one unit, specify its full name, set `Kernel: false`, and omit other filters. [Unit filtering](https://github.com/alibaba/loongcollector/blob/main/plugins/input/journal/unit.go) also includes related records from systemd and other processes. To collect only records from the unit's own processes, use `MatchPatterns: ["_SYSTEMD_UNIT=sshd.service"]` alone. The plugin expands unit name wildcards against existing values when it opens the journal. If a wildcard matches nothing and no other filters apply, the plugin may collect every record it can read.

When starting from `tail` without a checkpoint, make sure the filter matches at least one existing record. You can write a matching seed record before loading the configuration, as shown in Example 1. If no existing record matches, the plugin may keep missing new records even after it logs `Seek to [tail] successful`. In a test with v3.4.4 on Ubuntu 24.04, the plugin resumed collection when it reopened the journal on schedule. It collected only records written after that point and did not recover the earlier ones. Write a new test entry and check the actual output. Before switching to `head`, consider the volume of historical data and the risk of duplicates.

`CursorSeekFallback` currently has no effect. If a checkpoint exists, the plugin uses the saved cursor. If seeking fails, the plugin does not fall back to the start or end of the journal based on `SeekPosition`. Check the collector logs and verify which records arrive.

Enabling `ParsePriority` applies the following mapping.

| Priority | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Name | emergency | alert | critical | error | warning | notice | informational | debug |

## Examples

### Example 1

On a Linux test machine running systemd-journald, collect only records with the identifier `lc-docs`. By default, the first run starts at the end. Write a seed record on the node first so there is a matching record to seek to. Use a fresh collection configuration for each example.

```bash
logger -t lc-docs -p user.info 'journal-docs-seed'
for attempt in 1 2 3 4 5; do
  if journalctl -t lc-docs -n 1 --no-pager -o cat | grep -Fx 'journal-docs-seed'; then
    break
  fi
  sleep 1
done
```

Journal writes are asynchronous. Wait for the command to print `journal-docs-seed` before loading the configuration. If it prints nothing, check the journal and your account’s read permissions.

```yaml
enable: true
inputs:
  - Type: service_journal
    Identifiers: ["lc-docs"]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

After `Seek to [tail] successful` appears in the log, write a new test entry.

```bash
logger -t lc-docs -p user.info 'journal-docs-check'
for attempt in 1 2 3 4 5; do
  if journalctl -t lc-docs -n 1 --no-pager -o cat | grep -Fx 'journal-docs-check'; then
    break
  fi
  sleep 1
done
```

Compare `MESSAGE` in `journalctl` with the collector's stdout. Only selected fields are shown below. `timestamp` is a nanosecond timestamp and defaults to collection time. `_realtime_timestamp_` is the journal timestamp in microseconds. If you enable `Tags` on the flusher, group information appears on a separate line.

```json
{
  "eventType": "log",
  "timestamp": 1735689600123456000,
  "MESSAGE": "journal-docs-check",
  "PRIORITY": "6",
  "SYSLOG_IDENTIFIER": "lc-docs",
  "_realtime_timestamp_": "1735689600100000"
}
```

### Example 2

To collect node journals with a Kubernetes DaemonSet, check the actual journal directory on each node. Persistent journals usually reside in `/var/log/journal` and volatile journals in `/run/log/journal`. The pod log mount from the [Kubernetes quick start](../../../installation/start-with-k8s.md) does not expose the journal directory.

Add a `hostPath` volume for the actual directory to `spec.template.spec.volumes` in the DaemonSet. In the collector container's `volumeMounts`, mount it at `/logtail_host/var/log/journal` with `readOnly: true`. Grant read access and point `JournalPaths` at the mount inside the container. The following example retains only the fields needed for testing and uses the original event time.

```yaml
enable: true
inputs:
  - Type: service_journal
    JournalPaths:
      - /logtail_host/var/log/journal
    Identifiers: ["lc-docs"]
    ParsePriority: true
    ParseSyslogFacility: true
    UseJournalEventTime: true
processors:
  - Type: processor_pick_key
    Include:
      - MESSAGE
      - PRIORITY
      - SYSLOG_FACILITY
      - SYSLOG_IDENTIFIER
      - _realtime_timestamp_
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

Run the seed command from example 1 on the node. Load the configuration and write the `journal-docs-check` test message. Check the stdout of the collector container on that node. In the excerpt below, `timestamp` should equal `_realtime_timestamp_` multiplied by 1000 to convert microseconds to nanoseconds.

```json
{
  "eventType": "log",
  "timestamp": 1735689600100000000,
  "MESSAGE": "journal-docs-check",
  "PRIORITY": "informational",
  "SYSLOG_FACILITY": "user",
  "SYSLOG_IDENTIFIER": "lc-docs",
  "_realtime_timestamp_": "1735689600100000"
}
```
