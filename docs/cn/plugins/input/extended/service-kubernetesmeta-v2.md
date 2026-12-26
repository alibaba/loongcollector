# Kubernetes 元数据采集

## 简介

`service_kubernetes_meta` 定时采集 Kubernetes 元数据，包括 Pod、Deployment 等内置资源及其关系；可通过 **`CustomResources`** 扩展采集第三方 CR（如 Argo Workflow），并生成对应实体与链路日志。提供 HTTP 查询接口，支持通过 Pod IP、Host IP 等索引快速查询元数据。

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## 版本

[Beta](../../stability-level.md)

## 版本说明

* 推荐版本：LoongCollector v3.0.5 及以上

## Kubernetes API 兼容性

插件启动时会通过 discovery API 探测 CronJob 和 Ingress 可用的 API 版本，并优先使用稳定版 API：

* Kubernetes 1.21 及以上优先使用 `batch/v1` CronJob；更早版本自动回退到 `batch/v1beta1`。
* Kubernetes 1.19 及以上优先使用 `networking.k8s.io/v1` Ingress；更早版本自动回退到 `extensions/v1beta1`。
* 当前版本仍保留上述 beta API 回退能力，没有因 Kubernetes Go 客户端升级而设置新的 LoongCollector 兼容性截止版本。
* 当稳定版和 beta API 均不可用时，日志会同时记录探测失败信息，便于检查集群版本、API 启用状态和 RBAC 权限。

Kubernetes Go 客户端当前为 `v0.35.3`。beta API 类型及 informer 由同一版本客户端提供，发生回退时不会降级 Go 依赖。

## 配置参数

使用单独的单副本实例采集整个集群的元数据，并设置 `DEPLOY_MODE=singleton` 和 `ENABLE_KUBERNETES_META=true`。采集器必须能访问 Kubernetes API。请勿在每个节点的日志采集 DaemonSet 中都启用该配置，以免重复采集。

