# 系统参数

LoongCollector 在启动时加载实例配置，控制进程资源、配置扫描和投递等行为。默认文件为 `conf/instance_config/local/loongcollector_config.json`。需要调整配置根目录时，使用 `LOONG_CONF_DIR`，详见[目录结构说明](../installation/loongcollector-dir.md)。`LOONG_CONFIG` 和 `ALIYUN_LOGTAIL_CONFIG` 仅用于 [Logtail 兼容模式](../installation/logtail-mode.md)下的旧版实例配置。

## 参数列表

下表给出开源版常用参数的默认值。镜像、启动参数、环境变量和部署配置可能覆盖这些值。采集插件的参数写入单独的[采集配置](collection-config.md)。

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `cpu_usage_limit` | number | 2.0 | 进程 CPU 软阈值，以单核为 1。例如 0.5 表示半个核。 |
| `mem_usage_limit` | int | 2048 | 进程常驻内存（RSS）软阈值，单位为 MiB。 |
| `monitor_interval` | int | 30 | 资源监测周期，单位为秒。 |
| `cpu_limit_num`、`mem_limit_num` | int | 10 | 允许连续超过相应软阈值的采样次数。超过此次数可能触发进程退出。 |
| `default_access_key_id` | string | 空 | 写入 SLS 使用的默认 AccessKey ID。 |
| `default_access_key` | string | 空 | 对应的 AccessKey Secret。启动日志可能记录配置值。限制配置文件和日志的读取权限，使用仅有目标资源写入权限的凭证。 |
| `config_scan_interval` | int | 10 | 本地配置文件的扫描间隔，单位为秒。 |
| `check_point_filename` | string | 随模式变化 | 文件采集检查点路径。默认模式下为数据目录中的 `file_check_point`。相对路径按可执行文件所在目录解析。 |
| `check_point_file_path` | string | 随模式变化 | 未设置 `check_point_filename` 时使用的检查点路径。两者配置一个即可。 |
| `enable_env_ref_in_config` | bool | true | 是否替换采集配置字符串中的环境变量引用。 |
| `send_running_status` | bool | true | 仅控制旧版 `logtail_status_profile` 运行状态上报。设为 `false` 不会禁用其他网络请求或自身指标采集。导出自身指标请使用 [`input_internal_metrics`](../plugins/input/native/input-internal-metrics.md)。 |
| `host_path_blacklist` | string | 空 | 按子串排除宿主机路径。多个子串在 Linux 上用 `:` 分隔，在 Windows 上用 `;` 分隔。 |
| `ignored_interfaces` | string | `kube-ipvs0,nodelocaldns,docker0` | Linux 上根据主机名解析 IPv4 和枚举网卡地址时忽略的接口名，用逗号分隔。清空列表后仍有回环接口等内置限制。 |
| `working_interface` | string | 空 | Linux 上优先用指定网卡确定主机 IP，取不到有效地址时再按主机名解析。发送连接绑定时优先于 `bind_interface`。 |
| `max_bytes_per_sec` | int | 26214400 | 原生发送链路的速率限制，单位为字节/秒。请设置为至少 1048576。 |
| `send_request_concurrency` | int | 15 | 异步发送并发数。低于 15 时按 15 处理，高于 80 时按 80 处理。 |
| `process_thread_count` | int | 1 | 处理线程数。增加线程前请先确认瓶颈位于处理阶段。 |
| `sls_request_dscp` | int | -1 | C++ 向 SLS 发送请求时使用的 DSCP 值。-1 表示不设置，可设置为 0～63。 |
| `ebpf.receive_event_chan_cap` | int | 4096 | 保留参数。当前实现不会用它设置公共事件队列容量。 |
| `ebpf.admin_config.debug_mode` | bool | false | 保留参数。当前实现读取该值，但不据此开启调试。 |
| `ebpf.admin_config.log_level` | string | warn | 保留参数。当前实现读取该值，但不据此调整日志级别。 |
| `enable_ebpf_network_secure`、`enable_ebpf_cpu_profiling` | bool | false | Linux 上分别控制网络安全和 CPU 剖析插件的注册。使用前先开启对应开关并重启。 |
| `enable_ebpf_network_observer`、`enable_ebpf_process_secure`、`enable_ebpf_file_secure`、`enable_ebpf_agentsight` | bool | true | Linux 上分别控制网络观测、进程安全、文件安全和 AgentSight 输入插件的注册。实际采集还需内核、权限和依赖库满足要求。 |

CPU 和内存软阈值不能代替操作系统或容器资源限制。RSS 超过内存阈值的 5 倍时还可能提前触发保护。若需要退出后自动恢复，请配置[进程守护](../installation/daemon.md)。在 Kubernetes 中应为内存峰值和缓冲区留出余量，结合实际负载调整 Pod 限额和进程阈值。

### 典型配置

以下是一个 Linux 示例。将需要的键合并到同一份 JSON 对象中。表中的点号表示对象层级。修改启动参数后重启实例，并在[运行日志](logging.md)中检查加载结果。

```json
{
    "cpu_usage_limit": 1.0,
    "mem_usage_limit": 1024,
    "config_scan_interval": 10,
    "send_running_status": false,
    "ignored_interfaces": "kube-ipvs0,nodelocaldns,docker0,cni0"
}
```

## 环境变量

### 与实例配置对应的规则

已注册的启动参数可使用同名环境变量或 `LOONG_` 加大写参数名。目录和兼容模式等变量有独立的读取逻辑。避免同时设置多个相互冲突的值。

| 环境变量 | 用途 |
| --- | --- |
| `LOONG_IGNORED_INTERFACES` | 对应 `ignored_interfaces`，例如 `kube-ipvs0,nodelocaldns,docker0`。 |
| `LOONG_CPU_USAGE_LIMIT`、`LOONG_MEM_USAGE_LIMIT` | 通过资源环境变量设置 CPU 和内存阈值，有效值分别至少为 0.4 核和 384 MiB。 |
| `LOONG_ENV_TAGS` | 指定要作为标签的进程环境变量名。多个名称用竖线分隔，例如 `REGION\|ZONE`。另见 [`AgentEnvMetaTagKey`](collection-config.md#格式)。 |
| `ALIYUN_LOGTAIL_CHECK_POINT_PATH` | 覆盖实例配置中的文件采集检查点路径。迁移前请核对[实际路径](../installation/loongcollector-dir.md#配置兼容性说明)。 |
| `LOGTAIL_LOG_LEVEL` | 启动时覆盖日志级别。临时调试可用 `debug`，详见[日志](logging.md)。 |

### containerd 运行时环境变量

| 环境变量 | 用途 |
| --- | --- |
| `CONTAINERD_SOCK_PATH` | 指定采集器可访问的 containerd 套接字，例如 `/run/containerd/containerd.sock`。 |
| `CONTAINERD_STATE_DIR` | 指定 containerd 的运行状态目录。请核对节点的 containerd 配置中的 `state` 及挂载路径。 |

更多配置项见 [AppConfig.cpp](https://github.com/alibaba/loongcollector/blob/main/core/app_config/AppConfig.cpp) 和 [LogtailCommonFlags.cpp](https://github.com/alibaba/loongcollector/blob/main/core/common/LogtailCommonFlags.cpp)。
