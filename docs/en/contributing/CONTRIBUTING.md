# Contributing

Contributions to LoongCollector can include code, documentation, tests, and case studies. Reproducing a bug, checking an example, or answering a question also helps other developers.

## Code of conduct

Read and follow the [Alibaba Open Source Code of Conduct](https://github.com/alibaba/community/blob/master/CODE_OF_CONDUCT_zh.md) before participating.

## Contribution workflow

Search existing issues, pull requests, and discussions for background and related work before submitting a change.

### Where to start

For your first contribution, browse [good first issues](https://github.com/alibaba/loongcollector/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22). Comment on the issue with your proposed approach and check whether someone is already working on it.

### GitHub workflow

Development takes place on `main`. See [Releases](https://github.com/alibaba/loongcollector/releases) for stable packages and release notes, and [Tags](https://github.com/alibaba/loongcollector/tags) for the corresponding source code.

#### Open or claim an issue

Use [Issues](https://github.com/alibaba/loongcollector/issues) to track bugs, feature requests, and documentation problems. Follow the issue template. For a bug, include the version, platform, a minimal redacted configuration, reproduction steps, and the actual and expected results. Remove credentials and sensitive data from configuration files, logs, and screenshots.

#### Discuss the design

Before adding a component, refactoring a module, or changing existing behavior, describe the problem, design, compatibility impact, and verification plan in an issue or in [Ideas](https://github.com/alibaba/loongcollector/discussions/categories/ideas). Agree on major changes with the maintainers first. For smaller changes, explain your reasoning in the issue or pull request.

#### Develop and test

1. Fork [LoongCollector](https://github.com/alibaba/loongcollector) on GitHub and clone your fork. Add the original repository as `upstream` and create a branch from the latest `upstream/main`.
2. Make and test your changes on the branch. For functional changes, add [unit tests](../developer-guide/test/unit-test.md) or [end-to-end tests](../developer-guide/test/e2e-test.md). For documentation changes, check links, parameters, and examples, then update both the Chinese and English pages.
3. As applicable, check [code and documentation style](../developer-guide/codestyle.md), [coding standards](../developer-guide/code-check/check-codestyle.md), [dependency licenses](../developer-guide/code-check/check-dependency-license.md), and [file licenses](../developer-guide/code-check/check-license.md). Update the [changelog](https://github.com/alibaba/loongcollector/blob/main/CHANGELOG.md) for a standalone feature or a critical bug fix.
4. Use an email address associated with your GitHub account. Write a descriptive commit message, commit your changes, and push them to your fork. Open a [pull request](https://github.com/alibaba/loongcollector/pulls) against `main` in the upstream repository. Describe the problem, your solution, and the test results. Link to the design issue for larger changes.
5. Follow the instructions on the pull request to complete any required contributor agreements and checks. Address CI failures and review feedback. Push revisions to the same branch and consolidate unnecessary commits before merging.

After cloning your fork, run these commands in your local repository. If you already have an `upstream` remote, check it with `git remote -v` and skip the command that adds it.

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

#### Tags

[Repository labels](https://github.com/alibaba/loongcollector/labels) help maintainers categorize issues and pull requests. If you cannot apply labels, describe the type of change in the body.

| Use cases | Tags |
| --- | --- |
| New features and enhancements | `feature`, `enhancement` |
| Bugs, tests, and documentation | `bug`, `test`, `documentation` |
| Good first issues and requests for community help | `good first issue`, `help wanted`, `community` |
| Core functionality, builds, and performance | `core`, `build`, `performance` |
| [Configuration examples](#config) and [case studies](#case) | `config example`, `awesome ilogtail` |
| Usage questions | `question` |

#### Code review

Review your changes from the perspectives of both users and maintainers.

* Does the code follow the [coding standards](../developer-guide/codestyle.md) and the documentation follow the [plugin documentation guidelines](../developer-guide/plugin-development/plugin-docs/plugin-doc-templete.md)?
* Do new settings describe defaults, failure behavior, and compatibility?
* Do tests cover normal operation, edge cases, configuration changes, and error recovery? Can someone else reproduce the results from the pull request instructions?

### Share configuration examples <a href="#config" id="config"></a>

The [example_config](../../../example_config/README.en.md) directory contains common collection pipelines. For a processor or aggregator example, include the required plugins, sanitized input, complete configuration, and output.

The [k8s_templates](../../../k8s_templates/README.en.md) directory contains Kubernetes deployment examples, some for earlier versions. Specify the image and container runtime you tested and the permissions and mounts required. For current deployment steps, see the [Kubernetes quick start](../installation/start-with-k8s.md).

### Case studies <a href="#case" id="case"></a>

Share your experience in [Show and tell](https://github.com/alibaba/loongcollector/discussions/categories/show-and-tell) or open a pull request to add a link and summary of a published article to [Case studies](../awesome-loongcollector/awesome-loongcollector-getting-started.md#case-studies). Include the use case, tested version, deployment size, key settings, and observed results.

### Join the discussion

In [Discussions](https://github.com/alibaba/loongcollector/discussions), use `Announcements` for community news, `Help` for usage questions, `Ideas` for proposals, `Polls` for feedback, and `Show and tell` to present your work.

## Contact us

<img src="https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/chatgroup/chatgroup.png" alt="LoongCollector community chat" style="width: 60%; height: 60%" />