实体开关默认关闭。要生成关系记录，请同时开启关系两端的资源开关并指定非空的关系名。例如，`Deployment2Pod: contains` 还需要 `Deployment: true` 和 `Pod: true`。`Cluster2...` 关系只需开启目标资源。

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，无默认值（必填） | 插件类型，固定为 `service_kubernetes_meta`。 |
| Interval | int，60 | 刷新间隔，单位为秒。请使用正数。记录中的 `__keep_alive_seconds__` 为该值的两倍。 |
| EventBufferSize | int，10000 | 每种已注册资源类型对应的基础缓冲容量。总容量按资源类型数放大。 |
| MaxBufferSize | int，200000 | 放大后的缓冲容量上限。 |
| DrainBatchSize | int，2000 | 单批从队列中取出的最大事件数。三个缓冲参数小于 1 时分别回退到默认值。 |
| Pod | bool，`false` | 是否采集 Pod 元数据。 |
| Container | bool，`false` | 是否从 Pod 中为普通容器生成独立的实体记录。需同时开启 `Pod`。 |
| Node | bool，`false` | 是否采集 Node 元数据。 |
| Service | bool，`false` | 是否采集 Service 元数据。 |
| Deployment | bool，`false` | 是否采集 Deployment 元数据。
| ReplicaSet | bool，`false` | 是否采集 ReplicaSet 元数据。 |
| DaemonSet | bool，`false` | 是否采集 DaemonSet 元数据。 |
| StatefulSet | bool，`false` | 是否采集 StatefulSet 元数据。 |
| Configmap | bool，`false` | 是否采集 ConfigMap 元数据。 |
| Job | bool，`false` | 是否采集 Job 元数据。 |
| CronJob | bool，`false` | 是否采集 CronJob 元数据。 |
| Namespace | bool，`false` | 是否采集 Namespace 元数据。 |
| PersistentVolume | bool，`false` | 是否采集 PersistentVolume 元数据。 |
| PersistentVolumeClaim | bool，`false` | 是否采集 PersistentVolumeClaim 元数据。 |
| StorageClass | bool，`false` | 是否采集 StorageClass 元数据。 |
| Ingress | bool，`false` | 是否采集 Ingress 元数据。 |
| EnableLabels | bool，`false` | 是否采集内置 Kubernetes 资源的标签（Labels）。 |
| EnableAnnotations | bool，`false` | 是否采集**内置**资源的注解（Annotations）。 |
| CustomResources | []object，可选 | 第三方 CR（动态 Informer）采集与链路，见下文「**第三方自定义资源（CustomResources）**」与「**Kubernetes RBAC 权限**」。 |
| Node2Pod | string，空 | Node 到 Pod 的关系名。 |
| Deployment2Pod | string，空 | Deployment 到 Pod 的关系名。 |
| ReplicaSet2Pod | string，空 | ReplicaSet 到 Pod 的关系名。 |
| Deployment2ReplicaSet | string，空 | Deployment 到 ReplicaSet 的关系名。 |
| StatefulSet2Pod | string，空 | StatefulSet 到 Pod 的关系名。 |
| DaemonSet2Pod | string，空 | DaemonSet 到 Pod 的关系名。 |
| Service2Pod | string，空 | Service 到 Pod 的关系名。 |
| Pod2ConfigMap | string，空 | Pod 到 ConfigMap 的关系名。需同时启用 `Pod` 和 `Configmap`。 |
| Pod2Container | string，空 | Pod 到 Container 的关系名。 |
| CronJob2Job | string，空 | CronJob 到 Job 的关系名。 |
| Job2Pod | string，空 | Job 到 Pod 的关系名。 |
| Ingress2Service | string，空 | Ingress 到 Service 的关系名。 |
| Pod2PersistentVolumeClaim | string，空 | Pod 到 PersistentVolumeClaim 的关系名。 |
| Namespace2Pod | string，空 | Namespace 到 Pod 的关系名。 |
| Namespace2Service | string，空 | Namespace 到 Service 的关系名。 |
| Namespace2Deployment | string，空 | Namespace 到 Deployment 的关系名。 |
| Namespace2DaemonSet | string，空 | Namespace 到 DaemonSet 的关系名。 |
| Namespace2StatefulSet | string，空 | Namespace 到 StatefulSet 的关系名。 |
| Namespace2Configmap | string，空 | Namespace 到 ConfigMap 的关系名。 |
| Namespace2Job | string，空 | Namespace 到 Job 的关系名。 |
| Namespace2CronJob | string，空 | Namespace 到 CronJob 的关系名。 |
| Namespace2PersistentVolumeClaim | string，空 | Namespace 到 PersistentVolumeClaim 的关系名。 |
| Namespace2Ingress | string，空 | Namespace 到 Ingress 的关系名。 |
| Cluster2Namespace | string，空 | Cluster 到 Namespace 的关系名。 |
| Cluster2Node | string，空 | Cluster 到 Node 的关系名。 |
| Cluster2PersistentVolume | string，空 | Cluster 到 PersistentVolume 的关系名。 |
| Cluster2StorageClass | string，空 | Cluster 到 StorageClass 的关系名。 |

## Kubernetes RBAC 权限

内置资源和自定义资源的监听器都会跨命名空间读取数据。为采集器使用独立的 ServiceAccount，通过 ClusterRole 和 ClusterRoleBinding 授予所需权限。仅在一个命名空间绑定 Role 无法满足集群范围的监听。集群外运行时，请给 kubeconfig 中的身份授予等效权限。

### 常见错误

动态 Informer 对 CR `list/watch` 失败时，日志中可能出现类似：

`cannot list resource "workflows" in API group "argoproj.io" ... User "system:serviceaccount:..." cannot list ...`

检查 ServiceAccount 是否有权读取对应 API 组下的复数资源名。内置资源和自定义资源的监听器连续 3 次遇到鉴权失败、权限不足或资源不存在等不可恢复错误后，会停止监听该资源。自定义资源启动时的 API 探测也可能因 CRD 未安装而失败。排除故障后，如果监听已停止，请重启采集器。

