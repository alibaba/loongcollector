# Go profiling

## Overview

`service_go_profile` fetches profiles from Go applications' pprof endpoints and emits call stacks as log events. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/input/goprofile/manager.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Recommended version

* Use iLogtail v1.7.1 or later.

## Configuration parameters

### Global settings

| Parameter | Type and default | Description |
| --- | --- | --- |
| Type | string, required | Set to `service_go_profile`. |
| Mode | string, required | Target discovery mode. Supports `host` and `kubernetes`. See the container discovery limitations below. |
| Config | object, required | Mode-specific settings. |
| Interval | int32, `10` | Scrape interval in seconds. |
| Timeout | int32, `15` | Scrape timeout in seconds. |
| BodyLimitSize | int32, `10240` | Maximum response body size in KB. |
| EnabledProfiles | []string, `["cpu", "mem", "goroutines", "mutex", "block"]` | Profile types to collect. |
| Labels | map[string]string, `{}` | Labels to add to every target. |

### Host mode settings

Set the `service` label in `InstanceLabels` for each address. The [static discovery logic](https://github.com/alibaba/loongcollector/blob/main/plugins/input/goprofile/discovery_static.go) reads and removes the global `Labels.service` first. With multiple addresses, setting only the global label can leave later targets without a service name.

* Settings

| Parameter | Type and default | Description |
|-----------|--------------------|-------------------|
| Addresses | []Address, required, no default | List of application addresses to scrape. |

* Address settings

| Parameter | Type and default | Description |
|----------------|------------------------|--------------|
| Host | string, required, no default | Instance host |
| Port | int32, required, no default | Instance port |
| InstanceLabels | map[string]string, `{}` | Labels for this address. Include `service`. |

### Kubernetes mode settings

[Automatic discovery](https://github.com/alibaba/loongcollector/blob/main/plugins/input/goprofile/discovery_kubernetes.go) reads `ILOGTAIL_PROFILE_PORT` from the target container and combines it with the container IP to form a scrape address. [Container discovery](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/containercenter/container_center.go) filters out some environment variables, including names starting with `KUBERNETES_`, ending in `PORT` or containing `_SERVICE_PORT`. The port can therefore be unavailable even when pod labels match. In this version, use `host` mode with a fixed address the collector can reach.

The following options under `Config` apply only to container filtering and label mapping. Different filters must all match. Within a map, any one matching entry suffices. Exclusions take precedence. Names use regular expressions. Label and environment variable keys are matched by name. An empty value checks for the key's presence, a value starting with `^` is a regular expression and any other value must match literally.

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| K8sNamespaceRegex | string | No | Match the namespace name. |
| K8sPodRegex | string | No | Match the Pod name. |
| K8sContainerRegex | string | No | Match the Kubernetes container name. |
| IncludeK8sLabel | map[string]string | No | Include containers with matching Pod labels. |
| ExcludeK8sLabel | map[string]string | No | Exclude containers with matching Pod labels. |
| IncludeEnv | map[string]string | No | Include containers with matching environment variables. |
| ExcludeEnv | map[string]string | No | Exclude containers with matching environment variables. |
| IncludeContainerLabel | map[string]string | No | Include containers with matching container labels. |
| ExcludeContainerLabel | map[string]string | No | Exclude containers with matching container labels. |
| ExternalK8sLabelTag | map[string]string | No | Map pod labels to output tag names, for example `app: k8s_label_app`. |
| ExternalEnvTag | map[string]string | No | Map container environment variables to output tag names, for example `LC_STAGE: stage`. Do not map credentials. |

## Examples

Enable pprof in the target application and ensure the collector can reach its port. Restrict access to the diagnostic endpoint and keep it off the public internet. The host example assumes that the application and collector share a network namespace.

### Collect profiles in host mode

* Sample configuration

```yaml
enable: true
inputs:
  - Type: service_go_profile
    Mode: host
    Labels:
      environment: test
    Config:
      Addresses:
        - Host: "127.0.0.1"
          Port: 18689
          InstanceLabels:
            service: example-go
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Sample output. Actual values depend on the application workload.

```json
{"language":"go","type":"profile_mem","dataType":"CallStack","units":"bytes","valueTypes":"inuse_space","val":"1615794.00"}
```

### Collect profiles from a Kubernetes application

Provide an internal address the collector can reach. This example assumes that the `example-go` Service in the `demo` namespace points to a single test instance and exposes pprof on port 18689. Check cluster DNS, network policies and the listen address. For per-instance sampling, assign each target a separate stable address so requests for one target do not alternate among pods.

* Sample configuration

```yaml
enable: true
inputs:
  - Type: service_go_profile
    Mode: host
    Config:
      Addresses:
        - Host: example-go.demo.svc
          Port: 18689
          InstanceLabels:
            service: example-go
            namespace: demo
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Verification

Verify that the application receives requests at the expected paths under `/debug/pprof/`, then check the call stacks and labels in the output. If no requests arrive, test name resolution and port connectivity from the collector's network.
