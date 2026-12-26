# iLogtail and Filebeat performance in containers

## Background

This report describes a 2022 benchmark of iLogtail 1.0.28 and Filebeat 7.16.2. It measured collection CPU and memory usage while minimizing output costs. The results apply only to those versions, configurations, and environments. To size a current LoongCollector deployment, repeat the tests with your own logs, processing rules, and destinations.

## Test design

We compared collecting container stdout with reading files inside containers. Each original record was 283 bytes. We converted input rates from bytes per second to approximate MiB/s and retained the original report's memory unit, M.

- Experiments 1 and 2 measured resource use for both sources with four configurations at 1, 2, and 3 MiB/s.
- Experiments 3 and 4 held total input at 3 MiB/s and varied the number of configurations across 50, 100, 500, and 1,000. This simulated a node where only some configurations matched containers.

![How test nodes, data sources, and collection configurations relate](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108680-be968e23-750e-4aae-a63d-61ec7d881dbd.png)

Experiment 5 measured both scenarios for iLogtail alone at 5, 10, 20, and 40 MiB/s.

## Test environment

The [original test repository](https://github.com/EvanLjp/ilogtail-comparison/tree/87910e2c8ffaa017b7c7b23cf8de5e72687d8870) contains the data generators and configuration templates. The templates refer to environment-specific nodes, images, log paths, and destinations. Do not run them directly on a production cluster.

### Environment

- The tests ran on an Alibaba Cloud ACK Pro cluster with the containerd runtime.
- Each ecs.g6.xlarge node had four vCPUs, 16 GB of RAM, and an ESSD.
- The collectors were iLogtail 1.0.28 and Filebeat 7.16.2.

### Data sources

The generator simulated single-line NGINX access logs without regular expression parsing or multiline aggregation. The historical Job template below generated 1,000 records per second. Before repeating the test, check image availability, pin the image version and data volume, and adjust the node selector for your test cluster.

```yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: nginx-log-demo-0
  namespace: default
spec:
  template:
    metadata:
      name: nginx-log-demo-0
    spec:
      restartPolicy: Never
      containers:
        - name: nginx-log-demo-0
          image: registry.cn-hangzhou.aliyuncs.com/log-service/docker-log-test:latest
          command: ["/bin/mock_log"]
          args:  ["--log-type=nginx",  "--path=/var/log/medlinker/access.log", "--total-count=1000000000", "--log-file-size=1000000000", "--log-file-count=2", "--logs-per-sec=1000"]
          volumeMounts:
            - name: path
              mountPath: /var/log/medlinker
              subPath: nginx-log-demo-0
          resources:
            limits:
              memory: 200Mi
            requests:
              cpu: 10m
              memory: 10Mi
      volumes:
      - name: path
        hostPath:
          path: /testlog
          type: DirectoryOrCreate
      nodeSelector:
        kubernetes.io/hostname: test-node
```

### Filebeat configuration for container stdout

The following `data` section comes from the original ConfigMap. Filebeat added Kubernetes metadata, then used `drop_event` to discard container events. The read buffer was 512 KiB and the registry flush interval was 30 seconds.

```yaml
  filebeat.yml: |-
    filebeat.registry.flush: 30s
    processors:
      - add_kubernetes_metadata:
          host: ${NODE_NAME}
          matchers:
          - logs_path:
              logs_path: "/var/log/containers/"
      - drop_event:
          when:
            equals:
              input.type: container
    output.console:
      pretty: false
    queue:
      mem:
        events: 4096
        flush.min_events: 2048
        flush.timeout: 1s
    max_procs: 4
    filebeat.inputs:
    - type: container
      harvester_buffer_size: 524288
      paths:
        - /var/log/containers/nginx-log-demo-0-*.log
```

### Filebeat configuration for container files

The tests used `hostPath` and `subPath` to map each service's logs to a dedicated directory on the node.

![Log volume mounts for test containers](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537109076-1a362223-c863-4887-996b-c56b90e9f500.png)

Filebeat read files under `/testlog`. The following historical configuration discards events from the target files.

```yaml
  filebeat.yml: |-
    filebeat.registry.flush: 30s
    output.console:
      pretty: false
    queue:
      mem:
        events: 4096
        flush.min_events: 2048
        flush.timeout: 1s
    max_procs: 4

    filebeat.inputs:
    - type: log
      harvester_buffer_size: 524288
      paths:
        - /testlog/nginx-log-demo-0/*.log
      processors:
        - drop_event:
            when:
              equals:
                log.file.path: /testlog/nginx-log-demo-0/access.log
```

### iLogtail configuration for container stdout

The [original configuration](https://github.com/EvanLjp/ilogtail-comparison/blob/87910e2c8ffaa017b7c7b23cf8de5e72687d8870/types/logtail/template/container_segment) collected logs through `service_docker_stdout` and used `processor_filter_regex` to filter events from the test namespace to reduce output costs. The example below shows how to configure the current LoongCollector. The measurements used the original configuration.

```yaml
enable: true
inputs:
  - Type: input_container_stdio
    IgnoringStderr: true
    ContainerFilters:
      K8sNamespaceRegex: '^default$'
      K8sContainerRegex: '^nginx-log-demo-0$'
flushers:
  - Type: flusher_blackhole
```

### iLogtail configuration for container files

The [original configuration](https://github.com/EvanLjp/ilogtail-comparison/blob/87910e2c8ffaa017b7c7b23cf8de5e72687d8870/types/logtail/template/file_segment) selected sources by container name and used a statistics plugin to reduce output costs. To read files from the same container in the current version, enable container discovery as described in the [Kubernetes deployment guide](../installation/start-with-k8s.md). Mount the node directory `/testlog` read-only at `/logtail_host/testlog` in the collector.

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /var/log/medlinker/access.log
    EnableContainerDiscovery: true
    ContainerFilters:
      K8sNamespaceRegex: '^default$'
      K8sContainerRegex: '^nginx-log-demo-0$'
flushers:
  - Type: flusher_blackhole
```

Both examples send data to `flusher_blackhole`, which discards it. Use these configurations only in isolated load tests. Before measuring, temporarily switch to [`flusher_stdout`](../plugins/flusher/extended/flusher-stdout.md) with `OnlyStdout: true` to confirm that you are collecting from the intended containers and logs.

## Filebeat and iLogtail comparison

CPU usage is expressed as a percentage of one logical CPU. For each scenario, the first table shows CPU usage and the second shows memory usage. The measurements compare resource costs at equal throughput. They do not establish the ratio of maximum throughputs.

### Container stdout

Four sources produced about 3,700, 7,400, or 11,100 records per second in total. Each 283-byte record occupied about 328 bytes when written as a containerd stdout entry.

| Input rate | Filebeat | iLogtail |
| --- | --- | --- |
| 1 MiB/s | 20% | 2% |
| 2 MiB/s | 37% | 3.3% |
| 3 MiB/s | 52% | 4.1% |

| Input rate | Filebeat | iLogtail |
| --- | --- | --- |
| 1 MiB/s | 136 M | 90 M |
| 2 MiB/s | 134 M | 90 M |
| 3 MiB/s | 144 M | 90 M |

![CPU usage for container stdout](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108630-b5df6ebb-79fd-4ee9-ad03-066d500fd92f.png)

![Memory usage for container stdout](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108684-5cc7cff8-a68b-4a78-835d-d4429455f9a3.png)

### Files inside containers

The number of sources and the log generation rates were unchanged. The Filebeat file configuration omitted the Kubernetes metadata processor used for stdout.

| Input rate | Filebeat | iLogtail |
| --- | --- | --- |
| 1 MiB/s | 5% | 1.3% |
| 2 MiB/s | 11% | 2% |
| 3 MiB/s | 15% | 3% |

| Input rate | Filebeat | iLogtail |
| --- | --- | --- |
| 1 MiB/s | 136 M | 126 M |
| 2 MiB/s | 140 M | 141 M |
| 3 MiB/s | 141 M | 142 M |

![CPU usage for container files](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108662-06fc93ab-8f7a-4445-873b-fbd68a21532e.png)

![Memory usage for container files](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537110162-8f28dba5-6e55-4d0e-81fe-5640f2b0d225.png)

### Effect of adding configurations

We kept four sources and a total input rate of 3 MiB/s while increasing the number of deployed configurations.

#### More configurations for container stdout

As the configuration count grew from 50 to 1,000, CPU usage rose by 17 percentage points for Filebeat and 3.7 points for iLogtail.

| Collection configuration | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 65% | 5% |
| 100 | 68% | 6.30% |
| 500 | 75% | 7% |
| 1000 | 82% | 8.70% |

| Collection configuration | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 148 M | 95 M |
| 100 | 149 M | 98 M |
| 500 | 163 M | 115 M |
| 1000 | 177 M | 149 M |

![CPU use by configuration count for stdout](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537110426-67cc2eb3-9ee1-4a85-9dc4-b0fb7c945f2f.png)

![Memory use by configuration count for stdout](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537110719-bacb6b41-6c46-47c1-96ef-c4c4f38d5980.png)

#### More configurations for container files

As the configuration count grew from 50 to 1,000, CPU usage rose by 6 percentage points for Filebeat and 3 points for iLogtail.

| Collection configuration | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 16% | 4.30% |
| 100 | 16.30% | 4.30% |
| 500 | 20.00% | 5.60% |
| 1000 | 22% | 7.30% |

| Collection configuration | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 142 M | 99 M |
| 100 | 145 M | 104 M |
| 500 | 164 M | 128 M |
| 1000 | 183 M | 155 M |

![CPU use by configuration count for files](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537111346-e42487d7-27f7-4fe7-8a02-2fc2fdceb1de.png)

![Memory use by configuration count for files](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537111701-31115936-caf3-4d7b-a3ae-f82b62c8b2cd.png)

### iLogtail at higher input rates

The original tests found collection delays in Filebeat at higher input rates, so this section reports only iLogtail results. Ten sources generated a combined total of about 18,526, 37,052, 74,104, or 148,208 records per second.

| Rate | Container files | Container stdout |
| --- | --- | --- |
| 5 MiB/s | 5.70% | 4.70% |
| 10 MiB/s  | 10.00% | 10.30% |
| 20 MiB/s | 15.00% | 18.70% |
| 40 MiB/s | 22% | 36% |

| Rate | Container files | Container stdout |
| --- | --- | --- |
| 5 MiB/s | 148 M | 100 M |
| 10 MiB/s  | 146 M | 130 M |
| 20 MiB/s | 147 M | 171 M |
| 40 MiB/s | 150 M | 220 M |

At 5 MiB/s, collecting stdout used less CPU. At 10 MiB/s and above, reading files used less CPU. Collecting stdout also used more memory at 20 and 40 MiB/s.

![iLogtail CPU usage at high input rates](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537111882-b3e72905-fc1c-4e45-a814-ed2e9ea233c6.png)

![iLogtail memory usage at high input rates](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537112747-026fa4e7-7c6e-4b7c-a202-a42f79e9b392.png)

### Summary

| Scenario | CPU usage | Memory usage |
| --- | --- | --- |
| Stdout, 3 MiB/s, 4 configurations | Filebeat 52%, iLogtail 4.1% | Filebeat 144 M, iLogtail 90 M |
| Files, 3 MiB/s, 4 configurations | Filebeat 15%, iLogtail 3% | Filebeat 141 M, iLogtail 142 M |
| Stdout, 50 to 1,000 configurations | Up 17 and 3.7 percentage points, respectively | Up 29 M and 54 M, respectively |
| Files, 50 to 1,000 configurations | Up 6 and 3 percentage points, respectively | Up 41 M and 56 M, respectively |

## Why did the two Filebeat configurations have different costs?

In the original stdout flame graph, `add_kubernetes_metadata` consumed a substantial share of CPU time. The file configuration omitted this step, so the results also reflect different metadata processing costs. To isolate the effect of the read method, use the same metadata processing and filtering rules for both tests.

![CPU flame graph for Filebeat collecting stdout](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537116957-d00ae947-476c-45a8-9c14-3335231ac546.png)

### Metadata processing

In this scenario, iLogtail identified containers from runtime metadata. Multiple configurations could share the discovery results.

![How the collector processes container metadata](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537114447-5ac3bcb9-116d-4bff-b2c0-d55be32ca939.png)

## Optimize iLogtail on a DaemonSet

An agent on a node can match log paths under `/var/log/containers` and `/var/log/pods` or use container discovery to select targets.

![Container log paths on a node](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537114938-4e5607fc-25c3-4059-a9c9-722f402912c6.png)

- Select sources by namespace, container name, and labels to rely less on dynamically generated paths.
- Use container mount information to locate files on the node. The collector still needs read access to the corresponding node directories.
- New configurations can reuse the existing container list. Include the memory cost of configurations that match no containers in your capacity plan.

![Collection configurations sharing discovery results](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537116676-044a74eb-8a43-4a49-a19b-70fd0433c79d.png)

## Conclusions

In this environment, iLogtail used less CPU at the same input rates. Memory differences varied by scenario. When repeating the tests, record actual consumption rates, backlog, drops, successful deliveries, and resource usage to verify that both collectors processed the same amount of work.

## References

- [Logtail engineering talk, part 1](https://zhuanlan.zhihu.com/p/29303600)
- [Logtail engineering talk, part 2](https://www.sohu.com/a/205324880_465959)
- [Filebeat 7.16 container input](https://www.elastic.co/guide/en/beats/filebeat/7.16/filebeat-input-container.html)
- [Filebeat 7.16 on Kubernetes](https://www.elastic.co/guide/en/beats/filebeat/7.16/running-on-kubernetes.html)

For tests with a newer Filebeat, follow the official [container input migration guide](https://www.elastic.co/docs/reference/beats/filebeat/filebeat-input-container) and [Kubernetes deployment example](https://www.elastic.co/docs/reference/beats/filebeat/running-on-kubernetes). Give every `filestream` input a unique ID and use the `container` parser.