### 内置资源

下列片段放在 ClusterRole 的 `rules` 下。只保留已启用资源及其关系所需的权限。例如，本文末尾的 Pod 示例只需 `pods` 权限。`Deployment2Pod` 需要通过 ReplicaSet 建立关联，请一并授权 `replicasets`。使用 `extensions/v1beta1` 的旧集群还需为 `extensions` 组的 `ingresses` 授权。

```yaml
  - apiGroups: [""]
    resources: [pods, nodes, services, namespaces, configmaps, persistentvolumes, persistentvolumeclaims]
    verbs: [get, list, watch]
  - apiGroups: [apps]
    resources: [daemonsets, deployments, replicasets, statefulsets]
    verbs: [get, list, watch]
  - apiGroups: [batch]
    resources: [cronjobs, jobs]
    verbs: [get, list, watch]
  - apiGroups: [networking.k8s.io]
    resources: [ingresses]
    verbs: [get, list, watch]
  - apiGroups: [storage.k8s.io]
    resources: [storageclasses]
    verbs: [get, list, watch]
```

### 自定义资源示例：Argo Workflow

采集 `argoproj.io/v1alpha1` 的 `Workflow`（复数资源名 **`workflows`**）时，在 **ClusterRole** 的 `rules` 中增加（按需合并到现有角色）：

```yaml
  - apiGroups:
      - argoproj.io
    resources:
      - workflows
    verbs:
      - get
      - list
      - watch
```

* **`resources`** 须为 CRD 中 **`spec.names.plural`**，可用 `kubectl api-resources --api-group=argoproj.io` 核对。
* 使用 **ClusterRoleBinding** 绑定到运行采集的 ServiceAccount 时，可在全命名空间内 `list/watch` 该资源（Workflow 一般为命名空间作用域资源）。
* 若还需采集同组其他 CR（如 `workflowtemplates`），在 `resources` 列表中继续追加即可。
* 不推荐在生产中用 `resources: ["*"]` 放宽整组权限，除非有明确运维规范。

配置权限后再启动采集器。若监听器此前已停止，请重启采集器。

## 第三方自定义资源（CustomResources）

`CustomResources` 为数组，每一项对应一种 CR（**GVR + Kind**），由动态客户端监听；可选生成实体日志及 **CR → Pod**、**Namespace → CR** 链路。

两类缓存都实现 `MetaCache` 接口并使用 `DeferredDeletionMetaStore`。排查数据缺失时，请区分缓存初始化和实际开始监听的时间。

### 内置缓存与 CR 缓存对比

| 维度 | `k8sMetaCache`（内置资源） | `crUnifiedCache`（CustomResources） |
|------|---------------------------|-------------------------------------|
| **K8s 客户端** | `kubernetes.Clientset` | `dynamic.Interface`（`dynamic.NewForConfig`） |
| **Informer** | `informers.SharedInformerFactory` + 各资源 Typed Informer | `dynamicinformer.DynamicSharedInformerFactory` + `ForResource(GVR).Informer()` |
| **资源标识** | 内部 `resourceType` 常量 + `getFactoryInformer` 分支 | `schema.GroupVersionResource`（GVR），`resourceType` 多为配置中的 `EntityType` |
| **对象形态** | 具体 API 类型（如 `*v1.Pod`），经 `preProcess` 等处理 | 统一 `*unstructured.Unstructured`，`trimmedCRCopyFromInformer` |
| **REST / 内容协商** | 跟随 `MetaManager` 为 clientset 设置的配置（含 protobuf 等） | `restConfigForDynamicClient`：**Dynamic 使用 JSON**，与 clientset 的 protobuf 区分 |
| **何时开始监听** | 注册实体或关系所需的缓存时，`ensureWatchStarted` 按需启动监听 | 配置 REST 客户端后，`EnsureWatchStarted` 启动动态监听 |
| **`watch` 方法** | 完整实现（factory、事件、`WaitForCacheSync` 等） | 空实现；逻辑在 `EnsureWatchStarted` 内 |
| **索引** | `getIdxRules(resourceType)`（如 Host IP 等） | `generateCommonKey` 等 CR 侧规则 |
| **体积优化** | 按资源类型的 `preProcess` | 如 `buildTrimmedCRCopy`（裁剪 `spec`、`managedFields` 等） |
| **初始化** | `init(clientset)` 设置客户端并启动存储。初始化完成不表示所有资源的监听都已启动 | 先准备客户端，注册自定义资源后再启动对应的 Informer |

