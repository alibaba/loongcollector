# Syslog

## Overview

`service_syslog` listens on the specified address for logs forwarded by rsyslog, Nginx, or a Syslog client. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/input/syslog/syslog.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.31 or later.

## Configuration parameters

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required, no default | Set to `service_syslog`. |
| Address | string, `tcp://127.0.0.1:0` | Listener address. Port 0 requests a dynamically assigned port. Specify a fixed port for forwarding. Supported transports include TCP, UDP (including `tcp4`, `tcp6`, `udp4`, and `udp6`), and `unixgram:///absolute/path`. A TCP or UDP address with a host but no port uses port 6514. This does not enable TLS. |
| MaxConnections | int, 100 | Maximum concurrent TCP connections. Nonpositive values impose no limit. |
| TimeoutSeconds | int, 0 | Read timeout in seconds. A value of `0` sets no read deadline. On timeout, the plugin closes TCP connections. For UDP and `unixgram`, it logs a warning and retries. |
| MaxMessageSize | int, 65536 | Maximum receive buffer size in bytes. Use a positive value. The plugin caps it at 524288 (512 KiB). TCP uses newline framing, so allow space for line endings. An oversized line stops scanning and closes the connection. Oversized UDP and `unixgram` datagrams may be truncated. |
| KeepAliveSeconds | int, 300 | TCP keepalive interval in seconds. A value of `0` disables keepalive. Negative values leave the original setting unchanged. |
| ParseProtocol | string, empty | Leave empty to keep the raw message. Use `rfc3164` or `rfc5424` for a fixed format, or `auto` to detect the format. |
| IgnoreParseFailure | bool, `true` | Keep the raw message if parsing fails. Setting this to `false` discards messages that fail to parse and requires `ParseProtocol`. |
| AddHostname | bool, `false` | Fill in the local hostname when parsing RFC 3164 messages that lack a hostname. |
| AutoConfigRsyslog | bool, `false` | Manage rsyslog forwarding rules automatically. Requires root privileges and supports TCP and UDP only. Review the impact of restarting rsyslogd below before enabling this option. |
| RsyslogFilters | Array of strings, `["*.*"]` | rsyslog selectors for automatic forwarding. The default forwards all logs. Each element must fit on one line. |

For `unixgram`, choose a new, unused path in a private directory reserved for this instance. The plugin may remove this path on shutdown even if binding failed. Never use `/dev/log`, another service's socket path, or the path of an existing regular file.

## Examples

Receive Syslog messages locally on UDP port 9009. This example keeps the raw messages and requires no changes to the system rsyslog configuration.

* Collection configuration

