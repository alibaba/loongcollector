# Project history

Development began in 2013 under the name iLogtail. In 2024, at the celebration marking two years since we open sourced iLogtail, we officially introduced the new name, LoongCollector.

## The iLogtail years

At Alibaba, we like to keep things simple, and that went for the name iLogtail, too. We wanted a single tool to tail logs, so we called it Logtail. We added the “i” because we used inotify to keep collection latency down to milliseconds. That gave us iLogtail. Looking back, we can divide its story into four stages, from Feitian 5K to adoption across Alibaba Group, the move to cloud-native environments, and collaboration with the open source community.

![Timeline of iLogtail development](<https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/readme/ilogtail-history.png>)

### Feitian 5K <a href="#4ever-bi-127" id="4ever-bi-127"></a>

August 15, 2013 was a milestone for cloud computing in China. Alibaba Group put a 5,000-server (5K) Feitian cluster into production. It became the first company in China to develop its own large-scale general-purpose computing platform and the first in the world to offer customers cloud computing services at that scale. The Feitian 5K project had started in 2009 with just 30 machines. As we grew to 5,000, we worked through fundamental problems of scale, stability, operations, and disaster recovery. This was where iLogtail began. We needed to monitor those 5,000 machines and analyze and pinpoint problems, work we would now call observability. The leap from 30 machines to 5,000 brought new challenges, from bottlenecks on individual machines to the complexity of troubleshooting and managing the whole cluster.

During the 5K project, iLogtail helped us take the monitoring practices we used on single machines and small clusters to a much larger scale. Here is what it could do by then.

* It collected logs and monitoring data in real time, with log collection latency measured in milliseconds.
* It processed 10 MB/s per core. Across the 5,000-machine cluster, each instance used an average of 0.5% of a CPU core.
* It detected new files and directories automatically, followed log rotation, and handled network interruptions.
* We could manage it remotely through a web interface and distribute configuration files automatically.
* We added it to Alibaba's internal yum repository, monitored its status, and set it up to report problems automatically.
* We had over 30,000 deployments and more than a thousand collection configurations, collecting 10 TB a day.

### Adoption across Alibaba Group <a href="#4ever-bi-265" id="4ever-bi-265"></a>

The Feitian 5K project at Alibaba Cloud had given us a single way to collect logs and monitoring data. At the time, Alibaba Group and Ant still lacked a common, reliable log collection system. We began working to make iLogtail the foundation for log collection across both organizations. Rolling it out beyond the relatively self-contained 5K project meant dealing with many more deployments, more demanding workloads, and many more teams.

1. Operating a million instances. Alibaba and Ant together had over a million physical and virtual machines. We wanted to manage a million Logtail instances with just a third of the staffing.
2. Improving reliability. In the early days, we mostly collected data for troubleshooting. As more teams adopted iLogtail for metering, billing, and transaction records, they needed stronger delivery guarantees. We also had to handle the enormous traffic spikes during the Double 11 and Double 12 shopping festivals.
3. Serving many departments and teams. We went from serving one 5K team to nearly a thousand teams. Different teams could use separate iLogtail instances, and several teams could also share one instance. That brought a new set of challenges for tenant isolation.

Years of collaboration with colleagues across Alibaba Group and Ant led to major advances in multi-tenancy and stability.

* We added regular expression, delimiter, and JSON parsing, support for multiple character encodings, and processing features such as filtering and masking.
* Throughput rose to 100 MB/s per core in minimal mode and over 20 MB/s with regular expression, delimiter, or JSON parsing.
* To make collection more reliable, we added polling, ordered queues for rotated files, protection against premature log cleanup, and improved checkpoints. The process could recover from critical errors, report crashes automatically, and run under multiple layers of supervision.
* We introduced end-to-end tenant isolation, multilevel queues with high and low watermarks, collection priorities, flow control per configuration and per process, and temporary reductions in service under load.
* Alibaba's StarAgent handled installation and process supervision. We added proactive notifications and gave teams tools to investigate problems themselves.
* Over a million deployments served thousands of internal tenants, with more than 100,000 collection configurations and petabytes of data collected each day.

### Going cloud native <a href="#4ever-bi-329" id="4ever-bi-329"></a>

As Alibaba moved its IT infrastructure to the cloud and Alibaba Cloud launched [Simple Log Service (SLS)](https://www.aliyun.com/product/sls) commercially, iLogtail entered its cloud-native phase. Serving customers across industries brought a new set of priorities alongside performance and reliability. We had to adapt to containers, Kubernetes, and cloud environments, support open protocols, and accommodate a wide range of specialized needs. This was the fastest period of growth in iLogtail's history, with several major changes.

* A common codebase. We built the earliest versions of iLogtail with GCC 4.1.2, and the code depended on the Feitian platform. We reworked the entire codebase so that we could build and release from one source tree for Windows and Linux, x86 and Arm, servers and embedded systems.
* Containers and Kubernetes. We added log and monitoring data collection for both environments and extended configuration management through an Operator. Defining an AliyunLogConfig custom resource in Kubernetes was enough to start collecting both kinds of data.
* A plugin system. Developers could implement their own inputs, processors, aggregators, and flushers to extend iLogtail.
* We reached tens of millions of deployments, tens of thousands of customers inside and outside Alibaba, over a million collection configurations, and tens of petabytes of data a day.

### Building with the open source community

We felt that a closed project developed entirely in-house could never keep pace with a changing world, especially in the cloud-native era. We believed that open source was the best way for iLogtail to grow and realize its potential. As iLogtail was a fundamental part of our observability infrastructure, we opened it up in the hope of building a world-class collector together with the community. We had three hopes for its future.

1. We had seen advantages in performance and resource use over other open source collectors. At our scale of tens of millions of deployments and tens of petabytes a day, we estimated savings of 100 TB of memory and 100 million CPU core-hours a year. We hoped more companies could benefit from those efficiencies and share in the gains from collecting observability data more economically.
2. At the time, most users were inside Alibaba, with just a small number of companies using iLogtail in the cloud. We wanted companies with different needs across a wider range of industries to tell us which sources, processing features, and destinations they needed. That would help grow the ecosystem on both sides of iLogtail.
3. Performance and stability have always been our priorities. We hoped to attract more developers through the open source community to work on iLogtail with us and keep improving both.

## The LoongCollector years

**What the name means.** LoongCollector takes its inspiration from the Chinese dragon of Eastern mythology. The two O's in the logo are its bright, expressive eyes. The dragon's keen sight represents the precision with which LoongCollector collects and interprets telemetry. Its flexible body evokes the ability to adapt to changing surroundings, just as LoongCollector can run on many systems and be programmed to meet complex business needs. The dragon's strength and wisdom symbolize performance and stability under heavy loads. Like a Chinese dragon soaring through the heavens, we hope LoongCollector will keep pushing the limits of what observability data collection can do.

**Our focus.** We designed LoongCollector for the next generation of observability pipelines, bringing together high performance, stability, and flexible programmability in one data collector.

**Our vision.** We aim to build an industry-leading Unified Observability Agent and an End-to-End Observability Pipeline.

For us, the change to LoongCollector expresses our commitment to open source and our vision for where the technology can go.
