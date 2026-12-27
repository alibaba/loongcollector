# input_process_security 插件

## 简介

`input_process_security` 使用 eBPF 探针记录进程启动、退出等事件。命令行参数可能包含敏感信息，请限制日志访问权限。

请使用支持 eBPF 的 Linux x86-64 主机。默认环境检查要求内核版本至少为 4.19。请确认 BTF、驱动和运行权限可用，并检查采集器日志。实例开关 `enable_ebpf_process_secure` 默认开启。该输入是全局单例，请单独配置。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.1.6 及以上

## 配置参数

| **参数** | **类型** | **是否必填** | **默认值** | **说明** |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 插件类型，固定为 `input_process_security`。 |

## 输出格式

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| exec\_id | string | 由主机名、内核时间和 PID [生成的执行标识](https://github.com/alibaba/loongcollector/blob/main/core/common/ProcParser.cpp)。用 `exec_id` 关联同一次执行的事件，避免混淆被复用的 PID。 |
| pid | string | 进程 ID |
| uid | string | 账号 ID |
| user | string | 进程运行的用户信息 |
| call\_name | string | 事件名称，包括 `execve`（执行）、`clone`（克隆）和 `exit`（退出）。 |
| binary | string | 可执行文件路径，例如 `/usr/bin/python3`。 |
| arguments | string | 进程参数 |
| cwd | string | 当前工作目录 |
| ktime | string | 用于关联进程的内核时间值，不能直接当作 Unix 时间戳。 |
| cap.permitted | string | 许可能力集，限定线程可启用的 [Linux 能力](https://man7.org/linux/man-pages/man7/capabilities.7.html)。 |
| cap.effective | string | 有效能力集，内核检查线程权限时使用。 |
| cap.inheritable | string | 可继承能力集，在 `execve` 时保留，与可执行文件的能力设置共同影响执行后的许可能力集。 |
| parent.exec\_id | string | 父进程执行 ID。仅在[进程缓存](https://github.com/alibaba/loongcollector/blob/main/core/ebpf/plugin/ProcessCacheManager.cpp)命中父进程时填充 `parent.*` 字段。 |
| parent.ktime | string | 父进程的内核时间值。 |
| parent.container.id | string | 父进程所在容器的 ID，已知时输出。 |
| parent.pid | string | 父进程 ID |
| parent.uid | string | 父进程账号 ID |
| parent.user | string | 父进程运行的用户信息 |
| parent.binary | string | 父进程可执行文件路径 |
| parent.arguments | string | 父进程参数 |
| parent.cwd | string | 父进程工作路径 |
| exit\_code | string | 进程退出码（仅在 exit 事件中出现） |
| exit\_tid | string | 退出线程 ID（仅在 exit 事件中出现） |
| event_type | string | 事件类型，如 `kprobe`。 |

### K8s

以下字段取决于可用的容器和 Kubernetes 元数据。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| k8s.namespace | string | K8s 命名空间 |
| k8s.pod.name | string | K8s Pod 名称 |
| k8s.container.name | string | 从容器元数据中获取的容器名称。 |
| k8s.workload.name | string | K8s 负载名称 |
| k8s.workload.kind | string | K8s 负载类型 |

### Container

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| container.id | string | 容器 ID |
| container.image.name | string | 镜像名称 |

## 样例

### 采集进程安全数据

* 输入

加载配置后，运行一个短时间内自动退出的进程。

```bash
python3 -c 'import time; time.sleep(2)'
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_process_security
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* 输出

按 `pid` 和 `exec_id` 关联启动与退出事件。以下为两条事件的部分字段，示例主机名为 `demo`。执行标识、进程号、内核时间和路径以实际输出为准。

```jsonl
{"pid":"12345","ktime":"1234567890000","exec_id":"ZGVtbzoxMjM0NTY3ODkwMDAwOjEyMzQ1","binary":"/usr/bin/python3","call_name":"execve"}
{"pid":"12345","ktime":"1234567890000","exec_id":"ZGVtbzoxMjM0NTY3ODkwMDAwOjEyMzQ1","binary":"/usr/bin/python3","call_name":"exit","exit_code":"0","exit_tid":"12345"}
```