```yaml
enable: true
inputs:
  - Type: service_syslog
    Address: udp://127.0.0.1:9009
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

After loading the configuration, send a test message from Bash.

```bash
printf '%s' '<78>Dec 23 15:35:01 demo CRON[3364]: job finished' > /dev/udp/127.0.0.1/9009
```

* Key output fields

```json
{
  "_content_": "<78>Dec 23 15:35:01 demo CRON[3364]: job finished",
  "_client_ip_": "127.0.0.1"
}
```

* Collected fields

| Field | Description |
| --- | --- |
| `_hostname_` | Hostname from the message, or the collector host's name if missing. |
| `_program_` | Name of the program that sent the message. |
| `_priority_` | Priority code of the message. |
| `_facility_` | Code of the facility that generated the log. |
| `_severity_` | Severity code. |
| `_unixtimestamp_` | Unix event timestamp in nanoseconds. |
| `_content_` | Message body. Contains the raw message if parsing is disabled or if the plugin keeps a message that failed to parse. |
| `_ip_` | IP address of the collector host. |
| `_client_ip_` | Sender IP address. |
| `_structured_data_` | JSON string containing the structured data, if present. |
| `_message_id_` | Message ID, if present. |
| `_process_id_` | Process ID, if present. |

## Configure rsyslog forwarding automatically

When you enable `AutoConfigRsyslog`, LoongCollector generates an rsyslog v8 or later forwarding configuration in `/etc/rsyslog.d/`. The file name follows the pattern `10-loongcollector-{configName}.conf`. When the contents change, LoongCollector restarts rsyslogd to apply the changes.

> **File names.** LoongCollector sanitizes `{configName}` by replacing any character outside `[a-zA-Z0-9_-]` with `_`. This includes spaces, `/`, `.`, `:`, and non-ASCII characters. For example, the configuration `my config.a` produces `10-loongcollector-my_config_a.conf`. Look for the sanitized name on disk. Choose names that remain distinct after sanitization to avoid overwriting a shared file.

> **Impact and cleanup.** The plugin **restarts rsyslogd** with `systemctl restart rsyslog` or `service rsyslog restart` to apply or remove forwarding rules. This **affects the entire host** and briefly interrupts all log pipelines that use rsyslog on that host. When you **permanently delete** a collection configuration that manages rsyslog, LoongCollector attempts to remove its forwarding file. On successful removal, it restarts rsyslogd to stop forwarding to the closed port and prevent disk queues from filling up.
>
> **When rsyslogd restarts.** The forwarding file depends only on the **destination address, port, and transport (TCP or UDP)** parsed from `Address` and on **`RsyslogFilters`**. The plugin compares the generated content with the file on disk byte by byte before writing. It attempts a restart only after the content changes and validation succeeds. Changing receiver settings such as `MaxConnections`, `TimeoutSeconds`, `KeepAliveSeconds`, or `ParseProtocol` leaves forwarding rules unchanged. Reloading an identical configuration also skips the restart.
>
> **Validation and deactivation.** After writing a change, the plugin runs `rsyslogd -N1`. If validation fails, it attempts to roll back and skips the restart. Hot-reloading `AutoConfigRsyslog` from `true` to `false` does not trigger the permanent deletion callback, so the old forwarding file may remain active. To disable automatic forwarding, permanently delete the collection configuration while the option is still enabled. Check that the corresponding rule is gone and the service is healthy before loading a new configuration with the option disabled. If validation, rollback, or restart fails, check the alarms and the actual configuration on disk.
>
> **Restart behavior** assuming sufficient permissions, successful validation, and a working service manager
>
> | Scenario | Forwarding configuration changes | rsyslogd restarts | Details |
> |------|:---:|:---:|------|
> | `AutoConfigRsyslog` is off (default) | — | 0 | The plugin leaves rsyslog alone and creates no forwarding file. |
> | Enable `AutoConfigRsyslog` for the first time (new configuration or change from false to true) | Yes, file created | 1 | The plugin writes the previously absent file and restarts the service. |
> | Change receiver settings such as `MaxConnections`, `TimeoutSeconds`, or `KeepAliveSeconds` | No | 0 | The content matches on reload. The plugin logs `rsyslog config unchanged (no restart needed)`. |
> | Change `ParseProtocol` (for example, rfc3164 to rfc5424) | No | 0 | Message parsing affects only the receiver and does not appear in the forwarding file. |
> | Change the listening **port** (for example, 9001 to 9002) | Yes | 1 | The omfwd `Port` changes. The plugin rewrites the file and restarts the service. |
> | Change the **transport** (the scheme in `Address`, for example, tcp to udp) | Yes | 1 | The omfwd `Protocol` changes. The plugin rewrites the file and restarts the service. This setting is independent of `ParseProtocol`. |
> | Change the destination **address or host** or `RsyslogFilters` | Yes | 1 | The omfwd `target` or selectors change. The plugin rewrites the file and restarts the service. |
> | **Permanently delete** the collection configuration | Yes, file removed | 1 | The plugin removes the forwarding file and restarts the service to stop forwarding to a closed port and prevent disk queues from filling up. |
> | LoongCollector exits or restarts for an upgrade | — | 0 | The file remains. TCP forwarding can buffer data in a bounded queue. UDP lacks delivery acknowledgments and may lose data during downtime. |
>
> Each restart produces a pair of log entries. Count the pairs to verify how many restarts occurred.
>
> ```text
> [configureRsyslogIfNeeded] rsyslog config updated, restarting rsyslogd:configName ...
> [restartRsyslog] rsyslog restarted successfully:via systemctl
> ```
>
> A restart after deletion produces the following entries.
>
> ```text
> [cleanupRsyslogConfig] rsyslog config removed on stop, restarting rsyslogd:configName ...
> [restartRsyslog] rsyslog restarted successfully:via systemctl
> ```

**Prerequisites**
- Run LoongCollector with root privileges.
- Only TCP and UDP are supported. Specify a fixed, nonzero port. The forwarding rule uses the port from `Address`. With `:0`, the rule still specifies port 0 and cannot forward messages to the actual listener.
- Install rsyslogd v8 or later on the target machine.

* Collection configuration

```yaml
enable: true
inputs:
  - Type: service_syslog
    Address: tcp://127.0.0.1:9000
    AutoConfigRsyslog: true
    RsyslogFilters:
      - "auth.warning"
      - "kern.err"
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

Under the [rsyslog selector rules](https://docs.rsyslog.com/doc/configuration/filters.html), `auth.warning` matches `auth` messages at warning level or higher, and `kern.err` matches `kern` messages at err level or higher. Omitting `RsyslogFilters` forwards all logs (`*.*`). After the configuration takes effect, check the generated file and service status.
