# 系统参数

LoongCollector 启动时会加载**实例级**系统参数配置文件，用于进程资源、credential、热加载间隔等行为。发行版默认路径为 `conf/instance_config/local/loongcollector_config.json`。目录布局参考文档：[目录结构说明](../installation/loongcollector-dir.md)。

为兼容历史环境，仍可通过环境变量指定该文件路径：`LOONG_CONFIG` 或 `ALIYUN_LOGTAIL_CONFIG`。若文档或安装包中仍出现 `ilogtail_config.json` 等文件名，多指同一类实例级配置，以实际部署包为准。

## 参数列表

| 参数                      | 类型     | 说明                                                                                                                                                                                                                                   |
| ----------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `cpu_usage_limit`       | double | <p>CPU使用阈值，以单核计算。取值范围：0.1~当前机器的CPU核心数</p><p><strong></strong></p><p><strong>警告</strong> `cpu_usage_limit`为软限制，实际 **LoongCollector** 进程占用的 CPU 可能超过限制值，超限 5 分钟后将触发熔断保护，**进程会自动重启**。</p><p>例如设置为 0.4，表示将尽可能限制 CPU 使用为单核的 40%，超出后触发上述保护逻辑。</p> |
| `mem_usage_limit`       | Int    | <p>内存使用阈值。</p><p><strong>警告</strong> `mem_usage_limit`为软限制，实际 **LoongCollector** 进程占用的内存可能超过限制值，超限 5 分钟后将触发熔断保护，**进程会自动重启**。</p>                                                                                      |
| `resource_limit_from_cgroup` | Bool | <p>默认 `false`。开启后，启动时从进程的 cgroup v1 或 v2 读取 CPU（核）与内存（MiB）配额。读到有限配额时，覆盖相应的 `cpu_usage_limit` 或 `mem_usage_limit`（含环境变量与 JSON 配置）。某项资源没有可读的有限配额时，保留该项原配置值。</p><p>仅启动时读取一次，容器原地扩缩容需重启生效。</p><p>对应环境变量 `resource_limit_from_cgroup` 或 `LOONG_RESOURCE_LIMIT_FROM_CGROUP`。</p> |
| `cgroup_root_path` | String | <p>默认 `/sys/fs/cgroup`。使用默认值时，通过 `/proc/self/cgroup` 和 `/proc/self/mountinfo` 定位进程所在的 cgroup。分别对 CPU 和内存，从进程所在组到可见挂载根取最严格的有限配额。叶子组为 `max` 时仍会采用可见父组的有限配额。私有命名空间内只能检查已挂载的层级。</p><p>设置为其他目录时，直接读取该目录下的 v2 配额文件，或其 `cpu`、`cpu,cpuacct` 和 `memory` 子目录下的 v1 文件。对应环境变量 `cgroup_root_path` 或 `LOONG_CGROUP_ROOT_PATH`。</p> |
| `default_access_key_id` | String | 写入 `SLS` 的 `access_id`，需要具备写入权限。                                                                                                                                                                                                                |
| `default_access_key`    | String | 写入 `SLS` 的 `access_key`，需要具备写入权限。                                                                                                                                                                                                                 |
| `config_scan_interval`    | Int | **采集配置**等本地定义文件（`continuous_pipeline_config` / `onetime_pipeline_config` 等）热加载扫描间隔，单位为秒。 |
| `data_server_port`    | Int |<p>用于控制 `flusher_sls` 往 `SLS` 发送的协议类型。</p> <p>取值范围：443（默认），表示使用 `HTTPS` 协议发送；80表示使用 `HTTP` 协议发送。</p><p>如果使用`SLS`内网域名写入，建议使用`HTTP`协议发送，提高传输性能。</p> |
| `send_running_status`    | Bool | 为更好地了解 **LoongCollector** 的使用情况以便规划产品能力，进程会上报一些脱敏后的运行统计信息。您也可以手动关闭此开关。                                              |
| `host_path_blacklist` | String | 全局主机路径黑名单，黑名单为子串匹配，Linux下多个子串以:分隔，Windows下以;分隔。比如禁止采集NAS挂载，可以配置为`/volumes/kubernetes.io~csi/nas-`。 |
| `ignored_interfaces` | String | <p>仅 <strong>Linux</strong>。逗号分隔的<strong>网卡接口名</strong>列表：在根据主机名解析本机 IPv4、以及枚举网卡 IPv4 集合时，这些接口上的地址会被忽略，避免把虚拟网卡/网桥地址当成节点主 IP。</p><p>回环接口 <code>lo</code> 与 <code>127.*</code> 始终不参与，无需写入本项。</p><p>默认值为 <code>kube-ipvs0,nodelocaldns,docker0</code>，常见于 Kubernetes + Docker 节点（kube-proxy IPVS、NodeLocal DNS、Docker 默认网桥）。若环境中还有其它干扰接口（如部分 CNI 网卡），可在此追加名称，或用环境变量覆盖。</p><p>对应 gflag 与 JSON 顶层键同名；仅影响 C++ 侧主机 IP 相关逻辑。</p> |
| `metrics_report_method` | String | <p>自身指标输出方式。默认为空，即不输出指标。</p><p>当前支持的值：</br>`file`：每分钟将指标输出到`ilogtail`运行目录下的`self_metrics`目录，文件格式为`self-metrics-&{time}.json`，最多保留60个指标文件（即1小时的数据）。该方式适合本地调试使用。</p> |
| `max_bytes_per_sec` | Int | 全局发送字节速率上限相关（与默认 `default_send_byte_per_sec` 等配合，详见代码）。 |
| `send_request_concurrency` | Int | 异步发送并发度（有上下限裁剪，见代码）。 |
| `process_thread_count` | Int | <p>处理线程数，默认 1。</p><p>开启 `resource_limit_from_cgroup` 且**未显式配置**本项时，自动取 cgroup CPU 核数（四舍五入取整，下限 1，上限为机器硬件并发数），即与 `cpu_usage_limit` 一致；显式配置（环境变量/JSON/命令行）优先，不会被覆盖。</p> |
| `ebpf.receive_event_chan_cap` | Int | 用于接收内核事件的队列大小，默认为 4096 |
| `ebpf.admin_config.debug_mode` | Bool | 是否开启 ebpf debug 模式，默认为 false |
| `ebpf.admin_config.log_level` | String | ebpf 相关的日志级别，包括 info warn 和 debug，默认为 warn |
| `sls_request_dscp` | Int | 设置C++部分发送到SLS网络请求中的 DSCP 字段，取值范围为0到63。默认不设置。 |