每个条目都要提供非空的 `APIGroup`、`APIVersion`、`Resource`、`Kind` 和 `EntityType`。缺少必填字段时，插件会告警并跳过该条目。有效条目的 `EntityType` 重复时，插件启动失败。

### 子项字段

| 字段 | 类型 | 说明 |
| - | - | - |
| EntityType | string，必填 | 用于索引缓存和生成实体 ID。使用不同的名称区分各项自定义资源，避免与内置资源重复。默认域下，`argo.workflow` 在输出中显示为 `k8s.argo.workflow`。 |
| APIGroup | string，必填 | CRD 的 API 组，如 `argoproj.io`。 |
| APIVersion | string，必填 | 版本，如 `v1alpha1`。 |
| Resource | string，必填 | **复数**资源名，如 `workflows`（与 `kubectl api-resources` / CRD `spec.names.plural` 一致）。 |
| Kind | string，必填 | Kubernetes **Kind**，如 `Workflow`；用于 `ownerReferences` 匹配及实体日志中的 `kind` 等。 |
| CollectEntity | bool，`false` | 是否输出该自定义资源的实体记录。 |
| PodLink | object，可选 | 配置后，在开启 **Pod** 的前提下可生成 **CR → Pod** 链路；需同时配置 **`Entity2PodRelation`**。 |
| Entity2PodRelation | string，可选 | entity_link 中 **`__relation_type__`**（CR 与 Pod 之间的业务关系名）；与 `PodLink` 同时非空时生效。 |
| Namespace2EntityRelation | string，可选 | entity_link 中 **`__relation_type__`**（Namespace 与该 CR）；需 **`CollectEntity: true`**、顶层 **`Namespace: true`** 且本字段非空；仅**有命名空间**的 CR 会生成（集群级 CR 跳过）。 |
| EnableLabels | bool | 为 true 时导出**全部** labels；不受顶层 `EnableLabels` 影响。默认不导出。 |
| EnableAnnotations | bool | 为 true 时导出**全部** annotations；不受顶层 `EnableAnnotations` 影响。默认不导出。 |

**PodLink** 子字段：

| 字段 | 说明 |
| - | - |
| OwnerKind | 匹配 Pod 的 `ownerReferences[].kind`，默认使用配置项的 `Kind`。 |
| OwnerAPIGroupContains | 与 `ownerReferences[].apiVersion` 做子串匹配；空则默认使用条目的 `APIGroup`。 |
| PodLabelKey | 无匹配 owner 时的回退标签，如 Argo 的 `workflows.argoproj.io/workflow`。 |

### 配置示例：Argo Workflow

