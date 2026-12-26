# ConfigServer 能力升级 + 体验优化（全栈）

> 2024 年活动已结束。本页保留当年的项目背景和要求。

## 项目链接

<https://summer-ospp.ac.cn/org/prodetail/246eb0236?lang=zh&list=pro>

## 项目描述

### iLogtail 介绍

iLogtail（现名 LoongCollector）是一款可观测数据采集器，可在物理机、虚拟机和 Kubernetes 集群中采集日志、指标与链路数据。

### ConfigServer 介绍

当时，iLogtail 主要通过本地文件管理采集配置。实例增多后，逐台变更配置和核对运行状态的成本也随之增加。ConfigServer 用于集中管理这些实例。
项目提出时，ConfigServer 已支持以下功能。

* 采集 Agent 注册到 ConfigServer
* 以 Agent 组的形式对采集 Agent 进行统一管理
* 远程批量管理采集 Agent 的采集配置
* 监控采集 Agent 的运行状态
* 管控界面

### 项目具体要求

项目提出时，ConfigServer 的部署不够灵活、管控能力不够全面，需要优化使用体验。本项目需要进行全栈开发，实现以下需求：

* 管控能力升级：支持多 Agent 组管控；支持 Agent 上报告警。
* 部署能力升级：支持容器化部署、开箱即用；支持分布式部署。
* 管控体验优化：前端适配多 Agent 组等新功能；前端支持采集 Agent 监控与自监控。

## 项目导师

玄飏。如需讨论当前版本，请前往 [GitHub Discussions](https://github.com/alibaba/loongcollector/discussions)。

## 项目难度

进阶

## 技术领域标签

React、MySQL、Redis、Docker

## 编程语言标签

Go、JavaScript、C++

## 项目产出要求

1. 管控能力升级
    1. ConfigServer 支持多 Agent 组管控。
    2. ConfigServer 支持 Agent 上报告警信息。
2. 部署能力升级
    1. 基于 ConfigServer 预留的数据存储层接口，实现分布式部署。
    2. 支持 ConfigServer 容器化部署，做到开箱即用。
3. 体验优化
    1. ConfigServer UI 升级，支持多 Agent 组、Agent 告警查看等新增功能
    2. ConfigServer 提供监控能力，包括监控 ConfigServer 自身状态、监控 Agent 状态，并在界面展示。
4. 编写 ConfigServer 使用与开发文档

## 项目技术要求

1. 掌握 Go，熟悉 React 或其他前端开发框架，了解 C++
2. 熟悉分布式应用开发
3. 熟悉容器化技术
4. 熟悉 Git 和 GitHub 操作
5. 有阿里云日志服务使用经验更优

## 参考资料

[ConfigServer 使用介绍](../../../config-server/usage-instructions.md)
