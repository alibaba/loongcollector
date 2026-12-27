# Prometheus scraping (native plugin)

## Overview

`input_prometheus` scrapes Prometheus metrics according to `ScrapeConfig`. The built-in `ProcessorPromParseMetricNative` parses the response, and `ProcessorPromRelabelMetricNative` handles labels. Downstream plugins receive metric events.

See the [InputPrometheus.cpp source code](https://github.com/alibaba/loongcollector/blob/main/core/plugin/input/InputPrometheus.cpp).

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| — | ✓ | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.2.6 or later.

## Configuration parameters

### Plugin parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| Type | string | Yes | / | Set to `input_prometheus`. |
| ScrapeConfig | object | Yes | / | Scrape job configuration. See the supported fields and differences below. |

### ScrapeConfig parameters

`ScrapeConfig` supports a subset of the fields in [Prometheus `scrape_config`](https://prometheus.io/docs/prometheus/latest/configuration/configuration/) and adds local collection options. See the [current implementation](https://github.com/alibaba/loongcollector/blob/main/core/prometheus/schedulers/ScrapeConfig.cpp).

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| job_name | string | Yes | / | Nonempty job name. Use distinct names within one process. Registering the same job name again [replaces the existing scheduled job](https://github.com/alibaba/loongcollector/blob/main/core/prometheus/PrometheusInputRunner.cpp). |
| scrape_interval | string | No | 60s | Scrape interval. Use a positive integer in seconds or minutes, such as `15s` or `1m`. |
| scrape_timeout | string | No | 10s | Timeout in positive whole seconds or minutes. Use a value shorter than `scrape_interval`. |
| metrics_path | string | No | /metrics | Metrics endpoint path. |
| honor_labels | bool | No | false | Keep the original sample value on label conflicts. By default, the collector uses the configured value and moves the original value to a label prefixed with `exported_`. |
| honor_timestamps | bool | No | true | Preserve timestamps supplied by the target. |
| scheme | string | No | http | Scrape scheme, either `http` or `https`. |
| params | object | No | / | URL query parameters. Each value must be an array of strings, such as `module: ["http_2xx"]`. Scalar values are skipped. Only the first array entry for each key is used to construct the `__param_` label. URL-encode special characters in advance. |
| static_configs | array | Conditional | / | Required in local mode. Provide at least one valid target. |
| relabel_configs | array | No | / | Target relabeling rules applied before scraping. |
| metric_relabel_configs | array | No | / | Metric relabeling rules applied after scraping. |
| scrape_protocols | []string | No | See description | Supports `PrometheusText0.0.4`, `OpenMetricsText0.0.1`, and `OpenMetricsText1.0.0`. Unknown protocols and duplicate names are ignored. A non-string array entry causes initialization to fail. All three protocols are used if the list is omitted or no valid entries remain. |
| external_labels | object | No | / | External labels appended after relabeling. Use string key-value pairs. Empty values are skipped. |
| host_only_mode | bool | No | false | Use static targets locally and skip Operator service discovery. |
| basic_auth | object | No | / | HTTP Basic authentication settings. See below. |
| authorization | object | No | / | HTTP authorization settings. See below. Mutually exclusive with `basic_auth`. |
| follow_redirects | bool | No | true | Follow HTTP redirects. |
| tls_config | object | No | / | TLS settings. See below. |
| max_scrape_size | string | No | Unset | Accepts a positive size such as `10MiB`. The current scraper does not truncate responses at this value. |
| sample_limit | uint64 | No | 0 | A positive value is reported as the `scrape_samples_limit` metric. It does not limit the number of samples kept per scrape. |
| series_limit | uint64 | No | 0 | The configuration parser reads this value, but the current scraper does not enforce a time series limit. |

Control response size at the target and filter samples with relabeling rules. These three fields cannot enforce resource limits. The `enable_compression` setting also has no effect on compression in the current implementation.

Both `relabel_configs` and `metric_relabel_configs` apply their rules in list order. Each rule supports the following [relabeling parameters](https://github.com/alibaba/loongcollector/blob/main/core/prometheus/labels/Relabel.cpp).

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| action | string | Yes | / | Use lowercase names. Supported actions are `replace`, `keep`, `drop`, `keepequal`, `dropequal`, `lowercase`, `uppercase`, `hashmod`, `labelmap`, `labelkeep`, `labeldrop`, and `dropmetric`. |
| source_labels | string[] | No | Empty | Read and concatenate label values in list order. Use `[__name__]` to filter by metric name. |
| separator | string | No | `;` | Separator for concatenated label values. |
| regex | string | No | `(.*)` | Uses Boost.Regex. The `keep` and `drop` actions match the entire concatenated value. The `labelkeep` and `labeldrop` actions match label names. |
| target_label | string | Conditional | / | Label to write or compare. Applies to `replace`, case conversion, `hashmod`, `keepequal`, and `dropequal`. |
| replacement | string | No | `$1` | Replacement template for `replace` and `labelmap`. If `replace` produces an empty value, the target label is deleted. |
| modulus | uint64 | Conditional | / | Provide a positive integer for `hashmod`. |
| match_list | string[] | Conditional | / | For the `dropmetric` action in `metric_relabel_configs`, list the exact metric names to drop. This action automatically appends `__name__`, so omit `source_labels`. |

### static_configs parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| targets | array | Yes | / | List of target addresses in the form `["host1:port1", "host2:port2"]`. |
| labels | object | No | / | Key-value pairs to add as labels to all targets in this entry. |

### basic_auth parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| username | string | Conditional | / | User name. Specify exactly one of `username` and `username_file`. |
| username_file | string | Conditional | / | Path to the file containing the user name. Specify exactly one of `username` and `username_file`. |
| password | string | Conditional | / | Password. Specify exactly one of `password` and `password_file`. |
| password_file | string | Conditional | / | Path to the password file. Specify exactly one of `password` and `password_file`. |

### authorization parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| type | string | No | Bearer | Authorization scheme, such as `Bearer`. |
| credentials | string | Conditional | / | Credentials. Specify exactly one of `credentials` and `credentials_file`. |
| credentials_file | string | Conditional | / | Path to the credentials file. Specify exactly one of `credentials` and `credentials_file`. |

### tls_config parameters

| Parameter | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| ca_file | string | No | / | Path to the CA certificate file. |
| cert_file | string | No | / | Path to the client certificate file. |
| key_file | string | No | / | Path to the client private key file. |
| server_name | string | No | / | Set the HTTP `Host` header. This setting cannot specify TLS SNI or enable hostname verification. |
| insecure_skip_verify | bool | No | true | Skip verification of the server certificate chain. For HTTPS, set this explicitly to `false` and configure a trusted CA. |

**HTTPS verification.** With `insecure_skip_verify: false`, the [current request implementation](https://github.com/alibaba/loongcollector/blob/main/core/common/http/Curl.cpp) checks the certificate chain. [Hostname verification](https://curl.se/libcurl/c/CURLOPT_SSL_VERIFYHOST.html) remains disabled. Scrape only over trusted connections. If you require strict identity verification, use a controlled proxy that verifies both the certificate chain and the hostname. Secure the connection between the collector and the proxy as well.

## Notes

1. **Required fields.** Set `job_name` inside `ScrapeConfig`, then supply the fields required for your operating mode and authentication method.

2. **Local collection.** By default, `host_only_mode` is `false`. The collector uses Operator service discovery and accepts assigned targets. For local collection, set this option to `true` and provide `static_configs`.

3. **Internal labels in local mode.** Use these labels in `relabel_configs`. To retain them in the output, first map them to names without the `__` prefix.

    1. `__host_hostname` is the host name.
    2. `__host_ip` is the host IP address.
    3. `__ecs_meta_instance_id` is the ECS instance ID (Alibaba Cloud ECS only).
    4. `__ecs_meta_region_id` is the ECS region ID (Alibaba Cloud ECS only).
    5. `__ecs_meta_zone_id` is the ECS zone ID (Alibaba Cloud ECS only).
    6. `__ecs_meta_user_id` is the ECS user ID, also known as the account ID (Alibaba Cloud ECS only).
    7. `__ecs_meta_vpc_id` is the ECS VPC ID (Alibaba Cloud ECS only).
    8. `__ecs_meta_vswitch_id` is the ECS vSwitch ID (Alibaba Cloud ECS only).

4. **Scraping over a Unix domain socket.** Specify the socket path in the `__unix_socket__` target label. Set it under `static_configs.labels` or generate it with `relabel_configs`. Requests connect to that socket in place of the TCP endpoint identified by `__address__`.

    1. `__address__` is still required to construct the request URL, `Host` header, and default `instance` label. Use a meaningful address such as `localhost:9100`.
    2. Set `__scheme__` (or `scheme`) to `http` (default) or `https` for the socket connection. TLS settings apply to `https` as usual.
    3. Like other labels prefixed with `__`, `__unix_socket__` is removed from the final metric labels.
    4. The collector process needs permission to access the socket file. As in the Go runtime used by Prometheus, a leading `@` (for example, `@exporter`) denotes an abstract socket address on Linux and Windows. Other platforms treat the value as a regular file path. Abstract sockets on Windows depend on OS support. An invalid path or a libcurl build without Unix socket support causes the scrape to fail without falling back to TCP.

5. **When `metric_relabel_configs` clears `__name__`.** If a rule sets a sample's `__name__` to an empty value (for example, an empty `replacement` with `target_label` set to `__name__`), LoongCollector drops only that sample. It still reports other samples from the same scrape and leaves `up` unchanged. Prometheus fails the entire scrape and reports `up=0` if the sample still has other labels. LoongCollector streams scrape results and cannot roll back data it has already sent.

    ```yaml
    metric_relabel_configs:
      - source_labels: [__name__]
        regex: 'debug_.*'
        target_label: __name__
        replacement: ''
        action: replace
    ```

    In LoongCollector, this rule drops only samples whose names start with `debug_`. Use `action: drop` to achieve the same effect in Prometheus.

6. **Both `labelkeep` and `labeldrop` in `metric_relabel_configs` preserve the current metric name.** For example, `labelkeep` with `regex: 'job|instance'` keeps the metric name and those two labels. Using `labeldrop` with `regex: '__.*'` removes other labels starting with `__`. If an earlier rule renamed the metric, subsequent rules using `source_labels: [__name__]` read the new name. Prometheus also applies both filters to `__name__`, so the corresponding `labelkeep` rule needs `'__name__|job|instance'` to preserve the metric name.

## Examples

### Basic configuration

Scrape a local Node Exporter and send the metrics to an SLS Metricstore. Verify access to `http://127.0.0.1:9100/metrics`, configure [SLS write credentials](../../flusher/native/flusher-sls.md), and replace the region, endpoint, project, and Metricstore names. To test locally, replace `flushers` with the `flusher_file` configuration from the next example.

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

### Scrape over a Unix domain socket

Collect metrics from an exporter listening on `/var/run/exporter/metrics.sock`.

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
