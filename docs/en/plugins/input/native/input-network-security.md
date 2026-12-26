# input_network_security plugin

## Overview

`input_network_security` uses eBPF probes to collect TCP connection, send, and close events. Output can include process paths and command-line arguments. Collect only authorized data, avoid passing secrets on the command line, and restrict access to the logs.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Dev](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.1.4 or later.

## Configuration parameters

This plugin requires an eBPF-capable Linux x86-64 host. The default environment check requires kernel 4.19 or later. Check that BTF is available. The input is a global singleton and is unregistered by default. Set `"enable_ebpf_network_secure": true` at the top level of the [instance configuration](../../../configuration/system-config.md), restart LoongCollector, and then load the collection configuration. Check runtime logs for driver, kernel, and permission issues.

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `input_network_security`. |
| ProbeConfig | object | No | / | Probe settings. |
| ProbeConfig.AddrFilter | object | No | / | Filter by source address, destination address, source port, or destination port. |
| ProbeConfig.AddrFilter.DestAddrList | []string | No | Empty | Keep only events for the specified destination IP addresses or networks. |
| ProbeConfig.AddrFilter.DestAddrBlackList | []string | No | Empty | Exclude events for the specified destination IP addresses or networks. |
| ProbeConfig.AddrFilter.DestPortList | []uint | No | Empty | Keep only events for the specified destination ports. |
| ProbeConfig.AddrFilter.DestPortBlackList | []uint | No | Empty | Exclude events for the specified destination ports. |
| ProbeConfig.AddrFilter.SourceAddrList | []string | No | Empty | Keep only events for the specified source IP addresses or networks. |
| ProbeConfig.AddrFilter.SourceAddrBlackList | []string | No | Empty | Exclude events for the specified source IP addresses or networks. |
| ProbeConfig.AddrFilter.SourcePortList | []uint | No | Empty | Keep only events for the specified source ports. |
| ProbeConfig.AddrFilter.SourcePortBlackList | []uint | No | Empty | Exclude events for the specified source ports. |

Configure the four dimensions independently. The driver rejects a configuration with both a nonempty inclusion list and a nonempty exclusion list for the same dimension. For example, specify only one of `DestPortList` and `DestPortBlackList`. Omit both to disable destination port filtering.

Use integers for ports and strings for addresses. For example, the port in `DestPortList: [8080]` is unquoted. An incorrect list or element type may cause the plugin to log a warning and clear the condition, expanding the collection scope. Check configuration warnings and actual output in an isolated environment. Do not rely on these filters to control access to sensitive data.

## Output format

| Field | Type | Description |
| --- | --- | --- |
| call_name | string | Probe function name, including `tcp_connect`, `tcp_sendmsg`, and `tcp_close`. |
| event_type | string | Probe type, here `kprobe`. |
| net.protocol | string | Transport protocol, here `TCP`. |
| family | string | Address family, such as `AF_INET` or `AF_INET6`. |
| net.saddr | string | Source IP address. |
| net.daddr | string | Destination IP address. |
| net.sport | string | Source port. |
| net.dport | string | Destination port. |
| netns | string | Network namespace ID. |

See [input_process_security](input-process-security.md) for other process fields.

## Examples

### Collect network security events

In an isolated environment, prepare an HTTP test service that you control and that the collector host can reach. This example uses TCP port `8080`. If you use a different port, change it in both the configuration and the request command.

* Load the collection configuration and check that the probe is active.

```yaml
enable: true
inputs:
  - Type: input_network_security
    ProbeConfig:
      AddrFilter:
        DestPortList: [8080]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* On the collector host, set `TEST_HOST` to the hostname or IPv4 address of your test service and send a direct request.

```bash
curl --noproxy '*' --max-time 5 "http://${TEST_HOST:?set TEST_HOST}:8080/"
```

* Check `call_name` and `net.dport` in stdout. The synthetic connection event below shows only selected fields. Addresses, source ports, and the number and order of events depend on the test environment.

```json
{
  "call_name": "tcp_connect",
  "event_type": "kprobe",
  "net.protocol": "TCP",
  "family": "AF_INET",
  "net.saddr": "192.0.2.10",
  "net.daddr": "192.0.2.20",
  "net.sport": "43210",
  "net.dport": "8080"
}
```
