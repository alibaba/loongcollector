# 容器过滤配置参数说明

[English version](container_filter.en.md)

这些选项位于采集配置的 `ContainerFilters` 内。不同选项必须同时满足。同一包含映射中任一键值对匹配即可通过该项，排除映射中任一键值对匹配就排除该容器。未配置的选项不参与筛选。Kubernetes 的 pause 容器会被跳过。

名称字段按正则表达式搜索子串。要匹配完整名称，请使用 `^` 和 `$` 限定范围。标签和环境变量的键按名称精确匹配，值按以下规则匹配。

- 空字符串仅检查键是否存在。
- 以 `^` 开头的字符串按正则表达式匹配。例如 `^prod` 可匹配 `production`，`^prod$` 只匹配 `prod`。
- 其余字符串按字面值精确匹配，区分大小写。

实现见 [ContainerDiscoveryOptions.cpp](../../container_manager/ContainerDiscoveryOptions.cpp) 和 [ContainerManager.cpp](../../container_manager/ContainerManager.cpp)。

## K8s 相关过滤参数

### K8sNamespaceRegex

对 Pod 所在的命名空间执行正则匹配。

### K8sPodRegex

对 Pod 名称执行正则匹配。

### K8sContainerRegex

对 Pod 内的容器名称执行正则匹配。

## K8s 标签过滤参数

### IncludeK8sLabel

保留 Pod 标签满足任一条件的容器。

### ExcludeK8sLabel

排除 Pod 标签满足任一条件的容器。

## 环境变量过滤参数

### IncludeEnv

保留容器环境变量满足任一条件的容器。

### ExcludeEnv

排除容器环境变量满足任一条件的容器。

## 容器标签过滤参数

### IncludeContainerLabel

保留容器标签满足任一条件的容器。

### ExcludeContainerLabel

排除容器标签满足任一条件的容器。

## 测试用例数据格式

容器过滤功能的测试使用 JSON 格式的测试数据文件，包含容器列表和测试用例配置。

### 测试数据文件结构

```json
{
  "containers": [],
  "test_cases": []
}
```

### 容器对象格式

每个容器对象包含以下字段：

- `id`: 字符串，容器的唯一标识符
- `labels`: 对象，容器的标签键值对，例如：`{"app": "nginx", "tier": "frontend"}`
- `env`: 字符串数组，容器的环境变量，格式为 `"KEY=VALUE"`，例如：`["APP_NAME=nginx", "TIER=frontend"]`
- `k8s`: 对象，K8s 相关信息（可选）
  - `namespace`: 字符串，Pod 所属的命名空间
  - `pod`: 字符串，Pod 的名称
  - `container_name`: 字符串，容器名称
  - `labels`: 对象，Pod 的标签键值对，例如：`{"app.kubernetes.io/name": "nginx"}`
  - `paused_container`: 布尔值，是否为暂停容器

### 测试用例对象格式

每个测试用例对象包含以下字段：

- `name`: 字符串，测试用例的名称，用于标识测试场景
- `description`: 字符串，测试用例的详细描述，说明测试的目的和过滤条件
- `filters`: 对象，过滤器配置，使用本文档中描述的过滤参数，例如：

  ```json
  {
    "IncludeContainerLabel": {
      "app": "nginx",
      "tier": "frontend"
    }
  }
  ```

- `expected_matched_ids`: 字符串数组，期望匹配的容器 ID 列表，用于验证过滤结果

### 示例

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

## 完整的测试用例列表

[ContainerManagerUnittest.cpp](ContainerManagerUnittest.cpp) 从[测试数据目录](testDataSet/ContainerManagerUnittest/)读取 JSON 文件。下列 59 个用例按筛选条件分组。上面的示例用于说明同一包含映射中的“或”关系，两个容器都匹配 `app=nginx`。

### K8s 相关过滤参数测试用例

#### K8sNamespaceRegex 测试用例

- `k8s_namespace_exact_match`: 用完整命名空间名称 `production` 作为搜索模式
- `k8s_namespace_regex_match`: 用 `^prod.*` 匹配命名空间
- `k8s_namespace_no_match`: 测试命名空间不匹配的情况
- `k8s_namespace_empty_filter`: 测试未配置命名空间过滤时的默认行为

#### K8sPodRegex 测试用例

- `k8s_pod_exact_match`: 用完整的 Pod 名称作为搜索模式
- `k8s_pod_regex_match`: 用 `^nginx-.*-deployment-.*` 匹配 Pod 名称
- `k8s_pod_partial_regex`: 测试 Pod 名称部分匹配正则
- `k8s_pod_no_match`: 测试 Pod 名称不匹配的情况
- `k8s_pod_substring_regex`: 匹配 Pod 名称中的子串
- `k8s_pod_negative_lookahead`: 用 `^nginx-(?!web).*` 排除以 `nginx-web` 开头的 Pod 名称

