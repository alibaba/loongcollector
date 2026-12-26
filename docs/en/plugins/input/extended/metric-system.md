# Host metrics

## Overview

The `metric_system_v2` `input` plugin collects host metrics such as CPU, memory, load, disk and network usage.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.6.0 or later.

## Configuration parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| Type | string | Yes | None | Set to `metric_system_v2`. |
| IntervalMs | int | No | Inherited from global settings | Collection interval in milliseconds. Defaults to `global.InputIntervalMs`. |
| CPU | bool | No | true | Collect CPU counters. |
| CPUPercent | bool | No | true | With CPU collection enabled, calculate usage between consecutive samples. |
| Mem | bool | No | true | Collect memory metrics. |
| Disk | bool | No | true | Collect disk I/O and filesystem usage. |
| Disks | []string | No | Empty | Restrict I/O counters to named devices, for example `["sda"]`. An empty list allows all devices. |
| ExcludeDiskPath | string | No | See below | Regular expression for excluding mount paths. An empty string disables this filter. |
| ExcludeDiskFsType | string | No | See below | Regular expression for excluding filesystem types. An empty string disables this filter. |
| Net | bool | No | true | Collect network interface traffic, packet rates and error rates. |
| Protocol | bool | No | true | Collect network protocol statistics. |
| TCP | bool | No | false | On Linux with `Protocol` enabled, also collect statistics such as TCP connection states. |
| OpenFd | bool | No | true | Collect file descriptor usage. |
| Labels | map[string]string | No | Empty | Add custom metric labels. |

`ExcludeDiskPath` defaults to `^/(dev|proc|sys|var/lib/docker/.+|var/lib/kubelet/pods/.+)($|/)`. `ExcludeDiskFsType` defaults to `^(autofs|binfmt_misc|cgroup|configfs|debugfs|devpts|devtmpfs|fusectl|hugetlbfs|mqueue|overlay|proc|procfs|pstore|rpc_pipefs|securityfs|sysfs|tracefs)$`.

The plugin also collects system load and boot time. The current implementation ignores `Core` and `NetInterfaces`, so these fields cannot filter metrics.

## Examples

Collect from a Linux host every 10 seconds. Rates calculated from differences between samples require at least two samples.

### Collection configuration

```yaml
enable: true
inputs:
  - Type: metric_system_v2
    IntervalMs: 10000
    CPU: true
    Mem: true
    Disk: true
    Net: true
    Protocol: true
    TCP: true
    OpenFd: true
    CPUPercent: true
    Labels:
      cluster: loongcollector-test-cluster
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

#### Output

This excerpt shows packets sent per second by a network interface. Interface names and values vary by host.

```json
{
  "eventType": "metric",
  "name": "net_out_pkt",
  "tags": {"cluster": "loongcollector-test-cluster", "interface": "eth0"},
  "value": 12.5
}
```
