# Prometheus 抓取（原生插件）

## 简介

`input_prometheus` 按 `ScrapeConfig` 抓取 Prometheus 指标。内置的 `ProcessorPromParseMetricNative` 解析抓取结果，`ProcessorPromRelabelMetricNative` 处理标签，后续插件接收指标事件。

源代码：[InputPrometheus.cpp](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputPrometheus.cpp)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.2.6 及以上

## 配置参数

### 插件级参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 固定为 `input_prometheus` |
| ScrapeConfig | object | 是 | / | 抓取作业配置。支持的字段及差异见下表。 |

### ScrapeConfig 参数

`ScrapeConfig` 支持 [Prometheus 官方配置中的 `scrape_config`](https://prometheus.io/docs/prometheus/latest/configuration/configuration/) 的部分字段，并提供本地采集选项。以[当前实现](https://github.com/alibaba/loongcollector/blob/main/core/prometheus/schedulers/ScrapeConfig.cpp)为准。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| job_name | string | 是 | / | 非空作业名。同一进程内请使用不同名称，注册同名作业会[替换原有调度任务](https://github.com/alibaba/loongcollector/blob/main/core/prometheus/PrometheusInputRunner.cpp)。 |
| scrape_interval | string | 否 | 60s | 抓取间隔，仅支持正整数秒或分钟，如 `15s`、`1m`。 |
| scrape_timeout | string | 否 | 10s | 超时时间，同样使用正整数秒或分钟，建议短于 `scrape_interval`。 |
| metrics_path | string | 否 | /metrics | 指标端点路径。 |
| honor_labels | bool | 否 | false | 标签冲突时是否保留样本原值。默认使用采集器配置的值，把原值移到带 `exported_` 前缀的标签。 |
| honor_timestamps | bool | 否 | true | 是否保留指标中的时间戳。 |
| scheme | string | 否 | http | 抓取协议，可选 `http` 或 `https`。 |
| params | object | 否 | / | URL 查询参数。每个值必须是字符串数组，例如 `module: ["http_2xx"]`。标量值会被跳过。每个键只取数组首项构建 `__param_` 标签，请预先对特殊字符做 URL 编码。 |
| static_configs | array | 条件必填 | / | 本地模式下必填，至少提供一个有效目标。 |
| relabel_configs | array | 否 | / | 目标重标签配置列表，用于在抓取前修改目标标签。 |
| metric_relabel_configs | array | 否 | / | 指标重标签配置列表，用于在抓取后修改指标标签。 |
| scrape_protocols | []string | 否 | 见说明 | 支持 `PrometheusText0.0.4`、`OpenMetricsText0.0.1` 和 `OpenMetricsText1.0.0`。未知协议和重复名称会被忽略。数组包含非字符串时初始化失败。未配置或过滤后无有效项时使用这三种协议。 |
| external_labels | object | 否 | / | 重标签处理后追加的外部标签。使用字符串键值对，空值会被跳过。 |
| host_only_mode | bool | 否 | false | 本地模式使用静态目标，跳过 Operator 服务发现。 |
| basic_auth | object | 否 | / | HTTP 基本认证配置，详见下表。 |
| authorization | object | 否 | / | HTTP 授权配置，详见下表。与 `basic_auth` 不能同时使用。 |
| follow_redirects | bool | 否 | true | 是否跟随 HTTP 重定向。 |
| tls_config | object | 否 | / | TLS 配置对象，详见下表。 |
| max_scrape_size | string | 否 | 未设置 | 可解析如 `10MiB` 的正数容量，当前抓取流程不按此值截断响应。 |
| sample_limit | uint64 | 否 | 0 | 正数会作为 `scrape_samples_limit` 指标值上报，不会据此限制本次抓取保留的样本数。 |
| series_limit | uint64 | 否 | 0 | 配置解析器读取此值，当前抓取流程不按此值限制时间序列数。 |

请在目标端控制响应大小，用重标签规则筛选样本。以上三个字段不能用作资源上限。`enable_compression` 当前也不控制压缩开关。

`relabel_configs` 和 `metric_relabel_configs` 都按列表顺序执行。每项支持以下[重标签参数](https://github.com/alibaba/loongcollector/blob/main/core/prometheus/labels/Relabel.cpp)。

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| action | string | 是 | / | 使用小写。支持 `replace`、`keep`、`drop`、`keepequal`、`dropequal`、`lowercase`、`uppercase`、`hashmod`、`labelmap`、`labelkeep`、`labeldrop`、`dropmetric`。 |
| source_labels | string[] | 否 | 空 | 按列表顺序读取并拼接标签值。筛选指标名可用 `[__name__]`。 |
| separator | string | 否 | `;` | 拼接标签值的分隔符。 |
| regex | string | 否 | `(.*)` | 使用 Boost.Regex。`keep` 和 `drop` 匹配整个拼接值，`labelkeep` 和 `labeldrop` 匹配标签名。 |
| target_label | string | 条件必填 | / | 指定写入或比较的标签。适用于 `replace`、大小写转换、`hashmod`、`keepequal` 和 `dropequal`。 |
| replacement | string | 否 | `$1` | `replace` 和 `labelmap` 的替换模板。`replace` 结果为空时删除目标标签。 |
| modulus | uint64 | 条件必填 | / | 使用 `hashmod` 时必须提供正整数。 |
| match_list | string[] | 条件必填 | / | `metric_relabel_configs` 使用 `dropmetric` 时填写要精确丢弃的指标名列表。该动作会自动追加 `__name__`，请省略 `source_labels`。 |

### static_configs 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| targets | array | 是 | / | 目标地址列表，格式为 `["host1:port1", "host2:port2"]`。 |
| labels | object | 否 | / | 附加到该配置下所有目标的标签，格式为键值对。 |

### basic_auth 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| username | string | 条件必填 | / | 用户名。`username` 和 `username_file` 二选一。 |
| username_file | string | 条件必填 | / | 存储用户名的文件路径。`username` 和 `username_file` 二选一。 |
| password | string | 条件必填 | / | 密码。`password` 和 `password_file` 二选一。 |
| password_file | string | 条件必填 | / | 存储密码的文件路径。`password` 和 `password_file` 二选一。 |

### authorization 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| type | string | 否 | Bearer | 授权类型，如 `Bearer`。 |
| credentials | string | 条件必填 | / | 授权凭证。`credentials` 和 `credentials_file` 二选一。 |
| credentials_file | string | 条件必填 | / | 存储授权凭证的文件路径。`credentials` 和 `credentials_file` 二选一。 |

### tls_config 参数

| 参数 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| ca_file | string | 否 | / | CA 证书文件路径。 |
| cert_file | string | 否 | / | 客户端证书文件路径。 |
| key_file | string | 否 | / | 客户端私钥文件路径。 |
| server_name | string | 否 | / | 设置 HTTP 请求的 `Host` 头，不能用于指定 TLS SNI 或开启主机名校验。 |
| insecure_skip_verify | bool | 否 | true | 是否跳过服务端证书链校验。使用 HTTPS 时请显式设置为 `false` 并配置可信 CA。 |

**HTTPS 校验范围**：当前[请求实现](https://github.com/alibaba/loongcollector/blob/main/core/common/http/Curl.cpp)在设置 `insecure_skip_verify: false` 时会校验证书链，但仍未启用[主机名校验](https://curl.se/libcurl/c/CURLOPT_SSL_VERIFYHOST.html)。请仅在可信链路上抓取。若要求严格验证目标身份，请使用能同时校验证书链和主机名的受控代理，确保采集器到代理的连接也受保护。

## 注意事项

1. **必填项**。在 `ScrapeConfig` 内设置 `job_name`，再按运行模式和认证方式补齐对应字段。

2. **本地采集模式**：`host_only_mode` 默认为 `false`，会以 Operator 模式运行，通过 Operator 服务发现，接受分配的采集目标。禁用 Operator 模式需要设置为 `true`，且填写 `static_configs`。

3. **本地模式的内部标签**。这些标签可用于 `relabel_configs`。如需在输出中保留，请先映射到不以 `__` 开头的标签名。

    1. `__host_hostname` 表示当前主机名称。
    2. `__host_ip` 表示当前主机的 IP 地址。
    3. `__ecs_meta_instance_id` 表示 ECS 实例 ID（仅在阿里云 ECS 环境中可用）。
    4. `__ecs_meta_region_id` 表示 ECS 地域 ID（仅在阿里云 ECS 环境中可用）。
    5. `__ecs_meta_zone_id` 表示 ECS 可用区 ID（仅在阿里云 ECS 环境中可用）。
    6. `__ecs_meta_user_id` 表示 ECS 用户 ID，即账号 ID（仅在阿里云 ECS 环境中可用）。
    7. `__ecs_meta_vpc_id` 表示 ECS VPC ID（仅在阿里云 ECS 环境中可用）。
    8. `__ecs_meta_vswitch_id` 表示 ECS 虚拟交换机 ID（仅在阿里云 ECS 环境中可用）。

4. **Unix Domain Socket 采集**：支持通过目标标签 `__unix_socket__`（可在 `static_configs.labels` 中设置，或通过 `relabel_configs` 生成）指定 Unix Domain Socket 路径。设置后抓取请求会连接该 Socket，而非 `__address__` 对应的 TCP 地址：

    1. `__address__` 仍为必填，并照常用于构造请求 URL、`Host` 请求头以及默认的 `instance` 标签，可填写任意有意义的名称，如 `localhost:9100`。
    2. 通过 `__scheme__`（或 `scheme`）指定 Socket 上使用的协议，可选 `http`（默认）或 `https`；`https` 时 TLS 配置照常生效。
    3. 与其他 `__` 前缀标签相同，`__unix_socket__` 不会出现在最终指标标签中。
    4. 采集器进程需要具备该 Socket 文件的访问权限。与 Prometheus（Go 运行时）一致，在 Linux 和 Windows 上以 `@` 开头的值（如 `@exporter`）表示抽象 Socket 地址，其他平台按普通文件路径处理；Windows 能否连接抽象地址取决于系统支持。路径无效或 libcurl 不支持 Unix Socket 时抓取会失败，不会回退到 TCP。

5. **`metric_relabel_configs` 清空 `__name__`**：如果规则把某条样本的 `__name__` 改为空值（例如 `replacement` 为空、`target_label` 为 `__name__`），LoongCollector 只丢弃这一条样本，同一次抓取的其他样本照常上报，`up` 不受影响。这与 Prometheus 不同：Prometheus 在样本仍有其他标签时会让整次抓取失败并报告 `up=0`。原因是 LoongCollector 流式处理抓取结果，已发送的部分无法回滚。

    ```yaml
    metric_relabel_configs:
      - source_labels: [__name__]
        regex: 'debug_.*'
        target_label: __name__
        replacement: ''
        action: replace
    ```

    以上配置在 LoongCollector 中只丢弃 `debug_` 开头的样本；如需在 Prometheus 中达到同样效果，请改用 `action: drop`。

6. **`metric_relabel_configs` 中的 `labelkeep` 和 `labeldrop` 都会保留当前指标名。** 例如，`labelkeep` 使用 `regex: 'job|instance'` 会保留指标名和这两个标签。`labeldrop` 使用 `regex: '__.*'` 会删除其他以 `__` 开头的标签。如果前面的规则已经重命名指标，后续规则通过 `source_labels: [__name__]` 读到的是新名称。原生 Prometheus 对 `__name__` 也应用这两种过滤规则，因此使用上述 `labelkeep` 配置时需将正则写为 `'__name__|job|instance'` 才能保留指标名。

## 样例

### 基础配置

采集本地 Node Exporter 的指标，发送到 SLS 时序库。请先确认 `http://127.0.0.1:9100/metrics` 可访问，配置 [SLS 写入凭证](../../flusher/native/flusher-sls.md)，并替换地域、端点、项目和时序库名。本地验证可将 `flushers` 换成下一例中的 `flusher_file`。

```yaml
enable: true
inputs:
  - Type: input_prometheus
    ScrapeConfig:
      job_name: node
      host_only_mode: true
      scrape_interval: 15s
      scrape_timeout: 10s
      static_configs:
        - targets: ["127.0.0.1:9100"]
          labels:
            env: production
            region: cn-beijing
flushers:
  - Type: flusher_sls
    Endpoint: cn-beijing.log.aliyuncs.com
    Project: example-project
    Logstore: example-metrics
    Region: cn-beijing
    TelemetryType: metrics
```

### 通过 Unix Domain Socket 采集

采集监听在 `/var/run/exporter/metrics.sock` 上的 Exporter 指标。

```yaml
enable: true
inputs:
  - Type: input_prometheus
    ScrapeConfig:
      job_name: uds-exporter
      host_only_mode: true
      scrape_interval: 15s
      scrape_timeout: 10s
      static_configs:
        - targets: ["localhost:9100"]
          labels:
            __unix_socket__: /var/run/exporter/metrics.sock
flushers:
  - Type: flusher_file
    FilePath: ./uds_metrics.log
```
