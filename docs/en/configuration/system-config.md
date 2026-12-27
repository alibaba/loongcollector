# System parameters

LoongCollector loads instance settings at startup to control process resources, configuration scanning, and delivery. The default file is `conf/instance_config/local/loongcollector_config.json`. To change the configuration root, set `LOONG_CONF_DIR` as described in [Directory layout](../installation/loongcollector-dir.md). `LOONG_CONFIG` and `ALIYUN_LOGTAIL_CONFIG` apply only to legacy instance configuration in [Logtail compatibility mode](../installation/logtail-mode.md).

## Parameter reference

The table lists common defaults for the open source distribution. Images, startup flags, environment variables, and deployment settings can override them. Specify plugin settings in a separate [collection configuration](collection-config.md).

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `cpu_usage_limit` | number | 2.0 | Soft CPU threshold for the process in units of one core. For example, 0.5 represents half a core. |
| `mem_usage_limit` | int | 2048 | Soft threshold for process resident memory (RSS) in MiB. |
| `monitor_interval` | int | 30 | Resource sampling interval in seconds. |
| `cpu_limit_num`, `mem_limit_num` | int | 10 | Number of consecutive samples allowed above each soft threshold. Exceeding this count can cause the process to exit. |
| `default_access_key_id` | string | Empty | Default AccessKey ID for writing to SLS. |
| `default_access_key` | string | Empty | Corresponding AccessKey secret. Startup logs can contain configuration values. Restrict read access to configuration files and logs. Use credentials with write permission only for the target resources. |
| `config_scan_interval` | int | 10 | Interval in seconds between scans for local configuration changes. |
| `check_point_filename` | string | Depends on the mode | File collection checkpoint path. The default layout uses `file_check_point` in the data directory. Relative paths resolve against the directory containing the executable. |
| `check_point_file_path` | string | Depends on the mode | Checkpoint path used when `check_point_filename` is unset. Set only one of these two options. |
| `enable_env_ref_in_config` | bool | true | Whether to expand environment variable references in collection configuration strings. |
| `send_running_status` | bool | true | Controls only legacy `logtail_status_profile` reporting. Setting it to `false` leaves other network requests and internal metric collection enabled. To export internal metrics, use [`input_internal_metrics`](../plugins/input/native/input-internal-metrics.md). |
| `host_path_blacklist` | string | Empty | Exclude host paths by substring. Separate substrings with `:` on Linux and `;` on Windows. |
| `ignored_interfaces` | string | `kube-ipvs0,nodelocaldns,docker0` | Comma-separated interface names to ignore during IPv4 hostname resolution and interface address enumeration on Linux. Built-in exclusions such as loopback still apply with an empty list. |
| `working_interface` | string | Empty | On Linux, prefer this interface for the host IP and fall back to hostname resolution if no usable address is available. Takes precedence over `bind_interface` when binding outbound connections. |
| `max_bytes_per_sec` | int | 26214400 | Native delivery rate limit in bytes per second. Set to at least 1048576. |
| `send_request_concurrency` | int | 15 | Concurrent asynchronous sends. Values below 15 are raised to 15 and values above 80 are capped at 80. |
| `process_thread_count` | int | 1 | Number of processing threads. Confirm that processing is the bottleneck before increasing the count. |
| `sls_request_dscp` | int | -1 | DSCP value for C++ requests to SLS. Use -1 to leave it unset or specify a value from 0 to 63. |
| `ebpf.receive_event_chan_cap` | int | 4096 | Reserved. The current implementation does not use this value to size the shared event queue. |
| `ebpf.admin_config.debug_mode` | bool | false | Reserved. The current implementation reads the value without enabling debugging. |
| `ebpf.admin_config.log_level` | string | warn | Reserved. The current implementation reads the value without changing the log level. |
| `enable_ebpf_network_secure`, `enable_ebpf_cpu_profiling` | bool | false | Control registration of the network security and CPU profiling plugins, respectively, on Linux. Enable the relevant flag and restart before use. |
| `enable_ebpf_network_observer`, `enable_ebpf_process_secure`, `enable_ebpf_file_secure`, `enable_ebpf_agentsight` | bool | true | Control registration of network observability, process security, file security, and AgentSight inputs, respectively, on Linux. Collection also requires a compatible kernel, permissions, and libraries. |

Set operating system or container resource limits in addition to these soft thresholds. A protective shutdown may occur earlier if RSS exceeds five times the memory threshold. To restart automatically, configure a [process supervisor](../installation/daemon.md). In Kubernetes, leave room for memory peaks and buffers. Tune Pod limits and process thresholds to the actual workload.

### Example configuration

The following example targets Linux. Merge the keys you need into one JSON object. Dots in the table indicate nesting. After changing startup settings, restart the instance and check the [runtime logs](logging.md) to confirm that the settings loaded.

```json
{
    "cpu_usage_limit": 1.0,
    "mem_usage_limit": 1024,
    "config_scan_interval": 10,
    "send_running_status": false,
    "ignored_interfaces": "kube-ipvs0,nodelocaldns,docker0,cni0"
}
```

## Environment variables

### Mapping to instance settings

For registered startup parameters, use an environment variable with the same name or prefix the uppercase name with `LOONG_`. Directory and compatibility mode variables have their own lookup rules. Avoid setting conflicting values.

| Environment variables | Purpose |
| --- | --- |
| `LOONG_IGNORED_INTERFACES` | Maps to `ignored_interfaces`. An example value is `kube-ipvs0,nodelocaldns,docker0`. |
| `LOONG_CPU_USAGE_LIMIT`, `LOONG_MEM_USAGE_LIMIT` | Set CPU and memory thresholds through environment variables. The respective minimum values are 0.4 cores and 384 MiB. |
| `LOONG_ENV_TAGS` | Names of process environment variables to add as tags. Separate multiple names with a vertical bar, as in `REGION\|ZONE`. See also [`AgentEnvMetaTagKey`](collection-config.md#format). |
| `ALIYUN_LOGTAIL_CHECK_POINT_PATH` | Override the file checkpoint path in the instance configuration. Check the [effective path](../installation/loongcollector-dir.md#configuration-compatibility) before migrating. |
| `LOGTAIL_LOG_LEVEL` | Override the log level at startup. Use `debug` for temporary diagnostics. See [Logging](logging.md). |

### Environment variables for containerd

| Environment variables | Purpose |
| --- | --- |
| `CONTAINERD_SOCK_PATH` | Path to a containerd socket accessible to the collector, such as `/run/containerd/containerd.sock`. |
| `CONTAINERD_STATE_DIR` | Path to the containerd runtime state directory. Check `state` in the node's containerd configuration and verify the mount path. |

For additional settings, see [AppConfig.cpp](https://github.com/alibaba/loongcollector/blob/main/core/app_config/AppConfig.cpp) and [LogtailCommonFlags.cpp](https://github.com/alibaba/loongcollector/blob/main/core/common/LogtailCommonFlags.cpp).
