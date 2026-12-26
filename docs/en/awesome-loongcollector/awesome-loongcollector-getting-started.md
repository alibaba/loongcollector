# Developing and using LoongCollector Community Edition

These community articles in Chinese use the product names and configurations available at publication. For current versions, first consult the [quick start](../installation/quick-start.md), [collection configuration](../configuration/collection-config.md), and [plugin overview](../plugins/overview.md).

## Getting started

* [One-time file collection](https://cnops.com.cn/articles/zxx3unxqwolw8dlcp4wqdc2e) · See the [current guide](../plugins/input/native/input-static-file-onetime.md).
* [Moving from local configuration pitfalls to standard LoongCollector practices](https://cnops.com.cn/articles/ix5lq1tctxudaeaek3chbhmm) · See [Managing collection configurations](../configuration/collection-config.md).
* 2022-10 [Send application logs to Kafka](https://zhuanlan.zhihu.com/p/544081167) · See [Kafka output](../plugins/flusher/extended/flusher-kafka-v2.md).
* 2022-09 [Log processing with iLogtail](https://zhuanlan.zhihu.com/p/551464381) · See [Processors](../plugins/processor/processors.md).
* 2022-09 [Reload iLogtail configuration files without restarting](https://zhuanlan.zhihu.com/p/561442169) · See [Hot reload](../configuration/collection-config.md#file-names-and-hot-reload).
* 2022-08 [Collect Kubernetes container logs with a DaemonSet](https://zhuanlan.zhihu.com/p/544079650) · See [Kubernetes deployment](../installation/start-with-k8s.md).
* 2022-07 [Send application logs from a host to SLS](https://zhuanlan.zhihu.com/p/544082288) · See [SLS output](../plugins/flusher/native/flusher-sls.md).
* 2022-07 [Send application logs from Kubernetes to SLS](https://zhuanlan.zhihu.com/p/544083658) · See [Kubernetes deployment](../installation/start-with-k8s.md).
* 2022-08 [Read the MySQL binary log](https://mp.weixin.qq.com/s/NIfJeEEcycNJZsWdl4sB4A) · See [MySQL binlog collection](../plugins/input/extended/service-canal.md).

## Case studies

* [Collect logs across clouds with LoongCollector](https://cnops.com.cn/articles/hkpp5if9no7asdsp5rfasbnl)
* 2024-10 [Two years of open source iLogtail — how UC engineers built a log query service](https://cnops.com.cn/articles/fa9uph3mkoiib17vyrnia00v)
* 2024-09 [iLogtail 2.0 SPL Cookbook](https://cnops.com.cn/articles/prjroogmz6txw2dsqjdgl4u7)
* 2023-08 [OpenKruise best practices for log collection sidecars](https://openkruise.io/zh/docs/best-practices/log-container-sidecarset). This article illustrates sidecar deployment with Filebeat and SidecarSet. To run LoongCollector as a DaemonSet, see the [Kubernetes installation guide](../installation/start-with-k8s.md).
* 2023-05 [File-to-Kafka performance tests](https://github.com/alibaba/loongcollector/discussions/809)
* 2022-08 [How log collection works in SAE](https://mp.weixin.qq.com/s/8eOxYXZTU8Py1UzSS8MpLg)

## Development guides

* 2022-10 [Develop in a remote container](https://mp.weixin.qq.com/s/o-cvM_0YGzv8UiMzls8OSg) · See [Development environment](../developer-guide/development-environment.md).
* 2022-08 [Set up a build and development environment](https://zhuanlan.zhihu.com/p/552057171) · See [Build from source](../installation/sources/build.md).
