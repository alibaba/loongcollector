# Container filter parameters

[Chinese version](container_filter.md)

Set these options in `ContainerFilters` in the collection configuration. A container must satisfy all configured options. For each include map, a match on any key-value pair satisfies that option. For an exclude map, a match on any pair excludes the container. Omitted options do not affect the result. Kubernetes pause containers are skipped.

Name filters use regular expression searches. Anchor a pattern with `^` and `$` to match the entire name. Label and environment variable keys must match exactly. The following rules apply to their values.

- An empty string checks only for the presence of the key.
- A value starting with `^` is a regular expression. For example, `^prod` matches `production`, while `^prod$` matches only `prod`.
- All other values require an exact, case-sensitive string match.

See [ContainerDiscoveryOptions.cpp](../../container_manager/ContainerDiscoveryOptions.cpp) and [ContainerManager.cpp](../../container_manager/ContainerManager.cpp) for the implementation.

## Kubernetes name filters

### K8sNamespaceRegex

Match the pod namespace against a regular expression.

### K8sPodRegex

Match the pod name against a regular expression.

### K8sContainerRegex

Match the container name within the pod against a regular expression.

## Kubernetes label filters

### IncludeK8sLabel

Keep containers whose pod labels match any condition.

### ExcludeK8sLabel

Exclude containers whose pod labels match any condition.

## Environment variable filters

### IncludeEnv

Keep containers whose environment variables match any condition.

### ExcludeEnv

Exclude containers whose environment variables match any condition.

## Container label filters

### IncludeContainerLabel

Keep containers whose labels match any condition.

### ExcludeContainerLabel

Exclude containers whose labels match any condition.

## Test data format

The container filter tests read JSON files containing a list of containers and test case definitions.

### Test data file structure

```json
{
  "containers": [],
  "test_cases": []
}
```

### Container objects

Each container object has the following fields.

- `id` is a string that uniquely identifies the container.
- `labels` is an object containing container labels, such as `{"app": "nginx", "tier": "frontend"}`.
- `env` is an array of environment variable strings in `"KEY=VALUE"` format, such as `["APP_NAME=nginx", "TIER=frontend"]`.
- `k8s` is an optional object containing Kubernetes metadata.
  - `namespace` is the pod namespace (string).
  - `pod` is the pod name (string).
  - `container_name` is the container name (string).
  - `labels` is an object containing pod labels, such as `{"app.kubernetes.io/name": "nginx"}`.
  - `paused_container` is a boolean that identifies a pause container.

### Test case objects

Each test case has the following fields.

- `name` is a string that identifies the test scenario.
- `description` is a string describing the purpose and filter conditions of the test.
- `filters` is an object using the filter options described above. The following example matches either of two container labels.

  ```json
  {
    "IncludeContainerLabel": {
      "app": "nginx",
      "tier": "frontend"
    }
  }
  ```

- `expected_matched_ids` is an array of container ID strings used to verify the result.

### Example

```json
{
  "containers": [
    {
      "id": "nginx-frontend",
      "labels": {
        "app": "nginx",
        "tier": "frontend"
      },
      "env": ["APP_NAME=nginx", "TIER=frontend"],
      "k8s": {
        "namespace": "default",
        "pod": "nginx-pod-123",
        "container_name": "nginx",
        "labels": {
          "app.kubernetes.io/name": "nginx"
        },
        "paused_container": false
      }
    },
    {
      "id": "nginx-backend",
      "labels": {"app": "nginx", "tier": "backend"},
      "env": []
    }
  ],
  "test_cases": [
    {
      "name": "combined_container_filters",
      "description": "Match app=nginx or tier=frontend",
      "filters": {
        "IncludeContainerLabel": {
          "app": "nginx",
          "tier": "frontend"
        }
      },
      "expected_matched_ids": ["nginx-frontend", "nginx-backend"]
    }
  ]
}
```

## Complete list of test cases

[ContainerManagerUnittest.cpp](ContainerManagerUnittest.cpp) reads JSON files from the [test data directory](testDataSet/ContainerManagerUnittest/). The following 59 cases are grouped by filter. The example above illustrates the OR relationship within an include map. Both containers match `app=nginx`.

### Kubernetes name filter tests

#### K8sNamespaceRegex tests

- `k8s_namespace_exact_match` uses the full namespace name `production` as a search pattern.
- `k8s_namespace_regex_match` matches namespaces with `^prod.*`.
- `k8s_namespace_no_match` checks a namespace that does not match.
- `k8s_namespace_empty_filter` checks the default behavior when the namespace filter is omitted.

#### K8sPodRegex tests

