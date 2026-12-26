# LoongCollector 社区版开发与使用经验

以下社区文章按发布时的产品名称和配置编写。使用当前版本时，请先查阅[快速开始](../installation/quick-start.md)、[采集配置](../configuration/collection-config.md)和[插件概览](../plugins/overview.md)。

## 使用入门

* [一次性文件采集](https://cnops.com.cn/articles/zxx3unxqwolw8dlcp4wqdc2e) · 当前指南：[一次性文件采集](../plugins/input/native/input-static-file-onetime.md)
* [从本地管理反模式到 LoongCollector 标准实践](https://cnops.com.cn/articles/ix5lq1tctxudaeaek3chbhmm) · 当前指南：[采集配置管理](../configuration/collection-config.md)
* 2022-10 [如何将业务日志采集到Kafka](https://zhuanlan.zhihu.com/p/544081167) · 当前指南：[Kafka 输出](../plugins/flusher/extended/flusher-kafka-v2.md)
* 2022-09 [iLogtail日志处理实战](https://zhuanlan.zhihu.com/p/551464381) · 当前指南：[处理插件](../plugins/processor/processors.md)
* 2022-09 [iLogtail配置文件热加载](https://zhuanlan.zhihu.com/p/561442169) · 当前指南：[热加载](../configuration/collection-config.md#组织形式与热加载)
* 2022-08 [使用DaemonSet模式采集K8s容器日志](https://zhuanlan.zhihu.com/p/544079650) · 当前指南：[Kubernetes 部署](../installation/start-with-k8s.md)
* 2022-07 [主机环境采集业务日志到SLS](https://zhuanlan.zhihu.com/p/544082288) · 当前指南：[SLS 输出](../plugins/flusher/native/flusher-sls.md)
* 2022-07 [K8s环境采集业务日志到SLS](https://zhuanlan.zhihu.com/p/544083658) · 当前指南：[Kubernetes 部署](../installation/start-with-k8s.md)
* 2022-08 [采集MySQL Binlog](https://mp.weixin.qq.com/s/NIfJeEEcycNJZsWdl4sB4A) · 当前指南：[MySQL Binlog 采集](../plugins/input/extended/service-canal.md)

## 案例分享

* [LoongCollector 跨云日志采集实践](https://cnops.com.cn/articles/hkpp5if9no7asdsp5rfasbnl)
* 2024-10 [iLogtail 开源两周年：UC 工程师分享日志查询服务建设实践案例](https://cnops.com.cn/articles/fa9uph3mkoiib17vyrnia00v)
* 2024-09 [iLogtail 2.0 SPL Cookbook](https://cnops.com.cn/articles/prjroogmz6txw2dsqjdgl4u7)
* 2023-08 [OpenKruise 日志采集 Sidecar 容器最佳实践](https://openkruise.io/zh/docs/best-practices/log-container-sidecarset)。文中使用 Filebeat 和 SidecarSet，适合了解 Sidecar 的部署方式。部署 LoongCollector DaemonSet 请参阅 [Kubernetes 安装指南](../installation/start-with-k8s.md)。
* 2023-05 [File2Kafka性能测试](https://github.com/alibaba/loongcollector/discussions/809)
* 2022-08 [一文搞懂 SAE 日志采集架构](https://mp.weixin.qq.com/s/8eOxYXZTU8Py1UzSS8MpLg)

## 开发指南

* 2022-10 [一招解决开发环境问题 —— 远程容器开发指南](https://mp.weixin.qq.com/s/o-cvM_0YGzv8UiMzls8OSg) · 当前指南：[开发环境](../developer-guide/development-environment.md)
* 2022-08 [快速搭建编译和开发环境](https://zhuanlan.zhihu.com/p/552057171) · 当前指南：[源码构建](../installation/sources/build.md)
