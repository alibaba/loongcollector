# Prometheus 抓取（原生插件）

## 简介

`input_prometheus` 插件按 `ScrapeConfig` 配置抓取 Prometheus 指标并输出到 `raw_event`中。默认使用 `ProcessorPromParseMetricNative` 和 `ProcessorPromRelabelMetricNative` 两个 `Processor` 进行指标解析和处理。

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

|  参数  |  类型  |  必填  |  默认值  |  说明  |
| --- | --- | --- | --- | --- |
| Type | string | 是 | / | 固定为 `input_prometheus` |
| ScrapeConfig | object | 是 | / | 与 Prometheus 官方 `scrape_config` 结构兼容，详见下表。 |

### ScrapeConfig 参数

ScrapeConfig 兼容绝大部分 [Prometheus 官方配置中的 `scrape_config`](https://prometheus.io/docs/prometheus/latest/configuration/configuration/) ，下表是已兼容的配置项目。

|  参数  |  类型  |  必填  |  默认值  |  说明  |
| --- | --- | --- | --- | --- |
| job_name | string | 是 | / | 作业名称，用于标识该采集任务。 |
| scrape_interval | string | 否 | 60s | 抓取间隔，支持格式如 `15s`、`1m` 等。 |
| scrape_timeout | string | 否 | 10s | 抓取超时时间，必须小于 `scrape_interval`。 |
| metrics_path | string | 否 | /metrics | 指标端点路径。 |
| honor_labels| bool | 否 | false | 是否保留目标暴露的标签，当与采集器标签冲突时。 |
| honor_timestamps| bool | 否 | true | 是否保留指标中的时间戳。 |
| scheme | string | 否 | http | 抓取协议，可选 `http` 或 `https`。 |
| params | object | 否 | / | URL 查询参数 |
| static_configs | array | 否 | / | 静态目标配置列表，详见下表。 |
| relabel_configs | array | 否 | / | 目标重标签配置列表，用于在抓取前修改目标标签。 |
| metric_relabel_configs | array | 否 | / | 指标重标签配置列表，用于在抓取后修改指标标签。 |
| scrape_protocols | array | 否 | / | 支持的抓取协议列表，可选值：`PrometheusText0.0.4`、`PrometheusProto`、`OpenMetricsText0.0.1`、`OpenMetricsText1.0.0`。默认包含所有协议。 |
| external_labels | object | 否 | / | 外部标签，会添加到所有抓取的指标中，格式为键值对。 |
| host_only_mode | bool | 否 | false | 是否启用主机模式，启用后会禁用向 Operator 的服务发现。 |
| basic_auth | object | 否 | / | BasicAuth 授权配置，详见下表。|
| authorization | object | 否 | / | HTTP 授权配置，详见下表。与 `basic_auth` 不能同时使用。 |
| follow_redirects | bool | 否 | true | 是否跟随 HTTP 重定向。 |
| tls_config | object | 否 | / | TLS 配置对象，详见下表。 |

### static_configs 参数

|  参数  |  类型  |  必填  |  默认值  |  说明  |
| --- | --- | --- | --- | --- |
| targets | array | 是 | / | 目标地址列表，格式为 `["host1:port1", "host2:port2"]`。 |
| labels | object | 否 | / | 附加到该配置下所有目标的标签，格式为键值对。 |

### basic_auth 参数

|  参数  |  类型  |  必填  |  默认值  |  说明  |
| --- | --- | --- | --- | --- |
| username | string | 条件必填 | / | 用户名。`username` 和 `username_file` 二选一。 |
| username_file | string | 条件必填 | / | 存储用户名的文件路径。`username` 和 `username_file` 二选一。 |
| password | string | 条件必填 | / | 密码。`password` 和 `password_file` 二选一。 |
| password_file | string | 条件必填 | / | 存储密码的文件路径。`password` 和 `password_file` 二选一。 |

### authorization 参数

|  参数  |  类型  |  必填  |  默认值  |  说明  |
| --- | --- | --- | --- | --- |
| type | string | 否 | Bearer | 授权类型，如 `Bearer`。 |
| credentials | string | 条件必填 | / | 授权凭证。`credentials` 和 `credentials_file` 二选一。 |
| credentials_file | string | 条件必填 | / | 存储授权凭证的文件路径。`credentials` 和 `credentials_file` 二选一。 |

### tls_config 参数

|  参数  |  类型  |  必填  |  默认值  |  说明  |
| --- | --- | --- | --- | --- |
| ca_file | string | 否 | / | CA 证书文件路径。 |
| cert_file | string | 否 | / | 客户端证书文件路径。 |
| key_file | string | 否 | / | 客户端私钥文件路径。 |
| server_name | string | 否 | / | TLS 服务器名称，用于 SNI。 |
| insecure_skip_verify | bool | 否 | false | 是否跳过 TLS 证书验证（不推荐在生产环境使用）。 |

## 注意事项

1. **必填项**：`job_name` 为必填项，其他配置项可根据需要选填。

2. **本地采集模式**：`host_only_mode` 默认为 `false`，会以 Operator 模式运行，通过 Operator 服务发现，接受分配的采集目标。禁用 Operator 模式需要设置为 `true`，且填写 `static_configs`。

3. **本地采集模式可用 labels 列表**：

    1. __host_hostname：当前主机名称
    2. __host_ip：当前主机网络 IP
    3. __ecs_meta_instance_id：ECS 实例 ID（仅在阿里云 ECS 环境中可用）
    4. __ecs_meta_region_id：ECS 地域 ID（仅在阿里云 ECS 环境中可用）
    5. __ecs_meta_zone_id：ECS 可用区 ID（仅在阿里云 ECS 环境中可用）
    6. __ecs_meta_user_id：ECS 用户 ID，即账号 ID（仅在阿里云 ECS 环境中可用）
    7. __ecs_meta_vpc_id：ECS VPC ID（仅在阿里云 ECS 环境中可用）
    8. __ecs_meta_vswitch_id：ECS 虚拟交换机 ID（仅在阿里云 ECS 环境中可用）

4. **Unix Domain Socket 采集**：与 Prometheus 3.15 一致，支持通过目标标签 `__unix_socket__`（可在 `static_configs.labels` 中设置，或通过 `relabel_configs` 生成）指定 Unix Domain Socket 路径。设置后抓取请求会连接该 Socket，而非 `__address__` 对应的 TCP 地址：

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

采集本地 Node Exporter 的指标。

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
    Aliuid": "your uid"
    Endpoint": "cn-beijing.log.aliyuncs.com"
    Project": "your project"
    Logstore": "your logstore"
    Region": "cn-beijing"
    TelemetryType": "metrics"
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
```
