# 容器场景下 iLogtail 与 Filebeat 性能对比测试

## 前言

本文记录 2022 年使用 iLogtail 1.0.28 和 Filebeat 7.16.2 进行的历史测试。测试关注采集侧 CPU 和内存占用，尽量减少输出开销。结果只适用于当时的版本、配置和环境。评估当前 LoongCollector 的容量时，请用实际日志、处理规则和发送目标重新测试。

## 测试实验描述

对比两种采集场景，一种是容器标准输出，另一种是容器内的文件。原始日志每条 283 字节。下文将输入速率按每秒字节数换算为近似的 MiB/s，内存沿用原报告的单位 M。

- 实验 1 和 2 使用 4 份配置，比较两种场景在 1、2、3 MiB/s 时的资源占用。
- 实验 3 和 4 将总输入速率固定在 3 MiB/s，配置数量分别为 50、100、500 和 1000 份，模拟节点上只有部分配置匹配到容器的情况。

![测试节点、数据源和采集配置的关系](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108680-be968e23-750e-4aae-a63d-61ec7d881dbd.png)

实验 5 单独测量 iLogtail 在 5、10、20 和 40 MiB/s 下的两种采集场景。

## 试验环境

[原始测试仓库](https://github.com/EvanLjp/ilogtail-comparison/tree/87910e2c8ffaa017b7c7b23cf8de5e72687d8870)保留了当时的生成脚本和配置模板。历史模板中的节点名称、镜像、日志目录和输出目标与特定环境有关，不要直接在业务集群执行。

### 环境

- 集群为阿里云 ACK Pro，容器运行时为 containerd。
- 节点规格为 ecs.g6.xlarge，包含 4 个 vCPU、16 GB 内存和 ESSD 云盘。
- 采集器版本为 iLogtail 1.0.28 和 Filebeat 7.16.2。

### 数据源

数据源模拟单行 NGINX 访问日志，不做正则解析或多行合并。以下为每秒生成 1000 条日志时的历史 Job 模板。若重新实验，应先核对镜像可用性，固定镜像版本和数据量，并根据测试集群修改节点选择条件。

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

### Filebeat 标准输出流采集配置

以下为历史 ConfigMap 的 `data` 片段。Filebeat 先补充 Kubernetes 元数据，再通过 `drop_event` 丢弃容器事件。读取缓冲区为 512 KiB，注册表刷新间隔为 30 秒。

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

### Filebeat 容器文件采集配置

测试使用 `hostPath` 和 `subPath` 将不同服务的日志映射到节点上的独立目录。

![测试容器的日志卷映射](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537109076-1a362223-c863-4887-996b-c56b90e9f500.png)

Filebeat 从 `/testlog` 下读取文件。以下历史片段丢弃目标文件的事件。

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

### iLogtail 标准输出流采集配置

[历史配置](https://github.com/EvanLjp/ilogtail-comparison/blob/87910e2c8ffaa017b7c7b23cf8de5e72687d8870/types/logtail/template/container_segment)通过 `service_docker_stdout` 采集日志，用 `processor_filter_regex` 过滤测试命名空间中的事件，以减少输出开销。以下为当前 LoongCollector 的功能示例，历史数据使用原版配置测得。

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

### iLogtail 容器文件采集配置

[历史配置](https://github.com/EvanLjp/ilogtail-comparison/blob/87910e2c8ffaa017b7c7b23cf8de5e72687d8870/types/logtail/template/file_segment)按容器名选择日志来源，使用统计插件减少输出开销。当前版本可按以下方式读取同一容器中的文件。请先按 [Kubernetes 部署说明](../installation/start-with-k8s.md)完成容器发现，再将节点目录 `/testlog` 只读挂载到采集器的 `/logtail_host/testlog`。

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

两个示例的 `flusher_blackhole` 都会丢弃数据，仅供隔离压测。测量前先临时改用 [`flusher_stdout`](../plugins/flusher/extended/flusher-stdout.md) 并设置 `OnlyStdout: true`，确认匹配到目标容器和日志。

## Filebeat 与 iLogtail 对比测试

以下 CPU 数值以一个逻辑核为 100%。每个场景的第一张表是 CPU 占用，第二张表是内存占用。吞吐相同时可比较资源开销，不能据此推算最大吞吐量的倍数。

### 标准输出流采集性能对比

4 个输入源合计每秒产生约 3700、7400 或 11100 条日志。每条原始日志为 283 字节，写成 containerd 标准输出记录后约为 328 字节。

| 输入速率 | Filebeat | iLogtail |
| --- | --- | --- |
| 1 MiB/s | 20% | 2% |
| 2 MiB/s | 37% | 3.3% |
| 3 MiB/s | 52% | 4.1% |

| 输入速率 | Filebeat | iLogtail |
| --- | --- | --- |
| 1 MiB/s | 136 M | 90 M |
| 2 MiB/s | 134 M | 90 M |
| 3 MiB/s | 144 M | 90 M |

![标准输出采集的资源占用](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108630-b5df6ebb-79fd-4ee9-ad03-066d500fd92f.png)

![标准输出采集的资源占用 2](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108684-5cc7cff8-a68b-4a78-835d-d4429455f9a3.png)

### 容器内文件采集性能对比

输入源数量和日志生成速率保持不变。Filebeat 的文件采集配置未启用前述 Kubernetes 元数据处理器。

| 输入速率 | Filebeat | iLogtail |
| --- | --- | --- |
| 1 MiB/s | 5% | 1.3% |
| 2 MiB/s | 11% | 2% |
| 3 MiB/s | 15% | 3% |

| 输入速率 | Filebeat | iLogtail |
| --- | --- | --- |
| 1 MiB/s | 136 M | 126 M |
| 2 MiB/s | 140 M | 141 M |
| 3 MiB/s | 141 M | 142 M |

![容器内文件采集的资源占用](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537108662-06fc93ab-8f7a-4445-873b-fbd68a21532e.png)

![容器内文件采集的资源占用 2](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537110162-8f28dba5-6e55-4d0e-81fe-5640f2b0d225.png)

### 采集配置膨胀性能对比

固定 4 个输入源和 3 MiB/s 总输入速率，逐步增加下发的配置数量。

#### 标准输出流采集配置膨胀对比

配置从 50 份增加到 1000 份时，Filebeat 和 iLogtail 的 CPU 占用分别增加 17 和 3.7 个百分点。

| 采集配置 | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 65% | 5% |
| 100 | 68% | 6.30% |
| 500 | 75% | 7% |
| 1000 | 82% | 8.70% |

| 采集配置 | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 148 M | 95 M |
| 100 | 149 M | 98 M |
| 500 | 163 M | 115 M |
| 1000 | 177 M | 149 M |

![标准输出采集随配置数量变化的资源占用](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537110426-67cc2eb3-9ee1-4a85-9dc4-b0fb7c945f2f.png)

![标准输出采集随配置数量变化的资源占用 2](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537110719-bacb6b41-6c46-47c1-96ef-c4c4f38d5980.png)

#### 容器内文件采集配置膨胀对比

配置从 50 份增加到 1000 份时，Filebeat 和 iLogtail 的 CPU 占用分别增加 6 和 3 个百分点。

| 采集配置 | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 16% | 4.30% |
| 100 | 16.30% | 4.30% |
| 500 | 20.00% | 5.60% |
| 1000 | 22% | 7.30% |

| 采集配置 | Filebeat | iLogtail |
| --- | --- | --- |
| 50 | 142 M | 99 M |
| 100 | 145 M | 104 M |
| 500 | 164 M | 128 M |
| 1000 | 183 M | 155 M |

![文件采集随配置数量变化的资源占用](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537111346-e42487d7-27f7-4fe7-8a02-2fc2fdceb1de.png)

![文件采集随配置数量变化的资源占用 2](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537111701-31115936-caf3-4d7b-a3ae-f82b62c8b2cd.png)

### iLogtail 采集性能测试

原测试在较高输入速率下观察到 Filebeat 采集延迟，因此这部分只列出 iLogtail 的结果。10 个输入源每秒合计生成约 18526、37052、74104 或 148208 条日志。

| 速率 | 容器文件采集 | 标准输出流采集 |
| --- | --- | --- |
| 5 MiB/s | 5.70% | 4.70% |
| 10 MiB/s  | 10.00% | 10.30% |
| 20 MiB/s | 15.00% | 18.70% |
| 40 MiB/s | 22% | 36% |

| 速率 | 容器文件采集 | 标准输出流采集 |
| --- | --- | --- |
| 5 MiB/s | 148 M | 100 M |
| 10 MiB/s  | 146 M | 130 M |
| 20 MiB/s | 147 M | 171 M |
| 40 MiB/s | 150 M | 220 M |

在 5 MiB/s 时，标准输出采集的 CPU 占用更低。从 10 MiB/s 起，文件采集的 CPU 占用更低。在 20 和 40 MiB/s 时，标准输出采集占用的内存也更高。

![iLogtail 在高输入速率下的 CPU 和内存占用](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537111882-b3e72905-fc1c-4e45-a814-ed2e9ea233c6.png)

![iLogtail 在高输入速率下的 CPU 和内存占用 2](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537112747-026fa4e7-7c6e-4b7c-a202-a42f79e9b392.png)

### 对比总结

| 场景 | CPU 占用 | 内存占用 |
| --- | --- | --- |
| 标准输出，3 MiB/s，4 份配置 | Filebeat 52%，iLogtail 4.1% | Filebeat 144 M，iLogtail 90 M |
| 文件，3 MiB/s，4 份配置 | Filebeat 15%，iLogtail 3% | Filebeat 141 M，iLogtail 142 M |
| 标准输出，50 至 1000 份配置 | 分别增加 17 和 3.7 个百分点 | 分别增加 29 M 和 54 M |
| 文件，50 至 1000 份配置 | 分别增加 6 和 3 个百分点 | 分别增加 41 M 和 56 M |

## 为什么 Filebeat 的两种采集方式开销不同？

原实验的标准输出采集火焰图中，`add_kubernetes_metadata` 占据较多 CPU 时间。文件采集配置省略了这一步，因此两组结果还包含元数据处理差异。要单独测量读取方式的影响，应保持两组元数据处理和过滤规则一致。

![Filebeat 标准输出采集的 CPU 火焰图](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537116957-d00ae947-476c-45a8-9c14-3335231ac546.png)

### 元数据处理

iLogtail 在该场景中利用容器运行时的元数据识别容器，多个采集配置可共享发现结果。

![容器元数据处理示意](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537114447-5ac3bcb9-116d-4bff-b2c0-d55be32ca939.png)

## iLogtail DaemonSet 场景优化

节点上的采集器既可以按 `/var/log/containers` 和 `/var/log/pods` 下的路径匹配日志，也可以通过容器发现筛选目标。

![节点上的容器日志路径](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537114938-4e5607fc-25c3-4059-a9c9-722f402912c6.png)

- 通过命名空间、容器名称和标签选择采集源，减少对动态路径的依赖。
- 通过容器挂载信息定位节点上的文件。采集器仍需具备读取相应节点目录的权限。
- 新配置可以复用已有的容器列表。容量规划还应考虑未命中配置的内存开销。

![采集配置共享容器发现结果](https://cdn.nlark.com/yuque/0/2022/png/22279413/1641537116676-044a74eb-8a43-4a49-a19b-70fd0433c79d.png)

## 结语

在本次测试环境中，iLogtail 在相同输入速率下占用的 CPU 较少。不同场景下的内存差异并不一致。重新测试时，应同时记录实际消费速率、积压、丢弃量、输出成功率和资源占用，以确认两端处理了同等工作量。

## 参考文献

- [Logtail技术分享一](https://zhuanlan.zhihu.com/p/29303600)
- [Logtail技术分享二](https://www.sohu.com/a/205324880_465959)
- [Filebeat 7.16 容器输入配置](https://www.elastic.co/guide/en/beats/filebeat/7.16/filebeat-input-container.html)
- [Filebeat 7.16 Kubernetes 部署](https://www.elastic.co/guide/en/beats/filebeat/7.16/running-on-kubernetes.html)

使用新版 Filebeat 重新测试时，请参考官方的[容器输入迁移说明](https://www.elastic.co/docs/reference/beats/filebeat/filebeat-input-container)和 [Kubernetes 部署示例](https://www.elastic.co/docs/reference/beats/filebeat/running-on-kubernetes)，为每个 `filestream` 输入设置唯一 ID 并使用 `container` 解析器。
