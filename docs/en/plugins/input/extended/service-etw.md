# service_etw

## Overview

`service_etw` collects real-time events through Event Tracing for Windows (ETW).

ETW is the event tracing framework built into Windows. Each configuration subscribes to one ETW provider. The plugin reads event properties it can decode, normalizes field names, applies optional filters and emits logs.

### Typical uses

- Collect DNS Server query and response events from the DNS Analytical channel
- Audit PowerShell script execution
- Monitor security events and detect threats
- Monitor network connections
- Collect events from custom ETW providers

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Prerequisites

- Use a Windows build that includes `service_etw`. The current Go toolchain requires Windows 10 or Windows Server 2016 or later. See [Go requirements for Windows](https://go.dev/wiki/Windows). The DNS examples also require the DNS Server role.
- Use an account with permission to [control ETW sessions](https://learn.microsoft.com/en-us/windows/win32/etw/controlling-event-tracing-sessions) and read the target events. Grant only the necessary permissions, for example through the Performance Log Users group, and check provider-specific access restrictions.
- Verify that the target provider is available. Name-based lookup requires access to publisher information in the local registry.

## Configuration parameters

| Parameter | Type | Required | Default | Description |
|------|------|---------|--------|------|
| Type | string | Yes | / | Set to `service_etw`. |
| SessionName | string | No | Empty | Custom session name. On startup, the plugin may stop and recreate an existing session with this name. Choose a unique name to avoid interrupting another collector. |
| Source | string | No | `etw` | Initial value of the `source` field. An event property with the same normalized name overrides it. |
| ProviderName | string | Either this or ProviderGUID | None | ETW provider name, such as `Microsoft-Windows-DNSServer`. The plugin looks up the GUID in the Windows registry. |
| ProviderGUID | string | Either this or ProviderName | None | ETW provider GUID in the form `{XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX}`. |
| Level | int | No | 4 | Subscription level. Use 1 (Critical), 2 (Error), 3 (Warning), 4 (Informational) or 5 (Verbose). A value of 0 selects the default level of 4. |
| Keywords | uint64 | No | 0 | Bitmask for filtering event categories. Set to 0 for no filtering. Quoted hexadecimal strings are also accepted. |
| DNSQueryDomainFilters | string[] | No | Empty | Applies only to `Microsoft-Windows-DNSServer`. Drops matching domain names before enrichment. Supports exact names, `*.example.com` and `*`. No filtering by default. |
| ParsePacketData | bool | No | true | DNS only. Parse the DNS wire-format response in `PacketData`. Disabling parsing can reduce CPU usage. |
| AsyncProcess | bool | No | false | Move normalization, provider-specific enrichment, filtering and collector writes to background workers to reduce blocking in ETW callbacks. Applies to all providers. |
| EventQueueSize | int | No | 8192 | Asynchronous event queue capacity. Applies only with `AsyncProcess=true`. Maximum 1000000. |
| WorkerCount | int | No | min(CPU, 2) | Worker count for `AsyncProcess=true`. Maximum 64. Writes to the collector are serialized so the collector does not need to support concurrent writes. |
| DropWhenQueueFull | bool | No | false | Applies only with `AsyncProcess: true`. When the queue is full, `true` drops new events immediately. With `false`, the callback waits up to five seconds and drops the event on timeout. |
| BufferSizeKB | uint32 | No | 0 | Size of one ETW buffer in KB. Use 0 for the Windows default or a value from 4 to 4096. |
| MinBuffers | uint32 | No | 0 | Minimum buffer count for the ETW session. Use 0 for the Windows default. Maximum 1024. |
| MaxBuffers | uint32 | No | 0 | Maximum buffer count for the ETW session. Use 0 for the Windows default. Maximum 1024. If both this value and `MinBuffers` are positive, this value must be at least `MinBuffers`. |
| FlushTimerSec | uint32 | No | 0 | ETW buffer flush interval in seconds. Use 0 for the Windows default. Maximum 60. |

> Use `ProviderName` to look up the GUID. If lookup fails, remove `ProviderName` and specify `ProviderGUID` alone. When both are set, the plugin tries the name first and does not fall back to the GUID on failure.

## Output fields

### Common header fields

The plugin first extracts the following fields from the event header. Normalized event properties with the same names can overwrite them.

| Field | Type | Description |
|------|------|------|
| event_id | string | ETW event ID |
| opcode | string | Operation code |
| level | string | [Level](https://learn.microsoft.com/en-us/windows/win32/api/evntprov/ns-evntprov-event_descriptor) in the event header. May be 0 or a provider-defined value. |
| keywords | string | Keyword bitmask in hexadecimal |
| process_id | string | ID of the process that generated the event |
| thread_id | string | ID of the thread that generated the event |

### Original event properties

In addition to the header, the plugin passes through the event's properties (EventProperties) with lowercase, underscore-separated names. Available fields depend on the provider's event definition. For example, `InterfaceIP` becomes `interface_ip`, `BufferSize` becomes `buffer_size` and `PacketData` becomes `packet_data`.

## DNS Server enrichment

For the `Microsoft-Windows-DNSServer` provider (GUID `{EB79061A-A566-4698-9119-3ED2807060E7}`), the plugin enriches DNS events by mapping raw ETW fields to the [Microsoft Sentinel ASIM DNS schema](https://learn.microsoft.com/en-us/azure/sentinel/normalization-schema-dns).

### Raw DNS fields

| Field | Description |
|------|------|
| qname | Fully qualified query domain name from `QNAME` |
| qtype | Query type from `QTYPE`, such as 1 for A, 28 for AAAA or 5 for CNAME |
| source | Source IP of the client or upstream DNS server, from `Source` |
| interface_ip | Listening interface IP of the DNS server, from `InterfaceIP` |
| destination | Destination IP of the upstream DNS server, from `Destination` |
| port | Port number from `Port` |
| xid | DNS transaction ID from `XID` |
| tcp | Protocol flag from `TCP`. `0` indicates UDP and `1` indicates TCP. |
| packet_data | Full hexadecimal DNS packet from `PacketData` |

### Enriched output fields

| Output fields | Type | Description |
|---------|------|------|
| src_ip_addr | string | Source IP, mapped from Source or InterfaceIP according to the event ID |
| dst_ip_addr | string | Destination IP, mapped from `InterfaceIP`, `Destination` or `Source` according to the event ID. |
| src_port_number | string | Source port (client port in event 256) |
| dst_port_number | string | Destination port (client port in event 279) |
| network_protocol | string | Network protocol derived from the TCP field as `udp` or `tcp` |
| dns_query | string | Query domain name without the trailing dot |
| dns_query_type_name | string | Query type name such as A, AAAA, CNAME, MX or TXT |
| dns_response_code | string | Numeric DNS response code such as 0, 1, 2 or 3 |
| dns_response_code_name | string | DNS response code name such as NOERROR, SERVFAIL or NXDOMAIN |
| dns_response_name | string | DNS answers parsed from PacketData, separated by semicolons |
| dns_flags | string | DNS packet flags in hexadecimal, for example 0x8580 |
| event_sub_type | string | Event subtype, either `request` or `response` |
| event_result | string | Event result, `Success` or `Failure` according to the RCODE |
| event_result_details | string | DNS response code name such as `NOERROR`, `NXDOMAIN` or `SERVFAIL`. Defaults to `NA` for requests. |
| dvc_ip_addr | string | DNS server IP from InterfaceIP, with cached serverIP as a fallback where available |
| dvc_hostname | string | DNS server hostname |
| dvc_domain | string | DNS server domain, preferably from USERDNSDOMAIN or system TCP/IP settings |
| dvc_domain_type | string | Domain type, either `FQDN` or `NetBIOS` |
| dvc_os | string | Device operating system. Always `Windows` on Windows. |
| dvc_os_version | string | Windows version, for example `10.0.17763.0` |

### Event ID mappings

| Event ID | Name | Direction | src_ip_addr | dst_ip_addr | Port mapping | event_sub_type |
|----------|------|------|-----------|-----------|----------|-------------|
| 256 | QUERY_RECEIVED | Client → DNS server | Source (client) | InterfaceIP (server) | Port → src_port_number | request |
| 260 | RECURSE_QUERY_OUT | DNS server → upstream DNS | InterfaceIP (server) | Destination (upstream DNS) | — | request |
| 261 | RECURSE_RESPONSE_IN | Upstream DNS → DNS server | Source (upstream DNS) | InterfaceIP (server) | — | response |
| 279 | RESPONSE_TO_CLIENT | DNS server → client | InterfaceIP (server) | Source (client) | Port → dst_port_number | response |

### Caching serverIP

For events 260 and 261, InterfaceIP may be `0.0.0.0` (INADDR_ANY), which does not identify the DNS server's IP. The plugin uses a cached address in these cases.

1. In event 256, InterfaceIP typically identifies the listening address. The plugin caches the address in `serverIP` unless it is `0.0.0.0` or `127.0.0.1`.
2. In subsequent events 260, 261 and 279, an empty InterfaceIP or a value of `0.0.0.0` triggers a fallback to the cached `serverIP`.

### Filtering DNS query domains

`DNSQueryDomainFilters` reduces DNS Server event volume by query domain. Before enrichment, the plugin checks the normalized `dns_query` field first, then `qname` if the first field is empty. It drops events matching any rule. Other events, including those with no query name, pass through.

Matching rules

- `*.example.com` matches `example.com` and all subdomains, including `a.example.com` and `a.b.example.com`.
- `example.com` matches only `example.com`.
- `*` matches all nonempty query names.
- Matching is case-insensitive and ignores a trailing `.` in the query name.

### Parsing PacketData

For events containing `PacketData` (a hexadecimal DNS wire-format message), the plugin uses `github.com/miekg/dns` to parse the packet and extract the following data.

- `dns_response_code` and `dns_response_code_name`
- `dns_flags` for response packets only
- `dns_response_name` from answer records such as A, AAAA, CNAME, MX, NS, PTR, TXT, SOA and SRV
- `event_result` indicating success or failure
- `event_result_details` with the DNS response code name for responses or `NA` for requests

Set `ParsePacketData: false` to reduce CPU usage. The plugin retains the DNS query name, type, source and destination addresses, protocol and device fields. It skips response fields such as `dns_response_name`, `dns_flags` and `dns_response_code_name`.

### Asynchronous processing and ETW buffers

`AsyncProcess` moves field normalization, provider-specific enrichment, filtering and collector writes from the ETW callback to workers. This reduces the risk of a slow callback filling the ETW buffers. The event object is valid only during the callback, so the plugin still reads `EventProperties` there. Workers format strings, normalize field names, parse DNS data and write to the collector. All providers can use this mode. For the DNS provider, workers also perform DNS enrichment and domain filtering.

With `AsyncProcess` enabled, the plugin logs statistics every 30 minutes and once at shutdown. The fields are `received`, `enqueued`, `dropped_queue_full`, `dropped_domain_filter` and `packet_data_parse_error`. An increase in `dropped_queue_full` indicates events lost to a full queue regardless of the `DropWhenQueueFull` setting. Check downstream throughput. Adjust queue size, worker count and ETW buffers as needed, or narrow the collection scope.

The plugin passes `BufferSizeKB`, `MinBuffers`, `MaxBuffers` and `FlushTimerSec` to the ETW session's `EVENT_TRACE_PROPERTIES` for all providers. Larger buffers can absorb bursts at the cost of kernel memory. If event production consistently outpaces processing, narrow `Keywords`, disable expensive provider-specific parsing or enable asynchronous processing. For DNS, domain filtering and `ParsePacketData: false` can reduce overhead.

### Identifying device fields

The plugin populates the following device fields when available so downstream systems can group events by DNS server.

- `dvc_ip_addr` uses `InterfaceIP`. If the address is missing or equals `0.0.0.0`, only events 260, 261 and 279 try the cached `serverIP`.
- `dvc_hostname` comes from `os.Hostname()`.
- For `dvc_domain` and `dvc_domain_type`, the plugin checks `USERDNSDOMAIN` first and then the `Domain` and `NV Domain` values under `HKLM\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters`. Finally, it tries `USERDOMAIN` if it differs from `COMPUTERNAME`.
- For `dvc_os` and `dvc_os_version`, the plugin reports `Windows` as the OS and reads the version from `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion`.

## Configuration example

### Example 1. Collect DNS Server Analytical events

```yaml
enable: true
inputs:
  - Type: service_etw
    ProviderName: "Microsoft-Windows-DNSServer"
    Level: 4
    Keywords: 0
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

> `Keywords: 0` disables keyword filtering and can include events outside the Analytical channel. Use `logman query providers "Microsoft-Windows-DNSServer"` on a dedicated test machine to check the local provider and available keywords before selecting a mask. Quote hexadecimal values to avoid precision loss during YAML and JSON conversion. Query a test domain and check `event_id` and `dns_query`. See [DNS Server diagnostics](https://learn.microsoft.com/en-us/windows-server/networking/dns/dns-logging-and-diagnostics) for event categories. Restrict access to output that may contain domain names and client addresses.

### Example 2. Drop events for specific DNS query domains

```yaml
enable: true
inputs:
  - Type: service_etw
    ProviderName: "Microsoft-Windows-DNSServer"
    Level: 4
    Keywords: 0
    DNSQueryDomainFilters:
      - "*.azure.cn"
      - "*.azure-automation.cn"
      - "*.trafficmanager.cn"
      - "*.chinacloudapi.cn"
      - "*.chinacloudapp.cn"
      - "*.reddog.microsoft.com"
      - "*.azk8s.cn"
    ParsePacketData: false
    AsyncProcess: true
    EventQueueSize: 8192
    WorkerCount: 2
    DropWhenQueueFull: true
    BufferSizeKB: 128
    MinBuffers: 8
    MaxBuffers: 64
    FlushTimerSec: 1
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

### Example 3. Collect PowerShell script execution events

This example subscribes to the Windows PowerShell provider. Available events and fields depend on the Windows version and logging policy. Script content can contain sensitive data. Run a script without credentials in a test environment and check the event IDs in the output.

```yaml
enable: true
inputs:
  - Type: service_etw
    ProviderName: "Microsoft-Windows-PowerShell"
    Level: 5
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

### Example 4. Specify a provider by GUID

```yaml
enable: true
inputs:
  - Type: service_etw
    ProviderGUID: "{EB79061A-A566-4698-9119-3ED2807060E7}"
    Level: 4
    Keywords: 0
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

## Troubleshooting

| Troubleshooting | Resolution |
|--------|--------|
| No events | Check the Windows version, provider, level and keywords. Verify that the target application is generating the expected events. |
| Insufficient permissions | Check the service account's session control permissions and access to the target provider. |
| Provider not found | Check the ETW provider name or GUID. |
| Duplicate session | Check the session name. Windows has different [concurrent session limits](https://learn.microsoft.com/en-us/windows/win32/api/evntrace/nf-evntrace-enabletraceex2) for modern and legacy providers. |
| No Analytical channel data | Verify that the target events are available and `Keywords` allows their categories. |

## Troubleshooting

### Managing ETW sessions

- An unexpected plugin exit can leave an ETW session running.
- Use `logman query -ets` to list active sessions.
- Only after confirming that a session belongs to a collector that has stopped, run `logman stop "<session-name>" -ets` with the actual session name in place of the placeholder.

### ProviderName lookup fails

- Check the provider name for spelling errors and extra spaces. Name lookup is case-insensitive.
- Check the registry with `reg query "HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\WINEVT\Publishers" /s /f "<ProviderName>"`.

### Event filters do not work

- Check the Level and Keywords settings.
- Consult the provider documentation for its keyword definitions.
- Use `flusher_stdout` first to confirm events are being collected.