#### K8sContainerRegex 测试用例

- `k8s_container_exact_match`: 用完整容器名称 `nginx-main` 作为搜索模式
- `k8s_container_regex_match`: 测试容器名称正则匹配（如 `^nginx-.*`）
- `k8s_container_multiple_match`: 用 `.*-main$` 匹配多个容器名称

### K8s 标签过滤参数测试用例

#### IncludeK8sLabel 测试用例

- `include_k8s_label_exact_match`: 测试 Pod 标签精确匹配
- `include_k8s_label_key_only`: 测试只检查标签键存在（value 为空）
- `include_k8s_label_regex_value`: 测试标签值正则匹配（以 ^ 开头）
- `include_k8s_label_multiple_conditions`: 测试多个标签条件（OR 关系）
- `include_k8s_label_partial_match`: 用 `^1\..*` 匹配版本标签
- `include_k8s_label_no_labels`: 验证不存在的 Pod 标签键 `nonexistent.label` 不会匹配

#### ExcludeK8sLabel 测试用例

- `exclude_k8s_label_exact_match`: 测试排除特定标签的 Pod
- `exclude_k8s_label_key_only`: 测试排除包含特定键的 Pod（value 为空）
- `exclude_k8s_label_regex_value`: 测试排除标签值正则匹配的 Pod
- `exclude_k8s_label_multiple_conditions`: 测试多个排除条件（OR 关系）
- `exclude_k8s_label_combined_with_include`: 测试排除和包含标签的组合使用

### 环境变量过滤参数测试用例

#### IncludeEnv 测试用例

- `include_env_exact_match`: 测试环境变量精确匹配
- `include_env_key_only`: 测试只检查环境变量键存在（value 为空）
- `include_env_regex_value`: 测试环境变量值正则匹配（以 ^ 开头）
- `include_env_multiple_variables`: 测试多个环境变量条件（OR 关系）
- `include_env_case_sensitive`: 验证变量名 `environment` 不匹配 `ENVIRONMENT`
- `include_env_special_characters`: 测试包含特殊字符的环境变量

#### ExcludeEnv 测试用例

- `exclude_env_exact_match`: 测试排除特定环境变量的容器
- `exclude_env_key_only`: 测试排除包含特定环境变量键的容器
- `exclude_env_regex_value`: 测试排除环境变量值正则匹配的容器
- `exclude_env_multiple_conditions`: 测试多个排除环境变量条件
- `exclude_env_combined_with_include`: 测试排除和包含环境变量的组合

### 容器标签过滤参数测试用例

#### IncludeContainerLabel 测试用例

- `include_container_label_exact_match`: 测试容器标签精确匹配
- `include_container_label_key_only`: 测试只检查容器标签键存在（value 为空）
- `include_container_label_regex_value`: 测试容器标签值正则匹配（以 ^ 开头）
- `include_container_label_multiple_labels`: 测试多个容器标签条件（OR 关系）
- `include_container_label_numeric_values`: 匹配标签 `port` 的字符串值 `6379`
- `include_container_label_empty_labels`: 验证不存在的容器标签键 `nonexistent` 不会匹配

#### ExcludeContainerLabel 测试用例

- `exclude_container_label_exact_match`: 测试排除特定容器标签
- `exclude_container_label_key_only`: 测试排除包含特定标签键的容器
- `exclude_container_label_regex_value`: 测试排除标签值正则匹配的容器
- `exclude_container_label_multiple_conditions`: 测试多个排除容器标签条件
- `exclude_container_label_combined_with_include`: 测试排除和包含容器标签的组合

### 组合过滤测试用例

- `combined_k8s_filters`: 测试 K8s 命名空间、Pod、容器名称的组合过滤
- `combined_label_filters`: 测试 K8s 标签和容器标签的组合过滤
- `combined_env_and_label_filters`: 测试环境变量和标签的组合过滤
- `all_filters_combined`: 组合命名空间、Pod 标签、容器标签和环境变量条件
- `complex_regex_filters`: 测试多个正则表达式的复杂组合
- `mixed_include_exclude_filters`: 测试包含和排除过滤器的混合使用

### 边界情况和异常测试用例

- `empty_value_matching`: 检查指定的键不存在时，空字符串条件不会匹配
- `regex_patterns_edge_cases`: 使用带行首、行尾锚点的 Pod 名称正则表达式
- `case_sensitivity_tests`: 测试大小写敏感性
- `special_characters_in_filters`: 测试过滤器中的特殊字符处理
- `maximum_conditions_test`: 验证包含多个键值对的映射能选中预期容器
- `conflicting_filters_test`: 测试相互冲突的过滤条件
- `null_undefined_values`: 验证空的包含映射不限制容器标签
