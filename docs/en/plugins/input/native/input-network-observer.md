# input_network_observer plugin

## Overview

`input_network_observer` uses eBPF to observe Layer 4 connections and Layer 7 requests. Use an eBPF-capable Linux x86-64 test host and verify the kernel, driver, and permission requirements. The instance switch `enable_ebpf_network_observer` is on by default.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | ✓ | ✓ |

## Stability

[Dev](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.1.4 or later.

## Configuration parameters

| **Parameter** | **Type** | **Required** | **Default** | **Description** |
| --- | --- | --- | --- | --- |
| Type | string | Yes | None | Set to `input_network_observer`. |
| ProbeConfig | object | Yes | None | Observation settings, including the three required groups below and optional workload selectors. |
| ProbeConfig.L7Config | object | Yes | None | Layer 7 observation settings. |
| ProbeConfig.L7Config.Enable | bool | Yes | None | Enable Layer 7 protocol parsing. |
| ProbeConfig.L7Config.SampleRate | number | No | 0.01 | Base sampling rate for Layer 7 logs and spans, from 0 to 1. Slow or failed requests may also be sampled. |
| ProbeConfig.L7Config.EnableMetric | bool | No | false | Report metrics. |
| ProbeConfig.L7Config.EnableLog | bool | No | false | Report logs. |
| ProbeConfig.L7Config.EnableSpan | bool | No | false | Report spans. |
| ProbeConfig.L4Config | object | Yes | None | Layer 4 observation settings. |
| ProbeConfig.L4Config.Enable | bool | Yes | None | Enable Layer 4 connection monitoring. |
| ProbeConfig.ApmConfig | object | Yes | None | Application settings. |
| ProbeConfig.ApmConfig.AppName | string | Conditional | Empty | Application name. Provide a nonempty value when filtering by workload so the collector can associate matching containers with the application. |
| ProbeConfig.ApmConfig.AppId | string | No | Empty | Application ID. |
| ProbeConfig.ApmConfig.Workspace | string | No | Empty | Workspace. |
| ProbeConfig.ApmConfig.ServiceId | string | No | Empty | Service ID. |
| ProbeConfig.ApmConfig.Language | string | No | Empty | Application language. |
| ProbeConfig.WorkloadSelectors | Array of objects | No | Empty | Filter by Kubernetes workload. Omitting the setting or specifying an empty array registers a configuration that matches globally. |
| ProbeConfig.WorkloadSelectors[].Namespace | string | Yes | None | Namespace matched by each selector. |
| ProbeConfig.WorkloadSelectors[].WorkloadKind | string | Yes | None | Workload kind, such as `Deployment`, `DaemonSet`, or `StatefulSet`. |
| ProbeConfig.WorkloadSelectors[].WorkloadName | string | Yes | None | Workload name. |

**Collection scope.** The current HTTP parser also samples requests that take more than 500 ms or return a status code of 400 or higher. Logs or spans can appear even with `SampleRate: 0`. To disable the corresponding Layer 7 output, set `EnableLog: false` or `EnableSpan: false`. The `EnableMetric` setting controls metrics independently.

Events may contain HTTP paths, request and response bodies, or SQL statements. Limit collection to authorized workloads and check the samples and access permissions at the destination. Keep selectors in place when troubleshooting missing data in a shared environment.

## Examples

### Configure Layer 7, Layer 4, and application probes

* Input

This example selects the `test-workload` Deployment in the `default` namespace. Use synthetic traffic and perform the following checks before loading the configuration.

1. Run the collector in Kubernetes container mode on the node hosting the target application. Check that the eBPF probes are available.
2. Verify that a compatible Kubernetes metadata service is deployed. The default address is `loongcollector-singleton:8899`. Adjust it with the instance parameters `k8s_metadata_server_name` and `k8s_metadata_server_port`. The [Kubernetes quick start](../../../installation/start-with-k8s.md) alone does not create this service. With the [Kubernetes metadata plugin](../extended/service-kubernetesmeta-v2.md#environment-variables), you can map Service `port: 8899` to the default listener at `targetPort: 9000`. To select a Deployment, enable at least `Pod: true` and `ReplicaSet: true` in the metadata service and grant the corresponding read permissions. With only Pod collection enabled, the service cannot resolve the Deployment name through its ReplicaSet.
3. Check `k8smetadata enable status`, the service address, and the port in the collector logs. Verify that the service is reachable and maps container IDs to namespaces, workload kinds, and names. Metadata collection depends on `KUBERNETES_SERVICE_HOST`. Keep `disable_k8s_meta` turned off.
4. Replace the application identifiers and selectors below with values from your test environment. After the configuration takes effect, send several HTTP requests to the test application on that node.

* Collection configuration

```yaml
enable: true
inputs:
  - Type: input_network_observer
    ProbeConfig:
      L7Config:
        Enable: true
        SampleRate: 1.0
        EnableMetric: false
        EnableSpan: false
        EnableLog: true
      L4Config:
        Enable: true
      ApmConfig:
        AppName: test-app-name
        AppId: test-app-id
        Workspace: test-workspace
        ServiceId: test-service-id
      WorkloadSelectors:
        - WorkloadName: test-workload
          Namespace: default
          WorkloadKind: Deployment
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
    Tags: true
```

* Output

The example enables Layer 7 logs and sets the sampling rate to 1. Look for the corresponding request events in stdout. The `latency` field measures the time from request to response in nanoseconds. Other fields depend on the protocol and available container metadata. If you see no output, check probe loading, workload matching, and whether the requests reached the node.
