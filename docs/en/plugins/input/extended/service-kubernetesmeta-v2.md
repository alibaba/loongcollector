# Kubernetes metadata

## Overview

`service_kubernetes_meta` periodically collects metadata and relationships for built-in Kubernetes resources such as pods and deployments. Use **`CustomResources`** to collect third-party custom resources (CRs) such as Argo Workflows and generate entity and relationship logs. An HTTP query API supports indexed lookups by pod IP, host IP and other keys.

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | — | — |

## Stability

[Beta](../../stability-level.md)

## Recommended version

* Use LoongCollector v3.0.5 or later.

## Kubernetes API compatibility

At startup, the plugin uses the discovery API to find available CronJob and Ingress versions. It prefers stable APIs.

* For CronJobs, the plugin prefers `batch/v1` on Kubernetes 1.21 and later and falls back to `batch/v1beta1` on earlier versions.
* For Ingress, the plugin prefers `networking.k8s.io/v1` on Kubernetes 1.19 and later and falls back to `extensions/v1beta1` on earlier versions.
* The current release retains both beta fallbacks. The Kubernetes Go client upgrade did not introduce a new LoongCollector version cutoff for these APIs.
* If neither API version is available, the log reports both discovery failures. Check the cluster version, enabled APIs and RBAC permissions.

The current Kubernetes Go client version is `v0.35.3`. It provides both the beta types and informers. Falling back to a beta API does not downgrade the Go dependency.

## Configuration parameters

Run a separate single-replica collector for cluster-wide metadata. Set `DEPLOY_MODE=singleton` and `ENABLE_KUBERNETES_META=true`. The collector must be able to reach the Kubernetes API. To prevent duplicates, keep this configuration out of the per-node logging DaemonSet.

