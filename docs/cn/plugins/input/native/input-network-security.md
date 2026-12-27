# input_network_security 插件

## 简介

`input_network_security` 使用 eBPF 探针采集 TCP 连接、发送和关闭事件。输出可能包含进程路径和命令行参数。请在授权范围内采集，避免在命令行中传递密钥，并限制日志访问权限。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Dev](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.1.4 及以上

## 配置参数

此插件仅适用于支持 eBPF 的 Linux x86-64 主机。默认环境检查要求内核版本至少为 4.19，请确认 BTF 可用。该输入是全局单例，默认未注册。请先在[实例配置](../../../configuration/system-config.md)顶层设置 `"enable_ebpf_network_secure": true`，重启 LoongCollector 后再加载采集配置。检查运行日志，确认驱动、内核和权限均满足要求。

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 固定为 `input_network_security`。 |
| ProbeConfig | object | 否 | / | 探针配置。 |
| ProbeConfig.AddrFilter | object | 否 | / | 按源地址、目的地址、源端口或目的端口筛选。 |
| ProbeConfig.AddrFilter.DestAddrList | []string | 否 | 空 | 只保留指定目的 IP 地址或网段的事件。 |
| ProbeConfig.AddrFilter.DestAddrBlackList | []string | 否 | 空 | 排除指定目的 IP 地址或网段的事件。 |
| ProbeConfig.AddrFilter.DestPortList | []uint | 否 | 空 | 只保留指定目的端口的事件。 |
| ProbeConfig.AddrFilter.DestPortBlackList | []uint | 否 | 空 | 排除指定目的端口的事件。 |
| ProbeConfig.AddrFilter.SourceAddrList | []string | 否 | 空 | 只保留指定源 IP 地址或网段的事件。 |
| ProbeConfig.AddrFilter.SourceAddrBlackList | []string | 否 | 空 | 排除指定源 IP 地址或网段的事件。 |
| ProbeConfig.AddrFilter.SourcePortList | []uint | 否 | 空 | 只保留指定源端口的事件。 |
| ProbeConfig.AddrFilter.SourcePortBlackList | []uint | 否 | 空 | 排除指定源端口的事件。 |

四个维度分别配置。同一维度的允许列表和排除列表不能同时非空，否则驱动会拒绝配置。例如 `DestPortList` 和 `DestPortBlackList` 只能指定其一。两者都省略时，不按目的端口筛选。

端口使用整数，地址使用字符串。例如 `DestPortList: [8080]` 中的端口不加引号。列表或元素类型错误时，插件可能只记录告警并清空相应条件，导致采集范围扩大。请在隔离环境检查配置告警和实际输出，勿将过滤条件当作敏感数据的访问控制。

## 输出格式

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| call_name | string | 探针函数名，包括 `tcp_connect`、`tcp_sendmsg` 和 `tcp_close`。 |
| event_type | string | 探针类型，此处为 `kprobe`。 |
| net.protocol | string | 传输层协议，此处为 `TCP`。 |
| family | string | 地址族，例如 `AF_INET` 或 `AF_INET6`。 |
| net.saddr | string | 源 IP 地址。 |
| net.daddr | string | 目的 IP 地址。 |
| net.sport | string | 源端口。 |
| net.dport | string | 目的端口。 |
| netns | string | 网络命名空间标识。 |

其他进程字段见 [input_process_security](input-process-security.md)。

## 样例

### 采集网络安全事件

在隔离环境中准备一个由你管理、从采集主机可达的 HTTP 测试服务。示例使用 TCP 端口 `8080`。若服务使用其他端口，同时修改配置和请求命令。

* 先加载采集配置，确认探针已启用。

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

* 在采集主机设置 `TEST_HOST` 为测试服务的主机名或 IPv4 地址，再发起一次直连请求。

```bash
curl --noproxy '*' --max-time 5 "http://${TEST_HOST:?set TEST_HOST}:8080/"
```

* 检查标准输出中的 `call_name` 和 `net.dport`。以下为一次连接事件的合成示例，仅列出部分字段。具体地址、源端口、事件数量及顺序取决于测试环境。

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
