# 贡献指南

欢迎来到 LoongCollector 的社区！感谢您为 LoongCollector 贡献代码、文档及案例！

LoongCollector 自从开源以来，受到了很多社区同学的关注。社区的每一个 Issue、每一个 pull request (PR)，都是在为 LoongCollector 的发展添砖加瓦。衷心地希望越来越多的社区同学能参与到 LoongCollector 项目中来，跟我们一起把 LoongCollector 做好。

## 行为准则

参与 LoongCollector 社区贡献，请阅读并同意遵守[阿里巴巴开源行为准则](https://github.com/alibaba/community/blob/master/CODE_OF_CONDUCT_zh.md)，共同营造一个开放透明且友好的开源社区环境。

## 贡献流程

我们随时欢迎任何贡献，无论是简单的错别字修正，BUG 修复还是增加新功能，包括但不限于代码、文档、案例等任何形式的社区互动。我们也同样重视与其它开源项目的结合，欢迎在这方面做出贡献。

### 如何入手？

如果您是初次贡献，可以先从 [good first issue](https://github.com/alibaba/loongcollector/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22) 列表中认领一个相对小的任务来快速参与社区贡献。

认领方式: 您可以直接在相应 Issue 中回复参与意愿，然后参照下面的 GitHub 工作流指引解决 issue 并按照规范提交 PR，通过 review 后即可合入到 main 分支。

### GitHub 完整工作流

我们使用 main 分支作为我们的开发分支，这代表它是不稳定的分支。稳定版本归档在 [Release](https://github.com/alibaba/loongcollector/releases) 中，每发布一个 Release 版本，都会打上对应版本 [Tag](https://github.com/alibaba/loongcollector/tags)。

#### 创建/认领 Issue

我们使用 GitHub [Issues](https://github.com/alibaba/loongcollector/issues) 以及 [Pull Requests](https://github.com/alibaba/loongcollector/pulls) 来管理/追踪需求或者问题。如果您希望开发新的特性、功能完善，或者发现了代码的 BUG，或者文档的增加、完善，或者希望提建议等，都可以创建一个 Issue；也可以认领我们发布出来的一些 Issue。

新建的 Issue 请按照模板规范填写内容，以便我们更好地理解您的需求。请注明对应的[标签](#标签)，方便我们进行分类管理。反馈问题时请提供版本、平台、复现步骤、实际结果与期望结果，并将配置和日志中的敏感信息脱敏。

#### 设计交流

如果您的 PR 包含非常大的变更(比如模块的重构或者添加新的组件)，**请务必发起详细讨论，编写详细的文档来阐述其设计、解决的问题和用途，达成一致后再进行变更**。您可以在 Issue 或 [Discussions ideas](https://github.com/alibaba/loongcollector/discussions/categories/ideas) 中给出详细的设计。如果需要我们的支持可以扫描加入钉钉群，我们可以提供一对一的交流。

对于一些小的变更，也请在 Issue 中简单描述您的设计。

#### 开发测试

设计定稿后，即可进行开发流程。下面是开源贡献者常用的工作流（workflow）：

1. 将 [LoongCollector](https://github.com/alibaba/loongcollector) 仓库 fork 到个人 GitHub 下。
2. 基于个人 fork 分支进行开发、测试工作。详细流程：
    1. 保持个人 main 分支跟 LoongCollector 主仓库 main 分支及时同步。
    2. 将 fork 后的个人仓库 clone 到本地。
    3. 创建新的开发分支，并进行开发。**请为功能变更补充[单元测试](../developer-guide/test/unit-test.md)或 [E2E 测试](../developer-guide/test/e2e-test.md)**。修改文档时，请核对链接、参数和示例，并同步对应的中英文页面。
    4. 在本地提交变更。**注意 commit log 保持简练、规范，提交的 email 需要和 GitHub 的 email 保持一致。**
    5. 将变更 push 到远程个人分支。
3. 向 LoongCollector main 分支创建一个 [pull request (PR)](https://github.com/alibaba/loongcollector/pulls)，在进行较大的变更的时候请确保 PR 有一个对应的 Issue，并进行关联。

    1. 发起 PR 前请进行如下规范性检查：[代码/文档风格](../developer-guide/codestyle.md)、[编码规范](../developer-guide/code-check/check-codestyle.md)、[依赖包许可证](../developer-guide/code-check/check-dependency-license.md)、[文件许可证](../developer-guide/code-check/check-license.md)。
    2. 为了更好地进行版本管理，对于一些独立的特性或者关键BUG修复，请提交[Changelog](https://github.com/alibaba/loongcollector/blob/main/CHANGELOG.md)。

注意一个 PR 尽量不要过于大，如果的确需要有大的变更，可以将其按功能拆分成多个单独的 PR。

若您是初次提交 PR，请先签署 CLA（PR 页面会有自动回复指引）。在提交 PR 后，系统会运行持续集成，请确保所有的 CI 均为 pass 状态。一切就绪后，我们会为 PR 分配一个或多个 reviewer，review通过后即可合入 main。

在合并 PR 的时候，请把多余的提交记录都 squash 成一个，保证最终的提交信息的简练、规范。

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

我们使用标签来进行 Issue、PR、Discussion 的管理。您可以根据实际情况打上对应的[标签](https://github.com/alibaba/loongcollector/labels)。如果没有设置标签的权限，在正文中说明类型即可。

* 全新特性，对应 label: feature。
* 现有功能完善，对应 label: enhancement。
* 适合新手开发，对应 label: good first issue。
* Bug，对应 label: bug。
* 测试框架或测试用例，对应 label: test。
* [配置样例或K8s部署案例](#config)，对应 label: config example。
* 文档（document），对应 label: documentation。
* [案例类](#case)，对应 label: awesome ilogtail。
* 回答、解决问题，对应 label: question。我们建议优先提到 [Discussions](https://github.com/alibaba/loongcollector/discussions) 中讨论。

以下为附加标签：

* 希望社区参与贡献，对应 label: community。
* 核心功能开发或变更，对应 label: core。

#### Code review

所有的代码都需要经过 committer 进行 review。以下是我们推荐的一些原则：

* 可读性：所有提交请遵循我们的[代码规范](../developer-guide/codestyle.md)、[文档规范](../developer-guide/plugin-development/plugin-docs/plugin-doc-templete.md)。
* 优雅性：代码简练、复用度高，有着完善的设计。
* 测试：重要的代码需要有完善的测试用例（单元测试、E2E 测试），对应的衡量标准是测试覆盖率。

### 配置分享 <a href="#config" id="config"></a>

除了共享代码，您也可以为我们的配置样板库做出贡献。

`example_config/data_pipelines`目录包含场景化的采集配置模板，重点突出processor / aggregator插件功能。如您对某些常见日志（如Apache、Spring Boot）的处理有一定心得，可以参考已有样例和[README](../../../example_config/README.md)进行提交。

`k8s_templates`目录包含完整的K8s部署案例，从源到典型处理到输出，以input / flusher插件进行划分。如您对某些常见的日志处理场景（如将数据采集到Elasticsearch、ClickHouse）的部署有一定心得，可以参考已有样例和[README](../../../k8s_templates/README.md)进行提交。部分示例面向历史版本，请注明验证过的镜像和部署环境。当前部署流程见 [Kubernetes 快速入门](../installation/start-with-k8s.md)。

### 案例分享 <a href="#case" id="case"></a>

我们也欢迎您分享任何关于 LoongCollector 的使用案例。我们在知乎建立了专栏 [iLogtail社区](https://www.zhihu.com/column/c_1533139823409270785)，欢迎大家投稿，分享 LoongCollector 的使用案例。

1. 在知乎写文章，例如[一文搞懂 SAE 日志采集架构](https://zhuanlan.zhihu.com/p/557591446)。
2. 推荐自己的文章到“iLogtail社区”专栏。
3. 在 GitHub 上将文章加入[案例分享](../awesome-loongcollector/awesome-loongcollector-getting-started.md#案例分享)并发起 PR，标签选 `awesome ilogtail`。

### 参与社区讨论

如果您在使用 LoongCollector 中遇到任何问题，欢迎到 [Discussions](https://github.com/alibaba/loongcollector/discussions) 进行交流互动。也欢迎在这里帮助其他使用者解答一些使用中的问题。

Discussion 分类：

* Announcements：LoongCollector 官方公告。
* Help：使用 LoongCollector 中遇到问题，想在社区寻求帮助。
* Ideas：关于 LoongCollector 的一些想法，欢迎随时交流。
* Polls：参与社区投票。
* Show and tell：可以在这里展示任何跟 LoongCollector 相关的工作，例如一些小工具等。

## 联系我们

<img alt="LoongCollector 社区交流群" src="https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/chatgroup/chatgroup.png" style="width: 60%; height: 60%" />
