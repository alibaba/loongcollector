# Kubernetes 使用

## 使用前提

准备一个独立的 Linux 测试集群，安装与集群版本兼容的 `kubectl`。示例假设节点使用 containerd，套接字位于 `/run/containerd/containerd.sock`，kubelet 将日志写入 [`/var/log/pods`](https://kubernetes.io/docs/concepts/cluster-administration/logging/)。如节点配置不同，请同步修改挂载路径和 `CONTAINERD_SOCK_PATH`。

本例需要创建命名空间、ConfigMap、DaemonSet 和 Deployment，并使用 [hostPath](https://kubernetes.io/docs/concepts/storage/volumes/#hostpath) 访问节点上的运行时套接字、日志和进程信息。只读挂载套接字仍允许调用运行时 API。请确认集群允许这些操作，只在受信任的环境中运行。

```bash
kubectl config current-context
kubectl get nodes -o wide
```

## 镜像与版本

示例固定使用 `ghcr.io/alibaba/loongcollector:3.4.4`。若改用[其他镜像](sources/download.md)，请同时更新两份工作负载清单。测试容器只使用镜像中的 shell 写日志。

## 采集 Kubernetes 容器日志

1. 创建独立命名空间。若已存在同名空间，请停止操作，选用新的名称并同步修改清单、筛选条件和后续命令。

    ```bash
    kubectl create namespace lc-docs
    ```

2. 将以下内容保存为 `config.yaml`。仅采集测试命名空间内带 `app=lc-docs-source` 标签、容器名为 `source` 的标准输出，避免回采采集器自身日志。正则解析器将正文提取到 `message` 字段。

    ```yaml
    apiVersion: v1
    kind: ConfigMap
    metadata:
      name: lc-docs-config
      namespace: lc-docs
    data:
      stdout.yaml: |
        enable: true
        inputs:
          - Type: input_container_stdio
            IgnoringStderr: true
            ContainerFilters:
              K8sNamespaceRegex: '^lc-docs$'
              K8sContainerRegex: '^source$'
              IncludeK8sLabel:
                app: '^lc-docs-source$'
            ExternalK8sLabelTag:
              app: app
        processors:
          - Type: processor_parse_regex_native
            SourceKey: content
            Regex: '^(.*)$'
            Keys: [message]
        flushers:
          - Type: flusher_stdout
            OnlyStdout: true
            Tags: true
    ```

3. 将以下内容保存为 `collector.yaml`。DaemonSet 在每个符合调度条件的 Linux 节点上启动一个采集器。测试使用 `emptyDir` 存放检查点。删除 Pod 会丢失检查点，生产部署应为每个采集器实例提供独立的持久化目录。

    ```yaml
    apiVersion: apps/v1
    kind: DaemonSet
    metadata:
      name: lc-docs-collector
      namespace: lc-docs
    spec:
      selector:
        matchLabels:
          app: lc-docs-collector
      template:
        metadata:
          labels:
            app: lc-docs-collector
        spec:
          automountServiceAccountToken: false
          nodeSelector:
            kubernetes.io/os: linux
          containers:
            - name: collector
              image: ghcr.io/alibaba/loongcollector:3.4.4
              imagePullPolicy: IfNotPresent
              env:
                - name: CONTAINERD_SOCK_PATH
                  value: /run/containerd/containerd.sock
                - name: docker_file_cache_path
                  value: /usr/local/loongcollector/data/docker_path_config.json
                - name: LOONG_SEND_RUNNING_STATUS
                  value: "false"
              volumeMounts:
                - name: config
                  mountPath: /usr/local/loongcollector/conf/continuous_pipeline_config/local
                  readOnly: true
                - name: runtime
                  mountPath: /run/containerd/containerd.sock
                  readOnly: true
                - name: pod-logs
                  mountPath: /logtail_host/var/log/pods
                  readOnly: true
                - name: host-proc
                  mountPath: /logtail_host/proc
                  readOnly: true
                - name: data
                  mountPath: /usr/local/loongcollector/data
          volumes:
            - name: config
              configMap:
                name: lc-docs-config
            - name: runtime
              hostPath:
                path: /run/containerd/containerd.sock
                type: Socket
            - name: pod-logs
              hostPath:
                path: /var/log/pods
                type: Directory
            - name: host-proc
              hostPath:
                path: /proc
                type: Directory
            - name: data
              emptyDir: {}
    ```

    ```bash
    kubectl apply -f config.yaml
    kubectl apply -f collector.yaml
    kubectl -n lc-docs rollout status daemonset/lc-docs-collector --timeout=180s
    ```

4. 将以下测试工作负载保存为 `source.yaml`。

    ```yaml
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: lc-docs-source
      namespace: lc-docs
    spec:
      replicas: 1
      selector:
        matchLabels:
          app: lc-docs-source
      template:
        metadata:
          labels:
            app: lc-docs-source
        spec:
          automountServiceAccountToken: false
          nodeSelector:
            kubernetes.io/os: linux
          containers:
            - name: source
              image: ghcr.io/alibaba/loongcollector:3.4.4
              imagePullPolicy: IfNotPresent
              command: ["/bin/sh", "-c"]
              args: ["while true; do echo hello-from-pod; sleep 2; done"]
    ```

5. 部署测试容器，确认它持续输出 `hello-from-pod`。

    ```bash
    kubectl apply -f source.yaml
    kubectl -n lc-docs rollout status deployment/lc-docs-source --timeout=180s
    kubectl -n lc-docs logs deployment/lc-docs-source --tail=3
    ```

6. 等待容器发现和批量输出，查看采集结果。首次输出可能需要几十秒。

    ```bash
    kubectl -n lc-docs logs -l app=lc-docs-collector --tail=100 | grep -F 'hello-from-pod'
    ```

    输出中应包含 `"message":"hello-from-pod"`。若没有输出，先运行 `kubectl -n lc-docs get pods -o wide`，确认测试 Pod 所在节点有就绪的采集器，再检查运行时套接字、日志目录和标签。

    示例通过 `docker_file_cache_path` 将容器发现缓存与采集检查点放在同一个 `data` 卷。`emptyDir` 只在当前 Pod 生命周期内保留。生产环境如需在 Pod 重建后恢复采集，请为每个节点单独持久化该目录，避免多个实例共用一份检查点。

    仅当 `lc-docs` 为本次新建且只含测试资源时，执行以下清理命令。

    ```bash
    kubectl delete namespace lc-docs
    ```

## 采集模板

参见[采集配置](../configuration/collection-config.md)、[容器标准输出](../plugins/input/native/input-container-stdio.md)和[容器内文件采集](../plugins/input/native/input-file.md)。
