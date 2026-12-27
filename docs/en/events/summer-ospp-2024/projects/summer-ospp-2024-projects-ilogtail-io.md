# Improve iLogtail throughput

> The 2024 program has ended. This page preserves the original project background and requirements.

## Project link

<https://summer-ospp.ac.cn/org/prodetail/246eb0231?lang=zh&list=pro>

## Project description

### About iLogtail

We designed iLogtail for observability. Its low resource requirements, high throughput, and automatic configuration made it suitable for production at Alibaba and tens of thousands of Alibaba Cloud customers. It could collect logs, traces, and metrics on physical servers, virtual machines, and Kubernetes clusters. Contributors to the iLogtail community included colleagues from Alibaba Cloud, Shimo, Tongcheng Travel, Xiaohongshu, ByteDance, Bilibili, and Dida Chuxing. The iLogtail repository is at <https://github.com/alibaba/ilogtail>

### How iLogtail integrates with data sources and destinations

Alibaba Cloud Simple Log Service (SLS) provided iLogtail to collect telemetry on servers, in containers and Kubernetes, and on embedded devices. With tens of millions of installations, it supported hundreds of kinds of data, including logs, monitoring data, traces, and events. We introduced a Go plugin system to integrate with the open source ecosystem and meet the growing demand for new data sources. By then it supported Kafka, OTLP, HTTP, MySQL queries, MySQL binary logs, and more.

### Project requirements

Our Go implementations for reading, processing, and sending data still lagged behind C++ in efficiency. In iLogtail 2.0, we introduced a C++ pipeline. We wanted to move frequently used inputs, parsers, and outputs to C++ to increase throughput.

This project focused on high-performance C++ implementations of the Syslog input, Nginx parser, and Kafka output. We set the following requirements.

* Improve performance
  * Achieve higher read and send rates for Syslog input and Kafka output respectively than the existing Go plugins.
  * Parse Nginx logs faster than the C++ regular expression parser.
* Use less memory than the existing Go plugins at the same processing rate.
* Convert tags correctly between iLogtail and the source and destination systems.
* Provide at-least-once delivery.

## Project mentor

[Abing](../../../../cn/events/summer-ospp-2024/projects/summer-ospp-2024-projects-ilogtail-io.md#项目导师)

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

What is iLogtail? <https://ilogtail.gitbook.io/ilogtail-docs>

Hello, iLogtail 2.0! <https://developer.aliyun.com/article/1441630>
