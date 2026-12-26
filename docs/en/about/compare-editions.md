# Community and Enterprise editions

This guide calls the open source distribution on GitHub the Community Edition and the distribution integrated with Alibaba Cloud Simple Log Service (SLS) the Enterprise Edition. Release schedules, available plugins, and management interfaces can change. Check the [Community Edition release notes](../installation/release-notes/release-notes.md) and [SLS documentation](https://help.aliyun.com/zh/sls/what-is-sls-loongcollector) for your version.

| Category | Feature | Community Edition | Enterprise Edition |
| --- | --- | --- | --- |
| Deployment | Hosts | [Linux and Windows packages](../installation/os.md) are available. Plugin availability depends on the operating system and CPU architecture. | Use the SLS installation workflow. See [Windows installation](https://help.aliyun.com/zh/sls/loongcollector-installation-windows) and [host log collection](https://help.aliyun.com/zh/sls/host-text-log-collection/). |
| Deployment | Kubernetes | Manage your own container images, volume mounts, and [DaemonSet](../installation/start-with-k8s.md) manifests. | Choose a [DaemonSet or sidecar deployment](https://help.aliyun.com/zh/sls/loongcollector-installation-kubernetes-1). |
| Collection | Sources and destinations | Use [plugins](../plugins/overview.md) to collect logs, metrics, and traces. You can build and extend the plugins yourself. | Select a collection scenario and configuration in SLS, then choose a destination that meets the service requirements. |
| Configuration management | Local and centralized configuration | Use [local configuration](../configuration/collection-config.md) or deploy [ConfigServer](../config-server/usage-instructions.md) separately. | Manage collection configurations and their associated machine groups in SLS. |
| Reliability | Checkpoints and recovery | Keep `data/` writable for file collection. Check each input and output plugin for retry, recovery, and delivery guarantees. | Check the reliability options for your collection method and SLS service configuration. |
| Self-monitoring | Runtime status and alarms | Review [local logs](../configuration/logging.md) and send [internal metrics](../developer-guide/self-monitor/metrics/how-to-collect-internal-metrics.md) to your monitoring system. | Set up monitoring and alarms with [CloudLens for SLS](https://help.aliyun.com/zh/sls/configure-alerts-1). |
| Service and support | Report an issue | Use [GitHub Issues](https://github.com/alibaba/loongcollector/issues) or the community discussion forum. | Use the Alibaba Cloud Help Center or your active support channels. |

Throughput and the number of configurations a host can handle depend on data content, processing rules, downstream latency, and resource limits. Run a load test under comparable conditions before sizing your deployment.