Entity switches are off by default. To emit a relationship record, enable both endpoint resource types and specify a nonempty relationship name. For example, `Deployment2Pod: contains` also requires `Deployment: true` and `Pod: true`. For `Cluster2...` relationships, enable only the destination resource.

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required, no default | Set to `service_kubernetes_meta`. |
| Interval | int, 60 | Refresh interval in seconds. Use a positive number. The `__keep_alive_seconds__` field in each record is twice this interval. |
| EventBufferSize | int, 10000 | Base buffer capacity per registered resource type. Total capacity scales with the number of types. |
| MaxBufferSize | int, 200000 | Upper limit on the scaled buffer capacity. |
| DrainBatchSize | int, 2000 | Maximum events removed from the queue per batch. For each of the three buffer settings, a value below 1 selects its default. |
| Pod | bool, `false` | Collect Pod metadata. |
| Container | bool, `false` | Generate a separate entity record for each regular container in a pod. Also enable `Pod`. |
| Node | bool, `false` | Collect Node metadata. |
| Service | bool, `false` | Collect Service metadata. |
| Deployment | bool, `false` | Collect Deployment metadata.
| ReplicaSet | bool, `false` | Collect ReplicaSet metadata. |
| DaemonSet | bool, `false` | Collect DaemonSet metadata. |
| StatefulSet | bool, `false` | Collect StatefulSet metadata. |
| Configmap | bool, `false` | Collect ConfigMap metadata. |
| Job | bool, `false` | Collect Job metadata. |
| CronJob | bool, `false` | Collect CronJob metadata. |
| Namespace | bool, `false` | Collect Namespace metadata. |
| PersistentVolume | bool, `false` | Collect PersistentVolume metadata. |
| PersistentVolumeClaim | bool, `false` | Collect PersistentVolumeClaim metadata. |
| StorageClass | bool, `false` | Collect StorageClass metadata. |
| Ingress | bool, `false` | Collect Ingress metadata. |
| EnableLabels | bool, `false` | Collect labels from built-in Kubernetes resources. |
| EnableAnnotations | bool, `false` | Collect annotations from **built-in** resources. |
| CustomResources | []object, optional | Collect third-party CRs with dynamic informers and generate relationships. See **Third-party custom resources (CustomResources)** and **Kubernetes RBAC permissions** below. |
| Node2Pod | string, empty | Name of the relationship from Node to Pod. |
| Deployment2Pod | string, empty | Name of the relationship from Deployment to Pod. |
| ReplicaSet2Pod | string, empty | Name of the relationship from ReplicaSet to Pod. |
| Deployment2ReplicaSet | string, empty | Name of the relationship from Deployment to ReplicaSet. |
| StatefulSet2Pod | string, empty | Name of the relationship from StatefulSet to Pod. |
| DaemonSet2Pod | string, empty | Name of the relationship from DaemonSet to Pod. |
| Service2Pod | string, empty | Name of the relationship from Service to Pod. |
| Pod2ConfigMap | string, empty | Name of the relationship from Pod to ConfigMap. Enable both `Pod` and `Configmap`. |
| Pod2Container | string, empty | Name of the relationship from Pod to Container. |
| CronJob2Job | string, empty | Name of the relationship from CronJob to Job. |
| Job2Pod | string, empty | Name of the relationship from Job to Pod. |
| Ingress2Service | string, empty | Name of the relationship from Ingress to Service. |
| Pod2PersistentVolumeClaim | string, empty | Name of the relationship from Pod to PersistentVolumeClaim. |
| Namespace2Pod | string, empty | Name of the relationship from Namespace to Pod. |
| Namespace2Service | string, empty | Name of the relationship from Namespace to Service. |
| Namespace2Deployment | string, empty | Name of the relationship from Namespace to Deployment. |
| Namespace2DaemonSet | string, empty | Name of the relationship from Namespace to DaemonSet. |
| Namespace2StatefulSet | string, empty | Name of the relationship from Namespace to StatefulSet. |
| Namespace2Configmap | string, empty | Name of the relationship from Namespace to ConfigMap. |
| Namespace2Job | string, empty | Name of the relationship from Namespace to Job. |
| Namespace2CronJob | string, empty | Name of the relationship from Namespace to CronJob. |
| Namespace2PersistentVolumeClaim | string, empty | Name of the relationship from Namespace to PersistentVolumeClaim. |
| Namespace2Ingress | string, empty | Name of the relationship from Namespace to Ingress. |
| Cluster2Namespace | string, empty | Name of the relationship from Cluster to Namespace. |
| Cluster2Node | string, empty | Name of the relationship from Cluster to Node. |
| Cluster2PersistentVolume | string, empty | Name of the relationship from Cluster to PersistentVolume. |
| Cluster2StorageClass | string, empty | Name of the relationship from Cluster to StorageClass. |

## Kubernetes RBAC permissions

Informers for built-in and custom resources read across namespaces. Use a dedicated ServiceAccount and grant the required permissions through a ClusterRole and ClusterRoleBinding. A Role bound in one namespace cannot authorize cluster-wide watches. For an external collector, grant equivalent permissions to the identity in the kubeconfig.

### Common errors

If a dynamic informer cannot `list/watch` a CR, you may see the following message.

`cannot list resource "workflows" in API group "argoproj.io" ... User "system:serviceaccount:..." cannot list ...`

Check that the ServiceAccount can read the plural resource name in the correct API group. Informers for built-in and custom resources stop watching a resource after three consecutive unrecoverable errors such as failed authentication, insufficient permissions or a missing resource. Startup discovery can also fail if the CRD is missing. After resolving the issue, restart the collector if the watch has stopped.

### Built-in resources

Add the following entries under `rules` in the ClusterRole. Retain only permissions needed for enabled resources and their relationships. For example, the pod example at the end of this page needs only `pods`. The `Deployment2Pod` relationship goes through a ReplicaSet and also requires access to `replicasets`. For older clusters using `extensions/v1beta1`, grant access to `ingresses` in the `extensions` group as well.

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

### Custom resource example with Argo Workflows

To collect `Workflow` resources from `argoproj.io/v1alpha1` (plural **`workflows`**), add the following entry to `rules` in the **ClusterRole**. Merge it into an existing role if appropriate.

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

