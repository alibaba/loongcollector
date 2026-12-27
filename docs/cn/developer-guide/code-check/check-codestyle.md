# 检查代码规范

## 检查 Go 代码规范

仓库使用 [golangci-lint](https://golangci-lint.run/)，版本见 [Makefile](https://github.com/alibaba/loongcollector/blob/main/Makefile) 的 `GO_LINT_VERSION`。在已配置 Go 工具链的独立工作树中执行。以下目标会运行 `clean`，清理构建产物，并可能更新 Go 模块文件。

`tools` 目标在工具缺失或版本不匹配时可能下载并执行 golangci-lint 安装脚本，或安装 `addlicense@latest`。请在可信的隔离环境中运行，核对下载来源和版本，使用独立的 `GOPATH`，避免覆盖共享的 `$(go env GOPATH)/bin` 下的工具。

```bash
make lint
```

根模块的 `SCOPE` 默认为 `.`。例如，下面的命令将根模块检查范围缩小到限流处理器。根模块检查通过后，Makefile 还会检查 `pkg` 和 `test` 两个独立模块。

```bash
make lint SCOPE=./plugins/processor/ratelimit
```

只检查其中一个子模块时可在仓库根目录运行 `make lint-pkg` 或 `make lint-e2e`。提交前请检查 `git status --short`，确认没有意外的依赖或生成文件变更。
