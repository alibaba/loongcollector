# Community and commercial editions

For production environments that need centralized management at scale, machine group heartbeat monitoring, or expert support, we recommend the [commercial edition provided by Alibaba Cloud Simple Log Service (SLS)](https://help.aliyun.com/zh/sls/what-is-sls-loongcollector).

| **Category** | **Feature** | **Community edition** | **Commercial edition** |
| ------ | -------------------- | ---------------- | ------------------------------------------------------------------------- |
| Deployment options | Linux | Supported | Supported |
| | Windows | Supported ([x86-64](../installation/os.md)) | Supported |
| | Kubernetes DaemonSet | Supported | Supported |
| | Kubernetes sidecar | Supported | Supported |
| | Kubernetes Operator | Not yet supported | Supported |
| Data collection | Logs | Supported | Supported |
| | Traces | Supported | Supported |
| | Metrics | Supported | Supported |
| | Data processing | Supported | Supported |
| Performance | Throughput per core | 100 MB/s in minimal mode, 20 MB/s with regular expressions | 100 MB/s in minimal mode, 20 MB/s with regular expressions |
| | Number of configurations | 2000+ | 2000+ |
| Installation | Automation | Install on individual hosts or use third-party tools | Built-in deployment automation on Alibaba Cloud |
| | Third-party agent integration | Data exchange only | Automatic installation of third-party agents |
| Configuration management | Configuration UI | Not yet supported | Supported |
| | Local configuration | Supported | Supported |
| | Centralized configuration | No managed service yet. You can host a [ConfigServer](../config-server/usage-instructions.md) yourself. | Supported |
| | Management through SDKs and APIs | Not supported | Supported |
| Reliability | Self-monitoring | Supported | [CloudLens for SLS](https://help.aliyun.com/zh/sls/cloudlens-for-sls/) |
| | Checkpoints | Supported | Supported |
| | Log context | Not supported | Supported |
| | Exactly-once writes | Not supported | Supported when enabled manually |
| Advanced management | Historical data import | Supported | Supported |
| | Tenant isolation | Supported | Supported |
| | Collection throttling and recovery | Supported | Supported |
| | Automatic installation and upgrades | Not supported | Supported |
| Agent observability | Runtime status | Local logs | Server-side dashboard |
| | Collection statistics | Local logs | Server-side dashboard |
| | Error messages | Local logs | Server-side dashboard |
| | Machine group heartbeat monitoring | Not supported | Supported |
| | Custom alerts | Not supported | Supported |
| Service and support | Documentation | Basic usage guides | Comprehensive, up-to-date documentation and best practices for enterprise use cases from the SLS team |
| | Service | Community support | Timely expert support through tickets and chat groups, feature requests, and guidance for complex deployments such as short-lived Kubernetes jobs, high log volumes on a single node, and thousands of log directories |

The per-core throughput and configuration counts reflect the original test workloads. Actual capacity depends on log size, processing rules, and the environment.