* **`resources`** must match **`spec.names.plural`** in the CRD. Verify it with `kubectl api-resources --api-group=argoproj.io`.
* Use a **ClusterRoleBinding** to grant the collector's ServiceAccount `list/watch` access across all namespaces. Workflows are typically namespaced resources.
* To collect other CRs in the same API group, such as `workflowtemplates`, add their plural names to `resources`.
* Avoid granting access to an entire API group with `resources: ["*"]` in production unless explicitly required by your operations policy.

Start the collector after granting permissions. If the informer has already stopped, restart the collector.

## Third-party custom resources (CustomResources)

`CustomResources` is an array. Each entry identifies one CR type by **GVR and Kind** and uses a dynamic client to watch it. You can emit entity logs and **CR → Pod** and **Namespace → CR** relationships.

Both caches implement `MetaCache` and use `DeferredDeletionMetaStore`. When investigating missing data, distinguish cache initialization from the start of the watch.

### Comparing built-in and custom resource caches

| Aspect | `k8sMetaCache` (built-in resources) | `crUnifiedCache` (CustomResources) |
|------|---------------------------|-------------------------------------|
| **Kubernetes client** | `kubernetes.Clientset` | `dynamic.Interface` (`dynamic.NewForConfig`) |
| **Informer** | `informers.SharedInformerFactory` and a typed informer for each resource | `dynamicinformer.DynamicSharedInformerFactory` + `ForResource(GVR).Informer()` |
| **Resource identifier** | Internal `resourceType` constants and `getFactoryInformer` branches | `schema.GroupVersionResource` (GVR). The `resourceType` usually comes from the configured `EntityType`. |
| **Object representation** | Concrete API types such as `*v1.Pod`, processed by `preProcess` and related functions | `*unstructured.Unstructured` objects handled by `trimmedCRCopyFromInformer` |
| **REST and content negotiation** | Uses the clientset configuration from `MetaManager`, including Protobuf settings | `restConfigForDynamicClient` selects **JSON for the dynamic client**. The clientset can use Protobuf. |
| **When watches start** | `ensureWatchStarted` starts a watch on demand when the collector registers a cache needed for an entity or relationship | `EnsureWatchStarted` starts a dynamic watch after REST client configuration |
| **`watch` method** | Implements the factory, event handling, `WaitForCacheSync` and related operations | No-op. The logic resides in `EnsureWatchStarted`. |
| **Indexes** | `getIdxRules(resourceType)`, for example for host IP | CR-specific rules such as `generateCommonKey` |
| **Reducing object size** | Resource-specific `preProcess` | For example, `buildTrimmedCRCopy` trims `spec`, `managedFields` and other fields |
| **Initialization** | `init(clientset)` sets the client and starts the store. Some resource watches may still be inactive after initialization. | Prepares the client first and starts the corresponding informer after the custom resource is registered. |

Each entry needs nonempty `APIGroup`, `APIVersion`, `Resource`, `Kind` and `EntityType` values. The plugin warns and skips entries missing required fields. Duplicate `EntityType` values among valid entries prevent startup.

### Entry fields

| Field | Type | Description |
| - | - | - |
| EntityType | string, required | Used for cache indexing and entity IDs. Use a distinct name for each custom resource and avoid conflicts with built-in resources. With the default domain, `argo.workflow` appears as `k8s.argo.workflow` in the output. |
| APIGroup | string, required | CRD API group, for example `argoproj.io`. |
| APIVersion | string, required | Version, for example `v1alpha1`. |
| Resource | string, required | **Plural** resource name such as `workflows`. It must match `kubectl api-resources` and `spec.names.plural` in the CRD. |
| Kind | string, required | Kubernetes **Kind** such as `Workflow`. Used to match `ownerReferences` and populate `kind` in entity logs. |
| CollectEntity | bool, `false` | Emit entity records for this custom resource. |
| PodLink | object, optional | Configure this field to generate **CR → Pod** relationships. Enable **Pod** and also specify **`Entity2PodRelation`**. |
| Entity2PodRelation | string, optional | The **`__relation_type__`** value in entity_link for the CR-to-pod relationship. Takes effect when both this field and `PodLink` are nonempty. |
| Namespace2EntityRelation | string, optional | The **`__relation_type__`** value in entity_link for the namespace-to-CR relationship. Requires **`CollectEntity: true`**, top-level **`Namespace: true`** and a nonempty value here. Applies only to **namespaced** CRs. Cluster-scoped CRs are skipped. |
| EnableLabels | bool | When true, export **all** labels independently of the top-level `EnableLabels`. Off by default. |
| EnableAnnotations | bool | When true, export **all** annotations independently of the top-level `EnableAnnotations`. Off by default. |

