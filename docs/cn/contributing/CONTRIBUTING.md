# 贡献指南

欢迎为 LoongCollector 贡献代码、文档、测试和使用案例。复现问题、核对示例、解答使用疑问也能帮助其他开发者。

## 行为准则

参与社区贡献前，请阅读并遵守[阿里巴巴开源行为准则](https://github.com/alibaba/community/blob/master/CODE_OF_CONDUCT_zh.md)。

## 贡献流程

提交前请先搜索已有的 Issue、PR 和讨论，了解相关背景和正在进行的工作。

### 如何入手？

初次贡献可以从 [good first issue](https://github.com/alibaba/loongcollector/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22) 中挑选合适的任务。在 Issue 下留言说明参与意愿和准备采取的做法，确认没有其他人重复开发。

### GitHub 完整工作流

`main` 是开发分支。稳定版本的安装包和变更说明见 [Releases](https://github.com/alibaba/loongcollector/releases)，对应源码见 [Tags](https://github.com/alibaba/loongcollector/tags)。

#### 创建/认领 Issue

通过 [Issues](https://github.com/alibaba/loongcollector/issues) 跟踪缺陷、功能需求和文档问题。新建时请按模板填写。报告缺陷时，提供版本、平台、最小脱敏配置、复现步骤、实际结果和期望结果。请从配置、运行日志和截图中删除凭证与敏感数据。

#### 设计交流

添加组件、重构模块或改变现有行为前，请在 Issue 或 [Ideas](https://github.com/alibaba/loongcollector/discussions/categories/ideas) 中说明要解决的问题、设计、兼容性和验证计划。与维护者达成一致后再进行较大改动。小幅修订可在对应的 Issue 或 PR 中说明原因。

#### 开发测试

1. 在 GitHub 上 Fork [LoongCollector](https://github.com/alibaba/loongcollector)，克隆个人仓库。将上游仓库添加为 `upstream`，从最新的 `upstream/main` 创建开发分支。
2. 在分支上修改并验证。功能变更请补充[单元测试](../developer-guide/test/unit-test.md)或 [E2E 测试](../developer-guide/test/e2e-test.md)。文档变更请核对链接、参数和示例，并同步对应的中英文页面。
3. 按变更范围检查[代码和文档风格](../developer-guide/codestyle.md)、[编码规范](../developer-guide/code-check/check-codestyle.md)、[依赖许可证](../developer-guide/code-check/check-dependency-license.md)和[文件许可证](../developer-guide/code-check/check-license.md)。独立特性或关键缺陷修复请更新 [Changelog](https://github.com/alibaba/loongcollector/blob/main/CHANGELOG.md)。
4. 使用与 GitHub 账号关联的提交邮箱，写明修改内容，提交并推送到个人仓库。在上游仓库向 `main` 发起 [Pull Request](https://github.com/alibaba/loongcollector/pulls)。写清问题、方案和验证结果。较大变更请关联讨论过的 Issue。
5. 按 PR 页面提示完成所需的贡献者协议和检查，处理 CI 失败与评审意见。继续向同一分支推送修订，合入时整理多余的提交记录。

首次从个人 Fork 克隆后，可在本地仓库执行以下命令。若已有 `upstream`，请先用 `git remote -v` 核对地址，跳过添加远端的命令。

```bash
git remote add upstream https://github.com/alibaba/loongcollector.git
git fetch upstream main
git switch --no-track -c docs/update-example upstream/main
```

中文文档检查需要 Python 3 和 PyYAML，请在仓库根目录执行。

```bash
python3 scripts/check_docs_cn_relative_links.py
python3 scripts/validate_docs_cn_plugin_samples.py
```

#### 标签

[仓库标签](https://github.com/alibaba/loongcollector/labels)帮助维护者分类 Issue 和 PR。如果您没有设置标签的权限，在正文中说明类型即可。

| 适用场景 | 标签 |
| --- | --- |
| 新特性、现有功能改进 | `feature`、`enhancement` |
| 缺陷、测试、文档 | `bug`、`test`、`documentation` |
| 适合初次贡献、希望社区协助 | `good first issue`、`help wanted`、`community` |
| 核心功能、构建、性能 | `core`、`build`、`performance` |
| [配置分享](#config)、[案例分享](#case) | `config example`、`awesome ilogtail` |
| 使用问题 | `question` |

#### Code review

提交前请从使用者和维护者的角度检查改动。

* 代码是否遵循[代码规范](../developer-guide/codestyle.md)，文档是否符合[插件文档规范](../developer-guide/plugin-development/plugin-docs/plugin-doc-templete.md)？
* 新配置是否有明确的默认值、失败行为和兼容性说明？
* 测试是否覆盖正常路径、边界条件、配置更新和错误恢复？其他人能否按 PR 中的步骤复现结果？

### 配置分享 <a href="#config" id="config"></a>

[example_config](../../../example_config/README.md) 收录典型采集流程。分享处理或聚合示例时，请提供所需插件、脱敏输入、完整配置和输出。

[k8s_templates](../../../k8s_templates/README.md) 收录 Kubernetes 部署示例。部分文件面向历史版本。请注明验证过的镜像、容器运行时、权限和挂载要求。当前部署流程见 [Kubernetes 快速入门](../installation/start-with-k8s.md)。

### 案例分享 <a href="#case" id="case"></a>

欢迎在 [Show and tell](https://github.com/alibaba/loongcollector/discussions/categories/show-and-tell) 分享实践案例，也可以通过 PR 将已公开的文章链接和简介加入[案例分享](../awesome-loongcollector/awesome-loongcollector-getting-started.md#案例分享)。建议说明应用场景、验证版本、部署规模、关键配置和观察到的结果。

### 参与社区讨论

[Discussions](https://github.com/alibaba/loongcollector/discussions) 的 `Announcements` 发布社区公告，`Help` 接收使用问题，`Ideas` 讨论方案，`Polls` 收集意见，`Show and tell` 展示相关工作。

## 联系我们

<img src="https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/chatgroup/chatgroup.png" alt="LoongCollector 社区交流群" style="width: 60%; height: 60%" />
