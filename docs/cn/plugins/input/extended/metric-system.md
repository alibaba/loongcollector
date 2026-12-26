# 主机监控数据

## 简介

`metric_system_v2` `input` 插件用于采集主机的监控数据（例如 CPU、内存、负载、磁盘、网络等）。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.6.0 及以上

## 配置参数

| 参数 | 类型 | 是否必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| Type | string | 是 | 无 | 固定为 `metric_system_v2`。 |
| IntervalMs | int | 否 | 继承全局设置 | 采集间隔，单位为毫秒。未配置时使用 `global.InputIntervalMs`。 |
| CPU | bool | 否 | true | 采集 CPU 计数器。 |
| CPUPercent | bool | 否 | true | 开启 CPU 采集时，计算相邻两次采样间的使用率。 |
| Mem | bool | 否 | true | 采集内存指标。 |
| Disk | bool | 否 | true | 采集磁盘 I/O 和文件系统使用量。 |
| Disks | []string | 否 | 空 | 限制采集 I/O 计数器的设备名，例如 `["sda"]`。空列表表示不限制。 |
| ExcludeDiskPath | string | 否 | 见下文 | 排除挂载路径的正则表达式，空字符串关闭该项过滤。 |
| ExcludeDiskFsType | string | 否 | 见下文 | 排除文件系统类型的正则表达式，空字符串关闭该项过滤。 |
| Net | bool | 否 | true | 采集网卡流量、包速率和错误率等指标。 |
| Protocol | bool | 否 | true | 采集网络协议统计信息。 |
| TCP | bool | 否 | false | 在 Linux 上开启 `Protocol` 时，额外统计 TCP 连接状态等信息。 |
| OpenFd | bool | 否 | true | 采集文件描述符使用情况。 |
| Labels | map[string]string | 否 | 空 | 追加自定义指标标签。 |

`ExcludeDiskPath` 的默认值为 `^/(dev|proc|sys|var/lib/docker/.+|var/lib/kubelet/pods/.+)($|/)`。`ExcludeDiskFsType` 的默认值为 `^(autofs|binfmt_misc|cgroup|configfs|debugfs|devpts|devtmpfs|fusectl|hugetlbfs|mqueue|overlay|proc|procfs|pstore|rpc_pipefs|securityfs|sysfs|tracefs)$`。

插件还采集系统负载和启动时间。不要依赖 `Core` 或 `NetInterfaces` 筛选指标，当前采集逻辑不读取这两个字段。

## 样例

在 Linux 主机上每 10 秒采集一次。按采样差值计算的速率至少需要两个采样点。

### 采集配置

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

#### 输出

以下节选展示网卡每秒发出的包数。接口名称和实际值随主机而异。

```json
{
  "eventType": "metric",
  "name": "net_out_pkt",
  "tags": {"cluster": "loongcollector-test-cluster", "interface": "eth0"},
  "value": 12.5
}
```
