# Project history

LoongCollector began as iLogtail in 2013 to collect logs across a cluster. It later expanded to containers, metrics, and traces, and adopted the LoongCollector name in 2024. The deployment figures below come from historical project records.

## The iLogtail years

The team named the original tool Logtail because it provided a common way to follow different types of log files. The “i” in iLogtail comes from inotify, the Linux mechanism for tracking file changes.

![History of iLogtail](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/ilogtail-history.png>)

### The Apsara 5K cluster <a id="4ever-bi-127"></a>

In 2013, the Apsara cluster grew to 5,000 servers. Operators needed continuous collection of logs and monitoring data across nodes, even as files appeared, rotated, or became inaccessible during network outages. The early collector added directory watches, remote configuration, runtime monitoring, and error reporting. More than 30,000 instances collected about 10 TB a day.

### Adoption across Alibaba <a id="4ever-bi-265"></a>

As more teams at Alibaba and Ant Group adopted the collector, each instance needed to serve multiple applications. Logs also supported billing and transaction processing, so the collector had to cope with traffic spikes, process restarts, and limited disk space.

- Processing expanded to include regular expressions, delimiters, JSON parsing, filters, and data masking.
- File readers combined polling with event notifications and used rotation queues and checkpoints to resume collection.
- Tasks could use separate queues, collection priorities, and rate limits.

Deployments grew to over a million instances and more than 100,000 configurations. Daily data volumes reached petabyte scale.

### Cloud native deployment <a id="4ever-bi-329"></a>

As infrastructure moved to the cloud and Alibaba Cloud [Simple Log Service (SLS)](https://www.aliyun.com/product/sls) grew, the collector added support for Linux, Windows, and multiple CPU architectures. Containers introduced metadata-based discovery and filtering. The plugin system divided pipelines into four stages comprising input, processing, aggregation, and output.

Deployments reached around ten million instances with more than a million configurations, collecting tens of petabytes per day.

### Open source development

Opening the source allowed contributors to add data sources, processing rules, and destinations within the same framework. Reports from users, including configurations, incidents, and performance measurements, helped maintainers check behavior across environments. See the release histories for [iLogtail 1.x](../installation/release-notes/release-notes-ilogtail-1x.md) and [iLogtail 2.x](../installation/release-notes/release-notes-ilogtail-2x.md).

## The LoongCollector era

LoongCollector builds on iLogtail's log collection features and adds metrics, traces, and profiling to the collection workflow. Some configuration keys, Go module paths, and historical releases still use the original name. Before upgrading, review the [release history](../installation/release-notes/release-notes.md) and [compatibility mode](../installation/logtail-mode.md).