**PodLink** fields

| Field | Description |
| - | - |
| OwnerKind | Match `ownerReferences[].kind` on the pod. Defaults to the entry's `Kind`. |
| OwnerAPIGroupContains | Match a substring in `ownerReferences[].apiVersion`. Defaults to the entry's `APIGroup` when empty. |
| PodLabelKey | Fallback label when no owner matches, for example `workflows.argoproj.io/workflow` for Argo. |

### Argo Workflow configuration example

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

Install the Workflow CRD in the cluster and grant read access to `workflows`, `pods` and `namespaces`. Use a pod with a Workflow owner reference or the corresponding label. Verify the Workflow entity, the Workflow-to-pod relationship and the namespace-to-Workflow relationship in the output.

`PersistentVolume` and `StorageClass` are cluster-scoped resources. Use `Cluster2PersistentVolume` and `Cluster2StorageClass`. The current implementation ignores `Namespace2PersistentVolume` and `Namespace2StorageClass`.

## Environment variables

| Environment variables | Default | Purpose |
| --- | --- | --- |
| DEPLOY_MODE | `daemonset` | Set to `singleton` for this plugin. |
| ENABLE_KUBERNETES_META | `false` | Set to `true` to enable the metadata manager in singleton mode. |
| KUBERNETES_METADATA_PORT | `9000` | HTTP port for metadata queries. Defaults to 9000 if unset or not an integer. |
| GLOBAL_CLUSTER_ID | Empty | Cluster ID used to generate entity IDs. Assign a stable, unique value to each cluster in a multicluster deployment. |
| GLOBAL_CLUSTER_NAME | Empty | Cluster name. |
| GLOBAL_CLUSTER_REGION | Empty | Cluster region. |
| GLOBAL_CLUSTER_TYPE | `k8s` | Prefix for the entity domain and entity type. |

**Network access**. The metadata manager starts the [HTTP query service](https://github.com/alibaba/loongcollector/blob/main/pkg/helper/k8smeta/k8s_meta_http_server.go) even if no port is specified. It listens on all interfaces and has no built-in authentication. Restrict access through network policies or a firewall and avoid public exposure. Queries return HTTP 503 until the manager is ready. Responses can contain pod labels and literal environment variable values from container specifications. Disabling `EnableLabels` or `EnableAnnotations` for entity output does not hide these values.

When using the [network observability plugin](../native/input-network-observer.md), align the client and server ports. For example, create a Kubernetes Service named `loongcollector-singleton` in the collector's namespace, map `port: 8899` to `targetPort: 9000` and restrict allowed sources. Alternatively, adjust the client and server ports directly. To look up a pod's owning Deployment, enable both `Pod` and `ReplicaSet` and grant the corresponding permissions. Queries by Service IP also require `Service`.

## Examples

In an isolated test cluster, grant the collector permission to read pods and set `DEPLOY_MODE=singleton`, `ENABLE_KUBERNETES_META=true` and `GLOBAL_CLUSTER_ID=test-docs`. This configuration emits pod labels and annotations for the entire cluster. These may contain application information. Restrict access to the output and disable both settings in production unless needed.

* Collection configuration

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

* Sample output fields

Look for records with `__entity_type__` set to `k8s.pod` on the collector's stdout. Check the namespace and pod name. After changing a label or annotation, check the corresponding JSON string in subsequent records. The default refresh interval is 60 seconds, so `__keep_alive_seconds__` in the following example is `120`.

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
