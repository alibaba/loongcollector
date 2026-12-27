# Kubernetes 部署模板

[English version](README.en.md)

## 目录说明

本目录保留 iLogtail 的历史部署示例，覆盖 DaemonSet、Sidecar 两种部署方式，以及文件或容器标准输出到 Kafka、SLS 的数据流。部署当前版本的 LoongCollector 请先参考 [Kubernetes 安装指南](../docs/cn/installation/start-with-k8s.md)。使用 containerd 测试 Nginx 日志采集时，请单独按[示例配置目录](../example_config/README.md#使用前检查)中的步骤操作。

复用历史配置前，请固定镜像版本，检查插件名称，使用专用命名空间和标签限定采集范围，只挂载所需路径并限制写权限。不要直接应用包含占位符的清单。凭证通过受控的 Secret 引用，避免写入 ConfigMap 或提交到仓库。

## 贡献指南

本目录的文件名按 `ilogtail-<部署方式>-<来源>-to-<目标>.yaml` 组织。部署方式为 `daemonset` 或 `sidecar`，例如 [文件到 Kafka](ilogtail-daemonset-file-to-kafka.yaml) 和 [容器标准输出到 SLS](ilogtail-daemonset-stdout-to-sls.yaml)。

每个模板应展示一条完整的数据流。在注释中写明适用版本、部署条件、需要替换的值和验证方法。突出输入插件时可选用常见的输出目标，突出输出插件时只需搭配一种有代表性的输入。提交前请在独立命名空间中验证数据能够送达，并说明清理步骤。

相关 Issue 或 PR 可使用 `config example` 标签。
