# iLogtail 数据吞吐性能优化

> 2024 年活动已结束。本页保留当年的项目背景和要求。

## 项目链接

<https://summer-ospp.ac.cn/org/prodetail/246eb0231?lang=zh&list=pro>

## 项目描述

### iLogtail 介绍

iLogtail（现名 LoongCollector）是一款可观测数据采集器，可在物理机、虚拟机和 Kubernetes 集群中采集日志、指标与链路数据。

### iLogtail 数据接入介绍

iLogtail 使用 Go 插件对接多种输入和输出系统。iLogtail 2.0 引入 C++ 原生处理流水线，为高吞吐量场景提供了另一种实现方式。

### 项目具体要求

项目计划为 Syslog 输入、Nginx 解析和 Kafka 输出实现 C++ 版本，比较不同实现的吞吐量和内存占用。原定验收条件如下。

* 性能更优：
  * Syslog 输入、Kafka 输出，相较于升级前的 Go 版本，支持更高的读取/发送速率
  * Nginx 解析速率需要高于 C++ 正则解析
* 内存优化：相同处理速率时，内存开销小于升级前的 Go 版本
* 标签管理：正确转换 iLogtail 与输入、输出系统各自使用的标签格式。
* 数据完整性：满足至少一次（at least once）的投递要求

## 项目导师

阿柄。如需讨论当前版本，请前往 [GitHub Discussions](https://github.com/alibaba/loongcollector/discussions)。

## 项目难度

进阶

## 技术领域标签

Kafka、TCP/IP、DataOps

## 编程语言标签

C++、Go

## 项目产出要求

1. 实现 C++ 版本的 Syslog 输入、Nginx 解析、Kafka 输出模块
2. 为实现的功能模块提供完善的说明文档和使用案例
3. 为实现的功能模块添加完善的测试
4. 编写实现的功能模块与 Go 版本的性能对比测试报告

## 项目技术要求

1. 掌握 C++，了解 Go
2. 了解 Kafka 客户端 API 和集群架构
3. 了解 syslog 协议及相关库函数
4. 了解 Git、GitHub 相关操作
5. 有开发高性能网络服务/插件经验更优

## 参考资料

[LoongCollector 简介](../../../README.md)

你好，iLogtail 2.0！：<https://developer.aliyun.com/article/1441630>
