# Processors

## Overview

Processors parse, filter, or transform events in the order specified in the configuration. Start with the event types produced by the input, then check the fields each processor reads and writes.

### Native plugins

Native processors are written in C++. They handle common operations such as regular expression, JSON, and delimiter parsing, timestamp processing, and data masking.

### Go plugins

[Go processors](extended/README.md) accept events from native or Go inputs. See the [plugin overview](../overview.md) for how each plugin handles logs, metrics, and traces.

### SPL processing

[`processor_spl`](spl/processor-spl-native.md) combines multiple operations in one SPL statement. It requires a Linux build with SPL support and `enable_processor_spl` enabled.

## Feature comparison

| Type | Required input | How to combine processors |
| --- | --- | --- |
| Native plugins | Native input | Chain native processors, then optionally add Go processors |
| Go plugins | Native or Go input | Only Go processors can follow |
| SPL processing | Native input | Must be the only entry in `processors` |

## Constraints

### Inputs supported by native processors

The following native inputs can feed native processors. Each processor handles only the event types it supports. For example, text parsers require log events that contain the source field.

| Inputs | Description |
|---------|------|
| [`input_agentsight`](../input/native/input_agentsight.md) | AgentSight events |
| [`input_container_stdio`](../input/native/input-container-stdio.md) | Container standard streams |
| [`input_cpu_profiling`](../input/native/input-cpu-profiling.md) | CPU profiling |
| [`input_file`](../input/native/input-file.md) | Text log files |
| [`input_file_security`](../input/native/input-file-security.md) | File security monitoring |
| [`input_forward`](../input/native/input-forward.md) | Forwarded events |
| [`input_host_meta`](../input/native/input-host-meta.md) | Host metadata collection |
| [`input_host_monitor`](../input/native/input-host-monitor.md) | Host monitoring |
| [`input_internal_alarms`](../input/native/input-internal-alarms.md) | Internal alarms |
| [`input_internal_config_container_info`](../input/inputs.md#native-plugins) | Container matching snapshots |
| [`input_internal_metrics`](../input/native/input-internal-metrics.md) | Internal metrics |
| [`input_network_observer`](../input/native/input-network-observer.md) | eBPF network observability |
| [`input_network_security`](../input/native/input-network-security.md) | eBPF network security |
| [`input_process_security`](../input/native/input-process-security.md) | eBPF process security |
| [`input_prometheus`](../input/native/input-prometheus.md) | Prometheus scraping |
| [`input_static_file_onetime`](../input/native/input-static-file-onetime.md) | One-time file collection |

The table is sorted by **Type**. See [input plugins](../input/inputs.md) for details.

### Rules for combining plugins

The local diagnostic log input `input_internal_agent_logs_onetime` sets up its own processing steps. Omit `processors` for that input. For other inputs, use the following rules.

#### 1. Use one type of processor

- A native input can feed a chain made up entirely of native processors. If you need SPL, use `processor_spl` as the sole processor.
- Both native and Go inputs can use a chain of Go processors alone.

#### 2. Combine native and Go processors

A native input can feed native processors followed by Go processors. After the first Go processor, no native processor can follow. In this configuration, the only supported native output is a single `flusher_sls`.

## Choosing a processor

For a single parsing step, choose the corresponding processor. For multiple steps, list the fields each step reads and retains. Test both a valid sample and a malformed one. In particular, check whether parsing failures or filters discard the original content.