- `k8s_pod_exact_match` uses a full pod name as a search pattern.
- `k8s_pod_regex_match` matches pod names with `^nginx-.*-deployment-.*`.
- `k8s_pod_partial_regex` checks a partial match on a pod name.
- `k8s_pod_no_match` checks a pod name that does not match.
- `k8s_pod_substring_regex` matches a substring in the pod name.
- `k8s_pod_negative_lookahead` uses `^nginx-(?!web).*` to exclude pod names starting with `nginx-web`.

#### K8sContainerRegex tests

- `k8s_container_exact_match` uses the full container name `nginx-main` as a search pattern.
- `k8s_container_regex_match` checks a name pattern such as `^nginx-.*`.
- `k8s_container_multiple_match` matches multiple container names with `.*-main$`.

### Kubernetes label filter tests

#### IncludeK8sLabel tests

- `include_k8s_label_exact_match` checks an exact pod label match.
- `include_k8s_label_key_only` uses an empty value to check whether a label key exists.
- `include_k8s_label_regex_value` uses a regular expression starting with ^ to match label values.
- `include_k8s_label_multiple_conditions` combines label conditions with OR.
- `include_k8s_label_partial_match` matches version labels with `^1\..*`.
- `include_k8s_label_no_labels` checks that the missing pod label key `nonexistent.label` matches nothing.

#### ExcludeK8sLabel tests

- `exclude_k8s_label_exact_match` excludes pods with a specific label.
- `exclude_k8s_label_key_only` uses an empty value to exclude pods that have the specified key.
- `exclude_k8s_label_regex_value` excludes pods with a label value matching a regular expression.
- `exclude_k8s_label_multiple_conditions` combines exclusion conditions with OR.
- `exclude_k8s_label_combined_with_include` combines include and exclude rules on pod labels.

### Environment variable filter tests

#### IncludeEnv tests

- `include_env_exact_match` checks an exact environment variable match.
- `include_env_key_only` uses an empty value to check whether an environment variable exists.
- `include_env_regex_value` uses a regular expression starting with ^ to match environment variable values.
- `include_env_multiple_variables` combines environment variable conditions with OR.
- `include_env_case_sensitive` checks that the name `environment` does not match `ENVIRONMENT`.
- `include_env_special_characters` matches an environment variable containing special characters.

#### ExcludeEnv tests

- `exclude_env_exact_match` excludes containers with a specific environment variable value.
- `exclude_env_key_only` excludes containers that define the specified environment variable.
- `exclude_env_regex_value` excludes containers whose environment variable value matches a regular expression.
- `exclude_env_multiple_conditions` combines several environment variable exclusion conditions.
- `exclude_env_combined_with_include` combines include and exclude rules on environment variables.

### Container label filter tests

#### IncludeContainerLabel tests

- `include_container_label_exact_match` checks an exact container label match.
- `include_container_label_key_only` uses an empty value to check whether a container label key exists.
- `include_container_label_regex_value` uses a regular expression starting with ^ to match container label values.
- `include_container_label_multiple_labels` combines container label conditions with OR.
- `include_container_label_numeric_values` matches the string `6379` in the `port` label.
- `include_container_label_empty_labels` checks that the missing container label key `nonexistent` matches nothing.

#### ExcludeContainerLabel tests

- `exclude_container_label_exact_match` excludes containers with a specific label.
- `exclude_container_label_key_only` excludes containers that have the specified label key.
- `exclude_container_label_regex_value` excludes containers with a label value matching a regular expression.
- `exclude_container_label_multiple_conditions` combines multiple container label exclusion conditions.
- `exclude_container_label_combined_with_include` combines include and exclude rules on container labels.

### Combined filter tests

- `combined_k8s_filters` combines namespace, pod name, and container name filters.
- `combined_label_filters` combines pod and container label filters.
- `combined_env_and_label_filters` combines environment variable and label filters.
- `all_filters_combined` combines namespace, pod label, container label, and environment variable filters.
- `complex_regex_filters` combines multiple regular expressions.
- `mixed_include_exclude_filters` mixes include and exclude filters.

### Boundary and error cases

- `empty_value_matching` checks that an empty value does not match a missing key.
- `regex_patterns_edge_cases` uses start and end anchors in a pod name pattern.
- `case_sensitivity_tests` checks case sensitivity.
- `special_characters_in_filters` checks the handling of special characters in filters.
- `maximum_conditions_test` verifies that a map with many key-value pairs selects the expected container.
- `conflicting_filters_test` checks conflicting filter conditions.
- `null_undefined_values` verifies that an empty include map imposes no restrictions on container labels.
