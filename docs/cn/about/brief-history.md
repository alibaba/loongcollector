# 发展历史

LoongCollector 的前身是 iLogtail。项目从 2013 年的集群日志采集需求出发，逐步扩展到容器、指标和链路等场景，2024 年启用 LoongCollector 品牌。下文的规模数据来自项目各阶段的历史记录。

## iLogtail 阶段

团队最初希望统一各类日志的持续读取方式，因此将工具命名为 Logtail。名称中的 i 来自在 Linux 上监听文件变化的 inotify 机制。

![iLogtail 发展历史](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/ilogtail-history.png>)

### 飞天 5K 阶段 <a id="4ever-bi-127"></a>

2013 年，飞天集群扩展到 5000 台服务器。运维人员需要在大量节点上持续收集日志和监控数据，并处理新文件、轮转和网络中断。早期采集器加入了目录监听、远程配置下发、运行监控和异常上报能力。这一阶段部署规模超过 3 万个实例，日采集量约为 10 TB。

### 阿里集团阶段 <a id="4ever-bi-265"></a>

随着阿里巴巴和蚂蚁的更多团队接入，同一个采集器需要同时服务多个业务。日志还被用于计费和交易等场景，采集器需要应对流量突增、进程重启和磁盘空间紧张。

- 数据处理增加了正则表达式、分隔符和 JSON 解析，以及过滤和脱敏能力。
- 文件读取结合轮询与事件监听，借助轮转队列和检查点恢复采集。
- 不同任务可以使用独立的队列、采集优先级和流量控制策略。

这一阶段的部署规模超过百万个实例，配置超过 10 万份，日采集量达到 PB 级。

### 云原生阶段 <a id="4ever-bi-329"></a>

随着基础设施云化和阿里云[日志服务（SLS）](https://www.aliyun.com/product/sls)的发展，采集器逐步适配 Linux、Windows 和多种处理器架构。容器环境引入了基于元数据的发现和筛选机制，插件体系将处理流程划分为输入、处理、聚合和输出四个阶段。

这一阶段的部署达到千万级实例，采集配置超过百万份，日采集量达到数十 PB。

### 开源共建阶段

开源后，社区开发者可以在同一套框架中增加数据源、处理规则和发送目标。用户提交的配置、故障案例和性能数据也帮助维护者核对不同环境下的行为。历史版本见 [iLogtail 1.x](../installation/release-notes/release-notes-ilogtail-1x.md) 和 [iLogtail 2.x](../installation/release-notes/release-notes-ilogtail-2x.md)。

## LoongCollector 阶段

LoongCollector 延续了 iLogtail 的日志采集能力，并将指标、链路和性能剖析等场景纳入采集流程。旧名称仍出现在部分配置键、Go 模块路径和历史版本中。升级前请核对[发布记录](../installation/release-notes/release-notes.md)和[兼容模式](../installation/logtail-mode.md)。
