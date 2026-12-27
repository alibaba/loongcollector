# Contribution guide

Welcome to the LoongCollector community! Thank you for contributing code, documentation, and examples.

Since we open sourced LoongCollector, many people have taken an interest in the project. Every issue and every pull request (PR) helps it grow. We hope more of you will join us in making LoongCollector better.

## Code of conduct

Please read and agree to follow the [Alibaba Open Source Code of Conduct](https://github.com/alibaba/community/blob/master/CODE_OF_CONDUCT_zh.md) when contributing. Help us keep our community open, transparent, and welcoming.

## How to contribute

We welcome contributions of all sizes, from fixing a typo or a bug to adding a new feature. You can contribute code, documentation, examples, and other forms of community support. We also value integrations with other open source projects and welcome contributions in that area.

### Where should I start?

If this is your first contribution, try a small task from our [good first issue](https://github.com/alibaba/loongcollector/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22) list.

Leave a comment on the issue saying you would like to work on it. Then follow the GitHub workflow below to address the issue and submit a PR. After review, the maintainers can merge your contribution into main.

### GitHub workflow

We develop on the main branch, which can be unstable. We archive stable versions under [Releases](https://github.com/alibaba/loongcollector/releases) and create a corresponding [tag](https://github.com/alibaba/loongcollector/tags) for each release.

#### Open or claim an issue

We use GitHub [Issues](https://github.com/alibaba/loongcollector/issues) and [Pull Requests](https://github.com/alibaba/loongcollector/pulls) to track requests and problems. Open an issue to propose a new feature, improve existing functionality, report a bug, suggest documentation changes, or share an idea. You can also volunteer for an existing issue.

Use the issue template so we can understand your request. Indicate the relevant [labels](#labels) to help us categorize it. For a bug, include the version, platform, steps to reproduce, actual result, and expected result. Remove sensitive information from configurations and logs.

#### Discuss the design

For a major change such as a module refactor or a new component, **start a detailed discussion and document your design, the problem it solves, and its intended use. Reach agreement before implementing it.** Share your design in the issue or the [Ideas category on GitHub Discussions](https://github.com/alibaba/loongcollector/discussions/categories/ideas). If you need help, scan the QR code below to join our DingTalk group. We can arrange a one-on-one conversation.

For smaller changes, briefly describe the design in the issue.

#### Develop and test

Once the design is ready, you can begin development. Contributors typically follow these steps.

1. Fork [LoongCollector](https://github.com/alibaba/loongcollector) to your GitHub account.
2. Develop and test in your fork.
    1. Keep your main branch in sync with the main branch of the upstream repository.
    2. Clone your fork locally.
    3. Create a new branch and make your changes. **Add [unit tests](../developer-guide/test/unit-test.md) or [end-to-end tests](../developer-guide/test/e2e-test.md) for changes to functionality.** For documentation, check links, parameters, and examples, and update both the Chinese and English pages.
    4. Commit your changes locally. **Keep commit messages concise and consistent, and use an email address associated with your GitHub account.**
    5. Push the branch to your fork.
3. Open a [pull request (PR)](https://github.com/alibaba/loongcollector/pulls) against the main branch of LoongCollector. For substantial changes, link the PR to its issue.

    1. Before submitting the PR, check [code and documentation style](../developer-guide/codestyle.md), [coding conventions](../developer-guide/code-check/check-codestyle.md), [dependency licenses](../developer-guide/code-check/check-dependency-license.md), and [file licenses](../developer-guide/code-check/check-license.md).
    2. For independent features and critical bug fixes, include a [changelog entry](https://github.com/alibaba/loongcollector/blob/main/CHANGELOG.md) to help us manage releases.

Keep your PR focused. If the change is large, consider splitting it into separate PRs by feature.

For your first PR, sign the contributor license agreement (CLA) by following the automated instructions on the PR page. Continuous integration (CI) starts when you submit the PR. Make sure all checks pass. When everything is ready, we will assign one or more reviewers. After approval, the PR can be merged into main.

When merging the PR, squash redundant commits into one and keep the final commit message concise and consistent.

After cloning your fork for the first time, run the following commands in your local repository. If an `upstream` remote already exists, check it with `git remote -v` and skip the command that adds the remote.

```bash
git remote add upstream https://github.com/alibaba/loongcollector.git
git fetch upstream main
git switch --no-track -c docs/update-example upstream/main
```

The Chinese documentation checks require Python 3 and PyYAML. Run them from the repository root.

```bash
python3 scripts/check_docs_cn_relative_links.py
python3 scripts/validate_docs_cn_plugin_samples.py
```

#### Labels

We use labels to organize issues, PRs, and discussions. Apply the relevant [labels](https://github.com/alibaba/loongcollector/labels) if you can. If you lack permission to add labels, describe the type of contribution in the body.

* Use feature for new features.
* Use enhancement for improvements to existing functionality.
* Use good first issue for work suitable for new contributors.
* Use bug for defects.
* Use test for testing frameworks and test cases.
* Use config example for [configuration examples or Kubernetes deployments](#config).
* Use documentation for changes to the docs.
* Use awesome ilogtail for [case studies](#case).
* Use question for help requests and answers. We recommend starting with [Discussions](https://github.com/alibaba/loongcollector/discussions).

Two additional labels help identify work of particular interest.

* Use community when we welcome contributions from the community.
* Use core for work on core functionality.

#### Code review

A committer reviews all code changes. We recommend the following principles.

* Readability. Follow our [coding guidelines](../developer-guide/codestyle.md) and [documentation guidelines](../developer-guide/plugin-development/plugin-docs/plugin-doc-templete.md).
* Design. Write concise, reusable code with a clear design.
* Testing. Cover important code with unit and end-to-end tests. Use coverage to help assess the tests.

### Share configurations <a href="#config" id="config"></a>

You can also contribute to our collection of configuration templates.

The `example_config/data_pipelines` directory contains examples for specific scenarios, especially the use of processor and aggregator plugins. If you have experience processing common logs such as Apache or Spring Boot logs, use the existing examples and the [README](../../../example_config/README.en.md) as a guide.

The `k8s_templates` directory contains complete Kubernetes deployment examples, organized by input and flusher plugin, from the source through processing to the destination. If you have experience deploying pipelines to destinations such as Elasticsearch or ClickHouse, see the examples and the [README](../../../k8s_templates/README.en.md). Some examples target older versions. Specify the image and environment you tested. For current deployment instructions, see the [Kubernetes quick start](../installation/start-with-k8s.md).

### Share a case study <a href="#case" id="case"></a>

We would love to hear how you use LoongCollector. We run the [iLogtail community column](https://www.zhihu.com/column/c_1533139823409270785) on Zhihu and welcome articles about your experience.

1. Write a Zhihu article, such as [Understanding the architecture of log collection in SAE](https://zhuanlan.zhihu.com/p/557591446).
2. Submit your article to the iLogtail community column.
3. Add the article to [Case studies](../awesome-loongcollector/awesome-loongcollector-getting-started.md#case-studies) on GitHub and open a PR with the `awesome ilogtail` label.

### Join community discussions

If you run into a problem with LoongCollector, visit [Discussions](https://github.com/alibaba/loongcollector/discussions). You are also welcome to help other users answer their questions.

Choose the category that fits your topic.

* Announcements carries official LoongCollector news.
* Help is for questions about using LoongCollector.
* Ideas is a place to share suggestions at any time.
* Polls lets you take part in community votes.
* Show and tell is for sharing anything you have built around LoongCollector, including small tools.

## Contact us

<img alt="LoongCollector community chat group" src="https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/chatgroup/chatgroup.png" style="width: 60%; height: 60%" />
