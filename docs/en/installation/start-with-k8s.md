# Running on Kubernetes

## Prerequisites

Use a separate Linux test cluster and install a compatible version of `kubectl`. This example assumes that nodes run containerd with the socket at `/run/containerd/containerd.sock` and that kubelet writes logs under [`/var/log/pods`](https://kubernetes.io/docs/concepts/cluster-administration/logging/). If your nodes use different paths, update both the mounts and `CONTAINERD_SOCK_PATH`.

The example creates a namespace, ConfigMap, DaemonSet and Deployment. It uses [hostPath](https://kubernetes.io/docs/concepts/storage/volumes/#hostpath) to access the node's runtime socket, logs and process information. Even a read-only socket mount allows calls to the runtime API. Check that your cluster permits these operations and use a trusted environment.

```bash
kubectl config current-context
kubectl get nodes -o wide
```

## Image and version

This example pins `ghcr.io/alibaba/loongcollector:3.4.4`. If you choose [another image](sources/download.md), update both workload manifests. The test container uses only the shell in the image to write logs.

## Collecting Kubernetes container logs

1. Create a dedicated namespace. If the name is already in use, stop and choose a new one. Update the manifests, filters and remaining commands accordingly.

    ```bash
    kubectl create namespace lc-docs
    ```

2. Save the following as `config.yaml`. To avoid collecting the collector's own output, the configuration selects only stdout from containers named `source` in pods labeled `app=lc-docs-source` in the test namespace. The regex parser extracts the body into the `message` field.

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

3. Save the following as `collector.yaml`. The DaemonSet runs one collector on each eligible Linux node. The test stores checkpoints on an `emptyDir` volume. Deleting a pod discards its checkpoints. Give each collector instance a separate persistent directory in production.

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

4. Save the test workload as `source.yaml`.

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

5. Deploy the test container and confirm that it keeps printing `hello-from-pod`.

    ```bash
    kubectl apply -f source.yaml
    kubectl -n lc-docs rollout status deployment/lc-docs-source --timeout=180s
    kubectl -n lc-docs logs deployment/lc-docs-source --tail=3
    ```

6. Allow time for container discovery and batch output, then check the results. The first output may take tens of seconds.

    ```bash
    kubectl -n lc-docs logs -l app=lc-docs-collector --tail=100 | grep -F 'hello-from-pod'
    ```

    Look for `"message":"hello-from-pod"` in the output. If it is missing, run `kubectl -n lc-docs get pods -o wide` and check that a collector is ready on the same node as the test pod. Then verify the runtime socket, log directory and labels.

    This example sets `docker_file_cache_path` to keep the discovery cache on the same `data` volume as the checkpoints. An `emptyDir` volume lasts only for the lifetime of the pod. To resume collection after pod recreation in production, persist this directory separately on each node so instances do not share checkpoints.

    Run the cleanup command only if you created `lc-docs` for this test and it contains only these test resources.

    ```bash
    kubectl delete namespace lc-docs
    ```

## Collection templates

See [Collection configuration](../configuration/collection-config.md), [Container stdout](../plugins/input/native/input-container-stdio.md) and [Files inside containers](../plugins/input/native/input-file.md).
