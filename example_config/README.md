# 示例配置目录

[English version](README.en.md)

## 目录说明

本目录收录 LoongCollector 入门配置、流水线示例和社区贡献的模板。

- [quick_start](quick_start/) 和 [start_with_docker](start_with_docker/) 提供与[本机快速开始](../docs/cn/installation/quick-start.md)和 [Docker 指南](../docs/cn/installation/start-with-container.md)对应的 YAML 文件。[start_with_k8s](start_with_k8s/) 演示如何采集 Nginx 访问日志。
- [data_pipelines](data_pipelines/) 提供[分隔符](data_pipelines/file-delimiter.yaml)、[Grok](data_pipelines/file-grok.yaml)、[JSON](data_pipelines/file-json.yaml)、[多行堆栈](data_pipelines/multiline_java_stack_trace-split_log_regex.yaml)、[Nginx](data_pipelines/nginx-regex.yaml)和[脚本转指标](data_pipelines/input_command.yaml)示例。
- [processor_grok_patterns](processor_grok_patterns/) 收录 Grok 模式。使用方式见 [Grok 解析](../docs/cn/plugins/processor/extended/processor-grok.md)。
- [user_contrib](user_contrib/) 收录社区提供的采集模板和说明，例如 [MySQL 慢查询](user_contrib/mysql-slow-log.md)、[Nginx 访问日志](user_contrib/nginx-json-access-log.md)和 [Java 异常堆栈](user_contrib/java-springboot-logback.md)。

## 使用前检查

> 在独立测试环境中操作，确保不会采集已有的业务日志。Docker 示例只选取带 `lc.docs.source=demo` 标签的测试容器。Kubernetes 示例只采集指定命名空间、容器名和标签同时匹配的容器。仅在受信任的节点上挂载运行时套接字，即使以只读方式挂载，也能通过套接字调用运行时 API。

1. 按运行版本对照[插件文档](../docs/cn/plugins/overview.md)检查插件名、参数和组合。入门示例使用本地输出。接入其他目标前，请单独完成权限和连通性验证。
2. 将输入路径、服务地址和目标资源替换为测试环境的实际值。凭证应通过部署环境注入。先用少量测试数据验证输出内容、时间戳和路由，再部署到生产环境。
3. `data_pipelines/` 和 `user_contrib/` 中的示例按[快速开始](../docs/cn/installation/quick-start.md)的目录布局编写。请在独立的测试实例中一次验证一个案例，先创建 `samples/` 目录。JSON 输出只列出相关字段，数组中的每个对象代表一条事件。`processor_regex` 默认可能保留未匹配的原文并在日志中记录片段。使用脱敏数据同时检查匹配与不匹配的情况，确认敏感字段不会传到下游。
4. 建议使用 YAML 编写采集配置。进程配置文件 `loongcollector_config.json` 使用 JSON，放置位置见[目录结构](../docs/cn/installation/loongcollector-dir.md)。

**文件与脚本示例**

将一份 YAML 文件放入 `conf/continuous_pipeline_config/local/`，确认配置已加载。在安装目录运行文件头部注释中的 `printf` 命令，检查标准输出中的字段。Java 堆栈示例沿用原文件名，在 `input_file.Multiline` 中合并续行。`processor_split_log_regex` 只能拆分同一事件里的内容。

使用 `input_command.yaml` 时，请先阅读脚本，按[脚本输出采集](../docs/cn/plugins/input/extended/input-command.md)设置 `LC_SCRIPT_USER` 并以同一个非 root 用户启动 Linux 测试实例。脚本读取 `/proc/loadavg`，每次生成三条 `system_load` 指标，`period` 取值分别为 `1m`、`5m` 和 `15m`。指标值随系统负载变化。

**Kubernetes 中的 Nginx 示例**

按 [Kubernetes 指南](../docs/cn/installation/start-with-k8s.md#使用前提)准备使用 containerd 的 Linux 测试集群。该示例使用独立命名空间 `lc-nginx-example`，检查点随采集器 Pod 删除而丢失。标准输出无需凭证，请跳过 `loongcollector-secret.yaml`。从仓库根目录执行以下命令并核对当前集群。

```bash
cd example_config/start_with_k8s
kubectl config current-context
kubectl get nodes -o wide
```

创建命名空间。如果同名命名空间已存在或命令失败，请停止操作，不要执行后续部署和清理命令。

```bash
kubectl create -f loongcollector-ns.yaml
```

依次创建采集配置、采集器和 Nginx。每条命令成功后再执行下一条。

```bash
kubectl apply -f loongcollector-user-configmap.yaml
kubectl apply -f loongcollector-daemonset.yaml
kubectl -n lc-nginx-example rollout status daemonset/loongcollector-ds --timeout=180s
kubectl apply -f nginx-deployment.yaml
kubectl -n lc-nginx-example rollout status deployment/nginx --timeout=180s
```

在 Nginx 容器中请求本机首页。等待容器发现和批量输出后再执行第二条命令，核对 `url` 为 `/?example=loongcollector`、`status` 为 `200`。如果还没有结果，稍等再试。

```bash
kubectl -n lc-nginx-example exec deployment/nginx -- wget -qO /dev/null 'http://127.0.0.1/?example=loongcollector'
kubectl -n lc-nginx-example logs -l app=loongcollector-ds --tail=100 | grep -F 'example=loongcollector'
```

确认命名空间由本次测试创建且只包含测试资源后，删除该命名空间及其全部资源。

```bash
kubectl delete -f loongcollector-ns.yaml
```

## 贡献指南

在 `data_pipelines/` 中按 `<场景>-<关键插件>.yaml` 命名，例如 [nginx-regex.yaml](data_pipelines/nginx-regex.yaml) 和 [file-delimiter.yaml](data_pipelines/file-delimiter.yaml)。在注释中说明适用场景、前置条件和必须替换的值。

每份模板集中展示一种用法。若重点在处理步骤，可选用 `input_file` 和 `flusher_stdout`，提供一条输入和对应的预期输出。提交前用当前版本加载配置，确认结果符合预期。

相关 Issue 或 PR 可使用 `config example` 标签。
