# Comparing iLogtail and Filebeat performance in containers

> This article preserves the methods, results, and conclusions of a 2022 comparison of iLogtail 1.0.28 and Filebeat 7.16.2. References to the present describe the time of the experiment. The ratios compare CPU use at the same input rate. They do not measure the maximum throughput of current versions.

## Introduction

When Alibaba open sourced [iLogtail](https://github.com/alibaba/loongcollector), its observability collector was already running on tens of millions of instances. The announcement reported throughput of 100 MB/s per core and a 5–10x performance advantage over other open source agents. Readers wanted to know how iLogtail performed and how many resources it used. We decided to compare it with Filebeat, a popular agent known for its performance, under several different loads.

## Experiments

As more teams adopted Kubernetes, collecting logs from Kubernetes workloads became a routine requirement. We compared both container standard output and files inside containers. Readers interested in collecting ordinary files can use the second experiment as a reference. We observed slightly better performance with iLogtail on ordinary files outside containers.

- **Experiment 1.** With 4 collection configurations, compare **standard output collection** in Filebeat and iLogtail at raw log rates of 1M/s, 2M/s, and 3M/s.
- **Experiment 2.** With 4 configurations, compare **file collection inside containers** at raw log rates of 1M/s, 2M/s, and 3M/s.

Ease of operation matters in production. Kubernetes teams often chose a **DaemonSet** over sidecars to simplify maintenance and upgrades. In our deployment, the **DaemonSet** distributed all cluster configurations to each collector node, though only a subset was active on any one node. We ran two more experiments to see how the number of configurations affected efficiency.

- **Experiment 3.** Keep the input rate at 3M/s and compare **standard output collection** with 50, 100, 500, and 1000 configurations.
- **Experiment 4.** Keep the input rate at 3M/s and compare **file collection inside containers** with 50, 100, 500, and 1000 configurations.

![Test nodes, sources, and collection configurations](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108680-be968e23-750e-4aae-a63d-61ec7d881dbd.png)

Finally, we tested iLogtail under heavy load.

- Experiment 5, part A. Collect **standard output** at 5M/s, 10M/s, 20M/s, and 40M/s.
- Experiment 5, part B. Collect **files inside containers** at 5M/s, 10M/s, 20M/s, and 40M/s.

## Test environment

The [experiment repository](https://github.com/EvanLjp/ilogtail-comparison) contains the files for the test environment. You can use them to explore the experiments yourself. The following sections describe how we configured each collection mode. Skip ahead to the comparisons if you are interested only in the results.

> The historical templates use specific node names, images, log directories, and destinations. Adapt them to an isolated test environment before running them. Keep these tests off production clusters.

### Environment

- Alibaba Cloud Container Service for Kubernetes (ACK) Pro
- ecs.g6.xlarge nodes with 4 vCPUs, 16 GB of RAM, and ESSD storage
- Container runtime — containerd
- iLogtail 1.0.28
- Filebeat v7.16.2

### Data source

We collected single-line records to remove the effects of regular expression parsing and multiline assembly. Our generator simulated Nginx access logs of 283 bytes each. The following configuration generates 1000 records per second.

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

### Filebeat configuration for standard output

Filebeat can read container log files directly. We used add_kubernetes_metadata to attach Kubernetes metadata and drop_event to discard events before delivery so the output component would not affect the comparison. We increased harvester_buffer_size to 512K, set filebeat.registry.flush to 30s, and enlarged queue.mem to improve throughput.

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

### Filebeat configuration for files inside containers

We used hostPath to expose files from the containers on the host for Filebeat to read. We separated log directories with subPath and DirectoryOrCreate to simulate different services writing to their own paths.

![Log volume mapping for the test containers](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537109076-1a362223-c863-4887-996b-c56b90e9f500.png)

Filebeat read files under /testlog with its standard file reader. As before, we discarded records with drop_event to avoid measuring delivery costs. We set harvester_buffer_size to 512K, set filebeat.registry.flush to 30s, and increased queue.mem for throughput.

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

### iLogtail configuration for standard output

The [original configuration](https://github.com/EvanLjp/ilogtail-comparison/blob/87910e2c8ffaa017b7c7b23cf8de5e72687d8870/types/logtail/template/container_segment) used `service_docker_stdout` to read logs and `processor_filter_regex` to filter events in the test namespace, reducing delivery overhead. The example below demonstrates the functionality in today's LoongCollector. We used the original configuration for the reported measurements.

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

### iLogtail configuration for files inside containers

The [original configuration](https://github.com/EvanLjp/ilogtail-comparison/blob/87910e2c8ffaa017b7c7b23cf8de5e72687d8870/types/logtail/template/file_segment) selected sources by container name and used a statistics plugin to reduce delivery costs. The current version can read files from the same container as shown below. First set up container discovery as described in the [Kubernetes deployment guide](../installation/start-with-k8s.md). Mount the host directory `/testlog` read-only at `/logtail_host/testlog` in the collector.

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

Both examples use `flusher_blackhole` to discard data. Use them only in isolated load tests. Before measuring, temporarily switch to [`flusher_stdout`](../plugins/flusher/extended/flusher-stdout.md) with `OnlyStdout: true` and confirm that you see the intended container and logs.

## Comparing Filebeat and iLogtail

We compared collection from standard output and files inside containers, repeated both tests with configurations for multiple users, and tested collection under heavy load.

In the tables below, 100% CPU means one logical core. For each scenario, the first table reports CPU and the second reports memory. Comparing resource use at equal throughput cannot tell us the ratio of maximum throughputs. We keep the original units of M/s for input rate and M for memory. With 283 bytes per raw record, about 3700 records per second correspond to 1 MiB/s.

### Standard output collection

Each raw log record was 283 bytes. The containerd runtime expanded it to 328 bytes on standard output. We used 4 input sources.

- 1M/s corresponded to 3700 records per second.
- 2M/s corresponded to 7400 records per second.
- 3M/s corresponded to 11100 records per second.

For the same input rate, iLogtail used roughly one tenth as much CPU as Filebeat. The percentages refer to a single core.

|  | Filebeat | iLogtail |
| --- | --- | --- |
| 1M/s | 20% | 2% |
| 2M/s | 37% | 3.3% |
| 3M/s | 52% | 4.1% |

The two collectors used similar amounts of memory. Neither showed a sharp rise as the log rate increased.

|  | Filebeat | iLogtail |
| --- | --- | --- |
| 1M/s | 136M | 90M |
| 2M/s | 134M | 90M |
| 3M/s | 144M | 90M |

![Resource usage for standard output collection](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108630-b5df6ebb-79fd-4ee9-ad03-066d500fd92f.png)

![Resource usage for standard output collection, chart 2](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108684-5cc7cff8-a68b-4a78-835d-d4429455f9a3.png)

### Collecting files inside containers

Each record was 283 bytes. We used 4 input sources.

- 1M/s corresponded to 3700 records per second.
- 2M/s corresponded to 7400 records per second.
- 3M/s corresponded to 11100 records per second.

Filebeat used the same underlying reader for files and container standard output. Skipping the Kubernetes metadata component made file collection considerably faster. iLogtail also improved on its standard output results by using polling and [inotify](https://man7.org/linux/man-pages/man7/inotify.7.html). For files inside containers, iLogtail used roughly one fifth as much CPU as Filebeat. The percentages refer to a single core.

|  | Filebeat | iLogtail |
| --- | --- | --- |
| 1M/s | 5% | 1.3% |
| 2M/s | 11% | 2% |
| 3M/s | 15% | 3% |

Memory usage was similar for the two collectors, with no sharp increase as input grew.

|  | Filebeat | iLogtail |
| --- | --- | --- |
| 1M/s | 136M | 126M |
| 2M/s | 140M | 141M |
| 3M/s | 141M | 142M |

![Resource usage for file collection inside containers](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108662-06fc93ab-8f7a-4445-873b-fbd68a21532e.png)

![Resource usage for file collection inside containers, chart 2](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537110162-8f28dba5-6e55-4d0e-81fe-5640f2b0d225.png)

### Effect of increasing the number of configurations

We kept 4 input sources and a total input rate of 3M/s. We compared 50, 100, 500, and 1000 configurations.

#### Standard output with more configurations

Filebeat used the same file collection logic for container and ordinary files. It had to evaluate many regular expressions against paths under /var/log/containers. At a constant input volume, its CPU use rose from 65% to 82% of a core as we added configurations. iLogtail shared container path discovery across configurations, avoiding much of the matching work.

| Configurations | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 65% | 5% |
| 100 | 68% | 6.30% |
| 500 | 75% | 7% |
| 1000 | 82% | 8.70% |

Both collectors used more memory as the configuration count grew. We considered both increases acceptable.

| Configurations | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 148M | 95M |
| 100 | 149M | 98M |
| 500 | 163M | 115M |
| 1000 | 177M | 149M |

![Standard output resource usage by configuration count](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537110426-67cc2eb3-9ee1-4a85-9dc4-b0fb7c945f2f.png)

![Standard output resource usage by configuration count, chart 2](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537110719-bacb6b41-6c46-47c1-96ef-c4c4f38d5980.png)

#### Files inside containers with more configurations

The additional CPU cost for Filebeat was lower here because file collection avoided the regular expressions on the common standard output path. CPU use in iLogtail again changed little and was slightly lower than for standard output. Percentages refer to a single core.

| Configurations | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 16% | 4.30% |
| 100 | 16.30% | 4.30% |
| 500 | 20.00% | 5.60% |
| 1000 | 22% | 7.30% |

Memory use rose with the configuration count for both collectors. Again, we considered both increases acceptable.

| Configurations | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 142M | 99M |
| 100 | 145M | 104M |
| 500 | 164M | 128M |
| 1000 | 183M | 155M |

![File collection resource usage by configuration count](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537111346-e42487d7-27f7-4fe7-8a02-2fc2fdceb1de.png)

![File collection resource usage by configuration count, chart 2](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537111701-31115936-caf3-4d7b-a3ae-f82b62c8b2cd.png)

### Testing iLogtail under heavy load

Filebeat began to lag at high log volumes, so we tested only iLogtail at 5M/s, 10M/s, 20M/s, and 40M/s. We measured both standard output and file collection inside containers.

- 10 input sources
- 283 bytes per record
- 5M/s corresponded to 18526 records per second in total, about 1852 per source.
- 10M/s corresponded to 37052 records per second in total, about 3705 per source.
- 20M/s corresponded to 74104 records per second in total, about 7410 per source.
- 40M/s corresponded to 148208 records per second in total, about 14820 per source.

At every input rate except 5M/s, reading files inside containers used less CPU than reading standard output. We attributed this mainly to the use of polling and [inotify](https://man7.org/linux/man-pages/man7/inotify.7.html) for files. See [Logtail technical talk, part one](https://zhuanlan.zhihu.com/p/29303600) for details. CPU percentages refer to one core.

| Rate | Container files | Standard output |
| --- | --- | --- |
| 5M/s | 5.70% | 4.70% |
| 10M/s  | 10.00% | 10.30% |
| 20M/s | 15.00% | 18.70% |
| 40M/s | 22% | 36% |

The standard output reader relied mainly on Go, while the file reader relied mainly on C++. As the rate increased, memory use for standard output tended to overtake that for files. Garbage collection may have contributed to this difference.

| Rate | Container files | Standard output |
| --- | --- | --- |
| 5M/s | 148M | 100M |
| 10M/s  | 146M | 130M |
| 20M/s | 147M | 171M |
| 40M/s | 150M | 220M |

![iLogtail CPU and memory use at high input rates](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537111882-b3e72905-fc1c-4e45-a814-ed2e9ea233c6.png)

![iLogtail CPU and memory use at high input rates, chart 2](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537112747-026fa4e7-7c6e-4b7c-a202-a42f79e9b392.png)

### Summary

| | CPU comparison | Memory comparison |
| --- | --- | --- |
| Container standard output | At the same input rate, iLogtail used roughly one tenth as much CPU as Filebeat. | Memory usage was similar. |
| Files inside containers | At the same input rate, iLogtail used roughly one fifth as much CPU as Filebeat. | Memory usage was similar. |
| Standard output with more configurations | At the same input rate, increasing the number of configurations from 50 to 1000 raised CPU usage by 17 percentage points for Filebeat and 3.7 percentage points for iLogtail. | Memory use increased for both. We considered both increases acceptable. |
| Container files with more configurations | At a constant input rate, the increase in Filebeat's CPU use was twice that of iLogtail. | Memory use increased for both. We considered both increases acceptable. |

## **Why did Filebeat use so much more CPU for standard output than for files?**

We captured a pprof profile of Filebeat collecting standard output. The flame graph below shows that the add_kubernetes_metadata plugin was a bottleneck. Each node also watched the Kubernetes API server, adding load there.

![CPU flame graph for Filebeat collecting standard output](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537116957-d00ae947-476c-45a8-9c14-3335231ac546.png)

### Metadata processing

iLogtail used Kubernetes CRI to read metadata directly from the pod sandbox, keeping collection overhead low.

![How the collectors handled container metadata](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537114447-5ac3bcb9-116d-4bff-b2c0-d55be32ca939.png)

## **Optimizing iLogtail for DaemonSet deployments**

The tests showed how little memory and CPU iLogtail needed. Readers may wonder how we achieved those results. Here we focus on our DaemonSet optimizations and how they contributed to the CPU difference for standard output. For other optimizations, see [Logtail technical talk, part one](https://zhuanlan.zhihu.com/p/29303600) and [part two](https://www.sohu.com/a/205324880_465959).

Collectors such as Filebeat and Fluentd can monitor files in `/var/log/containers` or `/var/log/pods/` using the same file reader they use on physical machines. For example, a pod log directory can follow the pattern `/var/log/pods/<namespace>_<pod_name>_<pod_id>/<container_name>/`.

![Container log paths on a node](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537114938-4e5607fc-25c3-4059-a9c9-722f402912c6.png)

We built container discovery into iLogtail. It maintained one list of containers per node and watched for changes in real time. That gave us several advantages.

- We could select sources dynamically by container labels, making it easier to add new workloads without configuring fixed paths.
- Container metadata let us discover dynamic mount paths on the node. In these tests, iLogtail could collect files inside a container without a separate log mount for each application. With Filebeat, we first had to expose container paths on the host and then read them as ordinary files.
- New configurations could reuse the existing list and start quickly. Configurations that matched no containers avoided polling empty paths. Sharing discovery kept the cost of operating iLogtail manageable even in a rapidly changing environment.

![Collection configurations sharing container discovery results](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537116676-044a74eb-8a43-4a49-a19b-70fd0433c79d.png)

## **Conclusion**

In our Kubernetes tests, distributing many configurations through a DaemonSet did not cause a large jump in memory usage for iLogtail. At the same input rates, iLogtail used about one fifth as much CPU as Filebeat for files and about one tenth for standard output. At the time, we still had a lot to learn from established projects such as Filebeat and Fluentd about documentation and community building. We invite everyone interested in [iLogtail](https://github.com/alibaba/loongcollector) to join us in building a fast collector that is easy to use.

> When evaluating a current release, repeat the tests with your logs, processing rules, and destinations. Check the consumption rate, backlog, number of discarded events, and delivery success rate together.

![How to reach the iLogtail community at the time of publication](https://sls-opensource.oss-us-west-1.aliyuncs.com/ilogtail/ilogtail-contact.png?versionId=CAEQOhiBgICQkM6b8xciIDcxZTU5M2FjMDAzODQ1Njg5NjI3ZDc4M2FhOTZkNWNk#clientId=uc89d3166-a47e-4&crop=0&crop=0&crop=1&crop=1&from=paste&id=u5ada78db&margin=%5Bobject%20Object%5D&name=image.png&originHeight=708&originWidth=8014&originalType=url&ratio=1&rotation=0&showTitle=false&size=910470&status=done&style=none&taskId=u41750091-879b-49c9-8d6c-3264841a093&title=)

## References

- [Logtail technical talk, part one](https://zhuanlan.zhihu.com/p/29303600)
- [Logtail technical talk, part two](https://www.sohu.com/a/205324880_465959)
- [Filebeat 7.16 container input settings](https://www.elastic.co/guide/en/beats/filebeat/7.16/filebeat-input-container.html)
- [Deploying Filebeat 7.16 on Kubernetes](https://www.elastic.co/guide/en/beats/filebeat/7.16/running-on-kubernetes.html)

For tests with a newer Filebeat version, see the official [container input migration guide](https://www.elastic.co/docs/reference/beats/filebeat/filebeat-input-container) and [Kubernetes deployment example](https://www.elastic.co/docs/reference/beats/filebeat/running-on-kubernetes). Give each `filestream` input a unique ID and use the `container` parser.
