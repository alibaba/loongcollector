# Extend ConfigServer and improve usability (full stack)

> The 2024 program has ended. This page preserves the original project background and requirements.

## Project link

<https://summer-ospp.ac.cn/org/prodetail/246eb0236?lang=zh&list=pro>

## Project description

### About iLogtail

We designed iLogtail for observability. Its low resource requirements, high throughput, and automatic configuration made it suitable for production at Alibaba and tens of thousands of Alibaba Cloud customers. It could collect logs, traces, and metrics on physical servers, virtual machines, and Kubernetes clusters. Contributors to the iLogtail community included colleagues from Alibaba Cloud, Shimo, Tongcheng Travel, Xiaohongshu, ByteDance, Bilibili, and Dida Chuxing. The iLogtail repository is at <https://github.com/alibaba/loongcollector>

### About ConfigServer

At the time, observability agents such as the open source edition of iLogtail relied mainly on local collection configurations. Updating each configuration separately was cumbersome in a large fleet. Operators also lacked a central view of agent versions and runtime status. We started ConfigServer to address these problems.
ConfigServer was a tool for managing observability agents. It already supported the following functions.

* Register agents with ConfigServer
* Manage agents in groups
* Remotely manage collection configurations for multiple agents at once
* Monitor agent status
* Management console

### Project requirements

We wanted to make ConfigServer easier to deploy, expand its management capabilities, and improve the experience for operators. This full-stack project covered the following tasks.

* Manage multiple agent groups and let agents report alarms.
* Support distributed deployments and ready-to-use container deployments.
* Update the web console to support multiple agent groups, agent monitoring and ConfigServer self-monitoring.

## Project mentor

[Xuanyang](../../../../cn/events/summer-ospp-2024/projects/summer-ospp-2024-projects-config-server.md#项目导师)

## Difficulty

Advanced

## Technologies

React, MySQL, Redis, Docker

## Programming languages

Go, JavaScript, C++

## Expected deliverables

1. Agent management
    1. Support multiple agent groups in ConfigServer.
    2. Let agents report alarms to ConfigServer.
2. Deployment
    1. Use the existing storage interfaces in ConfigServer to implement distributed deployment.
    2. Provide a ready-to-use container deployment for ConfigServer.
3. Usability
    1. Update the ConfigServer UI to support multiple agent groups, display agent alarms and expose other new features.
    2. Monitor ConfigServer and agent status and display both in the UI.
4. Write ConfigServer user and developer documentation

## Technical prerequisites

1. Proficiency in Go, familiarity with React or another frontend framework and basic knowledge of C++
2. Experience developing distributed applications
3. Familiarity with containers
4. Familiarity with Git and GitHub
5. Experience with Alibaba Cloud Simple Log Service (SLS) is a plus

## References

Introduction to ConfigServer <https://ilogtail.gitbook.io/ilogtail-docs/config-server/quick-start>
