# input_process_security plugin

## Overview

`input_process_security` uses eBPF probes to record process events such as execution and exit. Command-line arguments can contain sensitive information. Restrict access to these logs.

Use an eBPF-capable Linux x86-64 host. The default environment check requires kernel 4.19 or later. Verify BTF availability, the driver, and runtime permissions, then check the collector logs. The instance switch `enable_ebpf_process_secure` is on by default. This input is a global singleton. Configure it as the only input in its pipeline.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.1.6 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `input_process_security`. |

## Output format

| Field | Type | Description |
| --- | --- | --- |
| exec\_id | string | [Execution ID generated](https://github.com/alibaba/loongcollector/blob/main/core/common/ProcParser.cpp) from the hostname, kernel time, and PID. Use `exec_id` to correlate events from the same execution and avoid confusing processes that reuse a PID. |
| pid | string | Process ID |
| uid | string | User ID |
| user | string | User running the process |
| call\_name | string | Event name, including `execve` (execution), `clone` (cloning), and `exit` (exit). |
| binary | string | Executable path, for example `/usr/bin/python3`. |
| arguments | string | Process arguments |
| cwd | string | Current working directory |
| ktime | string | Kernel time value used for process correlation. Do not interpret it directly as a Unix timestamp. |
| cap.permitted | string | Permitted set, which limits the [Linux capabilities](https://man7.org/linux/man-pages/man7/capabilities.7.html) that the thread can enable. |
| cap.effective | string | Effective set used by the kernel for thread permission checks. |
| cap.inheritable | string | Inheritable set, preserved across `execve`. Together with the executable's file capabilities, it contributes to the new permitted set. |
| parent.exec\_id | string | Parent execution ID. The plugin populates `parent.*` fields only when it finds the parent in the [process cache](https://github.com/alibaba/loongcollector/blob/main/core/ebpf/plugin/ProcessCacheManager.cpp). |
| parent.ktime | string | Kernel time value for the parent process. |
| parent.container.id | string | ID of the parent process's container, if known. |
| parent.pid | string | Parent process ID |
| parent.uid | string | Parent process user ID |
| parent.user | string | User running the parent process |
| parent.binary | string | Path to the parent executable |
| parent.arguments | string | Parent process arguments |
| parent.cwd | string | Parent working directory |
| exit\_code | string | Process exit code (exit events only) |
| exit\_tid | string | Exiting thread ID (exit events only) |
| event_type | string | Event type, such as `kprobe`. |

### K8s

The following fields depend on the available container and Kubernetes metadata.

| Field | Type | Description |
| --- | --- | --- |
| k8s.namespace | string | Kubernetes namespace |
| k8s.pod.name | string | Kubernetes Pod name |
| k8s.container.name | string | Container name from container metadata. |
| k8s.workload.name | string | Kubernetes workload name |
| k8s.workload.kind | string | Kubernetes workload kind |

### Container

| Field | Type | Description |
| --- | --- | --- |
| container.id | string | Container ID |
| container.image.name | string | Image name |

## Examples

### Collect process security events

* Input

After loading the configuration, run a short-lived process.

```bash
python3 -c 'import time; time.sleep(2)'
```

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_process_security
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* Output

Use `pid` and `exec_id` to correlate execution and exit events. The following records show selected fields for a host named `demo`. Execution IDs, process IDs, kernel times, and paths will vary.

```jsonl
{"pid":"12345","ktime":"1234567890000","exec_id":"ZGVtbzoxMjM0NTY3ODkwMDAwOjEyMzQ1","binary":"/usr/bin/python3","call_name":"execve"}
{"pid":"12345","ktime":"1234567890000","exec_id":"ZGVtbzoxMjM0NTY3ODkwMDAwOjEyMzQ1","binary":"/usr/bin/python3","call_name":"exit","exit_code":"0","exit_tid":"12345"}
```
