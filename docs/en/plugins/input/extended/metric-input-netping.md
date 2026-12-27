# Network connectivity

## Overview

`metric_input_netping` monitors network connectivity. It runs ICMP ping, TCPing and HTTPing from the local host, emits the results as metric events and can report DNS resolution time for each target.

[Plugin source in plugins/input/netping/netping.go](https://github.com/alibaba/loongcollector/blob/main/plugins/input/netping/netping.go)

Each collector node runs only the ICMP, TCP and HTTP probes whose `src` matches its IP address. With `local_trigger_mode` enabled, an empty `src` defaults to the local node IP.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.4.1 or later.

## Configuration parameters

| Parameter | Type and default | Required | Description |
| --- | --- | --- | --- |
| Type | string, required, no default | Yes | Set to `metric_input_netping`. |
| disable_dns_metric | Boolean, `false` | No | Disable DNS timing and success and failure metrics. ICMP, TCP and HTTP probes still run. |
| timeout_seconds | Integer, `5` | No | Timeout for ICMP probes and TCP and HTTP connection establishment in seconds. Values of 1 or less or greater than 30 reset to 5. Each HTTP request also has a 10-second overall timeout. |
| interval_seconds | Integer, `60` | No | Probe interval in seconds. Values of 5 or less or greater than 86400 reset to 60. If the timeout exceeds the interval, the timeout resets to 5. |
| icmp | Array, `[]` | No | List of ICMP probes. Each entry includes `src`, `target` and `count`, with optional `name` and `labels`. |
| tcp | Array, `[]` | No | List of TCP probes. Each entry includes `src`, `target`, `port` and `count`, with optional `name` and `labels`. |
| http | Array, `[]` | No | List of HTTP probes. Each entry includes `src` and `target`, with optional `method`, `expect_response_contains`, `expect_code`, `name` and `labels`. |
| local_trigger_mode | Boolean, `false` | No | Use the local node IP as the probe source when `src` is empty. |

### ICMP settings

| Parameter | Type and default | Required | Description |
| --- | --- | --- | --- |
| src | String, `""` | Conditional | Probe source IP. This node runs only probes that match its IP address. You can leave this empty when `local_trigger_mode` is enabled. |
| target | string, required, no default | Yes | Destination IP address or domain name. |
| count | Integer, required, no default | Yes | Number of ICMP requests per collection. |
| name | String, `""` | No | The metric's `name` label. Defaults to `src -> target` when empty. |
| labels | Map of strings, `{}` | No | Custom labels to add to the metrics. |

### TCP settings

| Parameter | Type and default | Required | Description |
| --- | --- | --- | --- |
| src | String, `""` | Conditional | Probe source IP. This node runs only probes that match its IP address. You can leave this empty when `local_trigger_mode` is enabled. |
| target | string, required, no default | Yes | Destination IP address or domain name. |
| port | Integer, required, no default | Yes | Destination TCP port. |
| count | Integer, required, no default | Yes | Number of TCP connections per collection. |
| name | String, `""` | No | The metric's `name` label. Defaults to `src -> target:port` when empty. |
| labels | Map of strings, `{}` | No | Custom labels to add to the metrics. |

### HTTP settings

| Parameter | Type and default | Required | Description |
| --- | --- | --- | --- |
| src | String, `""` | Conditional | Probe source IP. This node runs only probes that match its IP address. You can leave this empty when `local_trigger_mode` is enabled. |
| target | string, required, no default | Yes | HTTP or HTTPS URL. Defaults to `http://` if the scheme is omitted. |
| method | String, `GET` | No | HTTP request method. |
| expect_response_contains | String, `""` | No | String expected in the response body. When specified, the probe fails if this string is absent. |
| expect_code | Integer, `200` | No | Expected HTTP status code. A different status code causes the probe to fail. |
| name | String, `""` | No | The metric's `name` label. Defaults to `src -> scheme://host` when empty. |
| labels | Map of strings, `{}` | No | Custom labels to add to the metrics. |

## Output metrics

### ICMP and TCP

The metric prefix is `ping` for ICMP and `tcping` for TCP. Round-trip time (RTT) metrics require at least one successful request in the probe.

- `<type>_total` counts all attempts in the current probe.
- `<type>_success` counts successful attempts.
- `<type>_failed` counts failed attempts.
- `<type>_rtt_min_ms` is the minimum round-trip time (RTT) of successful requests in milliseconds.
- `<type>_rtt_max_ms` is the maximum RTT of successful requests in milliseconds.
- `<type>_rtt_avg_ms` is the mean RTT of successful requests in milliseconds.
- `<type>_rtt_total_ms` is the sum of successful request RTTs in milliseconds.
- `<type>_rtt_stddev_ms` is the standard deviation of successful request RTTs in milliseconds.

ICMP metrics typically carry the `name`, `src`, `dst` and `src_host` labels. TCP metrics also carry `port`. Both include custom labels from `labels`.

### HTTP

HTTP probes emit the following metrics.

- `httping_total`, `httping_success`, `httping_failed`.
- `httping_rt_ms` measures the time from sending the request until the response headers arrive, in milliseconds. It excludes reading the body and is reported only for successful probes.
- `httping_response_bytes` measures the response body size in bytes for successful requests only.
- `httping_cert_ttl_days` reports the remaining lifetime of the HTTPS certificate in days when the response includes a recognized certificate.

HTTP metrics carry labels such as `name`, `src`, `url`, `src_host` and `method`, plus response details such as protocol, URL and status code.

### DNS

Unless you set `disable_dns_metric: true`, the plugin performs DNS lookups for probe targets and emits the following metrics.

- `dns_resolve_rt_ms` measures DNS resolution time in milliseconds. The plugin omits it when resolution fails.
- `dns_resolve_success` is 1 on success and 0 otherwise.
- `dns_resolve_failed` is 1 on failure and 0 otherwise.

DNS metrics carry the `dns_name`, `src` and `src_host` labels. Targets specified by IP address do not generate DNS metrics.

## Configuration example

The following configuration runs ICMP, TCP and HTTPS probes from the local host and prints the results to stdout.

```yaml
enable: true
inputs:
  - Type: metric_input_netping
    interval_seconds: 60
    timeout_seconds: 5
    icmp:
      - src: "192.0.2.10"
        target: "192.0.2.20"
        count: 3
        name: "gateway-icmp"
        labels:
          environment: "production"
    tcp:
      - src: "192.0.2.10"
        target: "example.com"
        port: 443
        count: 3
        name: "example-https"
    http:
      - src: "192.0.2.10"
        target: "https://example.com/health"
        method: "GET"
        expect_code: 200
        expect_response_contains: "ok"
    local_trigger_mode: false
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

When deploying the same configuration on multiple nodes, let the plugin use the local IP address as the probe source.

```yaml
enable: true
inputs:
  - Type: metric_input_netping
    local_trigger_mode: true
    icmp:
      - target: "192.0.2.20"
        count: 3
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

## Sample output

The following [stdout](../../flusher/extended/flusher-stdout.md) excerpt shows an ICMP probe. `ping_rtt_avg_ms` is the average round-trip time in milliseconds. Replace the sample addresses with test targets in your environment and ensure the process has permission to run the probes.

```json
{
  "eventType": "metric",
  "name": "ping_rtt_avg_ms",
  "tags": {
    "name": "gateway-icmp",
    "src": "192.0.2.10",
    "dst": "192.0.2.20",
    "src_host": "collector-1",
    "environment": "production"
  },
  "value": 1.234
}
```
