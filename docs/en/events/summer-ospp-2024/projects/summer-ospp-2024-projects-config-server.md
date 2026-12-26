# Extend ConfigServer and improve usability (full stack)

> The 2024 program has ended. This page preserves the original project background and requirements.

## Project link

<https://summer-ospp.ac.cn/org/prodetail/246eb0236?lang=zh&list=pro>

## Project description

### About iLogtail

iLogtail (now LoongCollector) collects logs, metrics and traces on physical machines, virtual machines and Kubernetes clusters.

### About ConfigServer

At the time, iLogtail relied mainly on local files for collection configuration. As the number of instances grew, updating configurations and checking status on each machine became costly. ConfigServer centralized these tasks.
When the project was proposed, ConfigServer already supported the following features.

* Register agents with ConfigServer
* Manage agents in groups
* Remotely manage collection configurations for multiple agents at once
* Monitor agent status
* Management console

### Project requirements

At the time of the proposal, ConfigServer offered limited deployment options and management features. The project called for full-stack development to improve the user experience in three areas.

* Manage multiple agent groups and let agents report alarms.
* Support distributed deployments and ready-to-use container deployments.
* Update the web console to support multiple agent groups, agent monitoring and ConfigServer self-monitoring.

## Project mentor

Xuanyang. For questions about the current version, visit [GitHub Discussions](https://github.com/alibaba/loongcollector/discussions).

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

[Using ConfigServer](../../../config-server/usage-instructions.md)
