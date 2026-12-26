# Improve iLogtail throughput

> The 2024 program has ended. This page preserves the original project background and requirements.

## Project link

<https://summer-ospp.ac.cn/org/prodetail/246eb0231?lang=zh&list=pro>

## Project description

### About iLogtail

iLogtail (now LoongCollector) collects logs, metrics and traces on physical machines, virtual machines and Kubernetes clusters.

### How iLogtail integrates with data sources and destinations

iLogtail uses Go plugins to integrate with a range of sources and destinations. iLogtail 2.0 introduced a native C++ processing pipeline for high-throughput workloads.

### Project requirements

The project proposed implementing a Syslog input, an Nginx parser and a Kafka flusher in C++ and comparing throughput and memory usage across implementations. The original acceptance criteria were as follows.

* Improve performance
  * Achieve higher read and send rates for Syslog input and Kafka output respectively than the existing Go plugins.
  * Parse Nginx logs faster than the C++ regular expression parser.
* Use less memory than the existing Go plugins at the same processing rate.
* Convert tags correctly between iLogtail and the source and destination systems.
* Provide at-least-once delivery.

## Project mentor

Abing. For questions about the current version, visit [GitHub Discussions](https://github.com/alibaba/loongcollector/discussions).

## Difficulty

Advanced

## Technologies

Kafka, TCP/IP, DataOps

## Programming languages

C++, Go

## Expected deliverables

1. Implement the Syslog input, Nginx parser and Kafka flusher in C++.
2. Provide detailed documentation and examples for each module.
3. Add comprehensive tests for each module.
4. Publish a benchmark report comparing the new modules against their Go counterparts.

## Technical prerequisites

1. Proficiency in C++ and a working knowledge of Go
2. Knowledge of Kafka client APIs and cluster architecture
3. Knowledge of the syslog protocol and related library functions
4. Basic Git and GitHub skills
5. Experience building high-performance network services or plugins is a plus

## References

[Introduction to LoongCollector](../../../README.md)

Hello, iLogtail 2.0! <https://developer.aliyun.com/article/1441630>