```yaml
enable: true
inputs:
  - Type: service_kubernetes_meta
    Interval: 600
    Namespace: true
    Pod: true
    CustomResources:
      - APIGroup: argoproj.io
        APIVersion: v1alpha1
        Resource: workflows
        Kind: Workflow
        EntityType: argo.workflow
        CollectEntity: true
        Entity2PodRelation: contains
        Namespace2EntityRelation: contains
        PodLink:
          OwnerKind: Workflow
          OwnerAPIGroupContains: argoproj.io
          PodLabelKey: workflows.argoproj.io/workflow
        EnableLabels: false
        EnableAnnotations: false
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

此示例需要集群中已有 Workflow CRD，并授予 `workflows`、`pods` 和 `namespaces` 的读取权限。使用带有 Workflow 所有者引用或对应标签的 Pod，检查输出中是否存在 Workflow 实体、Workflow 到 Pod 的关系和 Namespace 到 Workflow 的关系。

`PersistentVolume` 和 `StorageClass` 属于集群级资源。请使用 `Cluster2PersistentVolume` 和 `Cluster2StorageClass`，当前实现不使用 `Namespace2PersistentVolume` 和 `Namespace2StorageClass`。

## 环境变量

| 环境变量 | 默认值 | 作用 |
| --- | --- | --- |
| DEPLOY_MODE | `daemonset` | 使用本插件时设置为 `singleton`。 |
| ENABLE_KUBERNETES_META | `false` | 设为 `true`，与单例部署模式一起启用元数据管理器。 |
| KUBERNETES_METADATA_PORT | `9000` | 元数据查询服务的 HTTP 端口。未设置或无法解析为整数时使用 9000。 |
| GLOBAL_CLUSTER_ID | 空 | 集群 ID，参与生成实体 ID。多集群采集时应为每个集群设置唯一且稳定的值。 |
| GLOBAL_CLUSTER_NAME | 空 | 集群名称。 |
| GLOBAL_CLUSTER_REGION | 空 | 集群所在地域。 |
| GLOBAL_CLUSTER_TYPE | `k8s` | 实体域和实体类型的前缀。 |

**网络访问限制**：元数据管理器启动时会同时启动 [HTTP 查询服务](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/k8smeta/k8s_meta_http_server.go)，即使未设置端口也是如此。该服务监听所有网络接口，未提供内置认证。请通过网络策略或防火墙限制访问，避免直接对外暴露。管理器尚未就绪时，查询会返回 HTTP 503。查询结果可能包含 Pod 标签和容器中直接填写的环境变量值。关闭实体输出的 `EnableLabels` 或 `EnableAnnotations` 不会隐藏这些信息。

配合[网络观测插件](../native/input-network-observer.md)使用时，请对齐客户端端口和服务端监听端口。例如，在采集器所在命名空间通过名为 `loongcollector-singleton` 的 Kubernetes Service 将 `port: 8899` 转发到 `targetPort: 9000`，并限制可访问来源。也可以直接修改客户端和服务端端口。查询 Deployment 归属时，请同时启用 `Pod` 和 `ReplicaSet`，并授予相应权限。通过 Service IP 查询还需要启用 `Service`。

## 样例

在隔离测试集群中，给绑定了 Pod 读取权限的采集器设置 `DEPLOY_MODE=singleton`、`ENABLE_KUBERNETES_META=true` 和 `GLOBAL_CLUSTER_ID=test-docs`。以下配置会输出整个集群的 Pod 标签和注解。它们可能包含业务信息，请限制输出端访问权限。生产环境中若不需要，请关闭这两个开关。

* 采集配置

```yaml
enable: true
inputs:
  - Type: service_kubernetes_meta
    Pod: true
    EnableLabels: true
    EnableAnnotations: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出字段节选

在采集器的标准输出中查找 `__entity_type__` 为 `k8s.pod` 的记录，并按命名空间和 Pod 名称核对。更新标签或注解后，检查后续记录中对应的 JSON 字符串。默认刷新间隔为 60 秒，所以下例中的 `__keep_alive_seconds__` 为 `120`。

```json
{
  "__method__":"Update",
  "__first_observed_time__":"1798307947",
  "__last_observed_time__":"1798307947",
  "__keep_alive_seconds__":"120",
  "__category__":"entity",
  "__domain__":"k8s",
  "__entity_id__":"e6b29c818f7c8e562e2e6823c3535bd1",
  "cluster_id":"test-docs",
  "namespace":"lc-meta-5338c10",
  "name":"lc-meta-5338c10",
  "__entity_type__":"k8s.pod",
  "labels":"{\"app\":\"lc-meta-5338c10\"}",
  "annotations":"{\"test\":\"lc-docs-meta\"}"
}
```