### 典型配置

```json
{
    "default_access_key_id": "",
    "default_access_key": "",
    "cpu_usage_limit" : 0.4,
    "mem_usage_limit" : 384
}
```

```json
{
    "ebpf": {
        "receive_event_chan_cap": 4096,
        "admin_config": {
            "debug_mode": false,
            "log_level": "warn"
        }
    }
}
```

在需要自定义网卡过滤时，可在顶层增加 `ignored_interfaces`（留空表示清空默认列表，请谨慎评估是否会导致误选 IP）：

```json
{
    "cpu_usage_limit": 0.4,
    "mem_usage_limit": 384,
    "ignored_interfaces": "kube-ipvs0,nodelocaldns,docker0,cni0"
}
```

### Kubernetes 部署中的资源阈值

- **让进程内熔断阈值跟随容器配额**。设置 `resource_limit_from_cgroup=true`。LoongCollector 启动时分别读取 CPU 和内存配额，读到有限配额就覆盖该项手工阈值，熔断保护继续生效。例如，若只读到 512 MiB 的有限内存配额，即使手工设置了 `mem_usage_limit=1024`，实际内存阈值也是 512 MiB，CPU 阈值沿用原配置。
- **主要依赖容器配额，减少进程内熔断触发**。保持 `resource_limit_from_cgroup=false`（默认值），将手工阈值设得高于容器配额。例如，容器配额为 1 核、512 MiB 时，可设置 `cpu_usage_limit=2`、`mem_usage_limit=1024`。若已启用 `resource_auto_scale`，CPU 软熔断使用 `scaled_cpu_usage_limit`，也需相应调高。

## 环境变量

### 与 `ilogtail_config.json` 对应规则

部分顶层配置项可通过环境变量覆盖，命名规则为：带 `LOONG_` 前缀且后半段为配置键的大写形式，启动时会映射回同名 gflag（与 JSON 键一致）。下面是一个具体的例子。

| 参数 | 类型 | 说明 |
| ----------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ignored_interfaces` | String | 与 JSON / gflag 中 `ignored_interfaces` 含义相同，逗号分隔接口名。 |
| `LOONG_IGNORED_INTERFACES` | String | 与 `ignored_interfaces` 等价；去掉前缀 `LOONG_` 并转小写后对应 gflag `ignored_interfaces`。 |

### containerd runtime相关环境变量配置

| 参数                      | 类型     | 说明                                                                                                         |
| ----------------------- |--------|------------------------------------------------------------------------------------------------------------|
| `CONTAINERD_SOCK_PATH`       | String | 自定义containerd sock路径，非必选。默认为/run/containerd/containerd.sock。自定义取值可以通过查看/etc/containerd/config.toml grpc.address字段获取。 |
| `CONTAINERD_STATE_DIR` | String | 自定义containerd 数据目录，非必选。自定义取值可以通过查看/etc/containerd/config.toml state字段获取。                                             |
| `LOGTAIL_LOG_LEVEL` | String |  用于控制主进程（日志路径中可能仍包含历史分段名 `ilogtail`）与 Golang 插件的日志等级，支持 trace、debug、info、warning、error、fatal 等通用等级。|

未列入上表的实例级键仍可能通过配置合并、`ParseJsonToFlags` 映射到 gflags 或由专用加载逻辑解析，完整列表与语义以源码为准，可查阅 [AppConfig.cpp](https://github.com/alibaba/loongcollector/blob/main/core/app_config/AppConfig.cpp) 中的 `LoadResourceConf`、`LoadOtherConf`、`ParseJsonToFlags` 及各处的 `DEFINE_FLAG` 定义。
