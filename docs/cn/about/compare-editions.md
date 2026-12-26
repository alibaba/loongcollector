# 社区版和企业版的对比说明

本文将 GitHub 上的开源发行版称为社区版，将与阿里云日志服务（SLS）集成的发行版称为企业版。两者的发布节奏、插件清单和管理入口会变化。请按[社区版发布说明](../installation/release-notes/release-notes.md)和 [SLS 产品文档](https://help.aliyun.com/zh/sls/what-is-sls-loongcollector)核对所用版本。

| 分类 | 比较项 | 社区版 | 企业版 |
| --- | --- | --- | --- |
| 部署 | 主机 | 提供 [Linux 和 Windows 安装包](../installation/os.md)，插件可用性取决于操作系统和架构。 | 通过 SLS 的安装流程部署，参见 [Windows 安装](https://help.aliyun.com/zh/sls/loongcollector-installation-windows)和[主机日志采集](https://help.aliyun.com/zh/sls/host-text-log-collection/)。 |
| 部署 | Kubernetes | 可自行管理容器镜像、卷挂载和 [DaemonSet](../installation/start-with-k8s.md) 清单。 | 提供 [DaemonSet 和 Sidecar 部署方案](https://help.aliyun.com/zh/sls/loongcollector-installation-kubernetes-1)。 |
| 采集 | 数据源与输出 | 通过[插件](../plugins/overview.md)采集日志、指标和链路数据，可自行构建和扩展插件。 | 使用 SLS 提供的采集场景和配置入口，按服务要求选择目标数据存储。 |
| 配置管理 | 本地与集中管理 | 可使用[本地配置](../configuration/collection-config.md)或另行部署 [ConfigServer](../config-server/usage-instructions.md)。 | 通过 SLS 管理采集配置及其关联的机器组。 |
| 可靠性 | 检查点与恢复 | 为文件采集保留可写的 `data/` 目录，按输入和发送插件核对重试、恢复和交付语义。 | 结合具体采集方式和 SLS 服务端配置核对可靠性选项。 |
| 自身可观测 | 运行状态与告警 | 查看[本地日志](../configuration/logging.md)，将[自监控指标](../developer-guide/self-monitor/metrics/how-to-collect-internal-metrics.md)接入监控系统。 | 可通过 [CloudLens for SLS](https://help.aliyun.com/zh/sls/configure-alerts-1)配置监控与告警。 |
| 服务与支持 | 问题反馈 | 通过 [GitHub Issues](https://github.com/alibaba/loongcollector/issues) 和社区讨论反馈。 | 通过阿里云帮助中心和已开通的支持渠道反馈。 |

单机吞吐量和可承载的配置数取决于数据内容、处理规则、下游延迟及资源限制。请在相同条件下压测后再确定容量。
