# 检查文件许可证

LoongCollector 使用 [Apache License 2.0](https://github.com/alibaba/loongcollector/blob/main/LICENSE)。新增源码时，请按同目录文件的格式添加许可证头。检查范围和排除规则见 [`scripts/package_license.sh`](https://github.com/alibaba/loongcollector/blob/main/scripts/package_license.sh)。

## 检查许可证

在仓库根目录运行。该目标会执行 `clean`、准备工具并重新生成插件导入文件，请使用独立工作树。检查输出保存在 `license_coverage.txt` 中。

`tools` 目标在工具缺失或版本不匹配时可能下载并执行 golangci-lint 安装脚本，或安装 `addlicense@latest`。请在可信的隔离环境中运行，核对下载来源和版本，使用独立的 `GOPATH`，避免覆盖共享的 `$(go env GOPATH)/bin` 下的工具。

```bash
make check-license
```

可以用 `SCOPE` 限定传给许可证检查工具的目录。它不会限制 `clean` 的范围。

```bash
make check-license SCOPE=./plugins/processor/ratelimit
```

`make check-license` 通过 `tee` 保存输出。请核对终端和 `license_coverage.txt` 中的报错及文件列表，单看 Make 的退出码可能漏掉检查失败。若需要在 CI 中使用检查工具的退出码，请在 `$(go env GOPATH)/bin/addlicense` 已安装后直接运行脚本，例如：

```bash
./scripts/package_license.sh check ./plugins/processor/ratelimit
```

## 添加许可证

`make license` 会修改缺少许可证头的文件。建议先检查，再限定到本次新增源码所在的目录，最后核对修改结果。

```bash
make license SCOPE=./plugins/processor/ratelimit
git diff -- plugins/processor/ratelimit
make check-license SCOPE=./plugins/processor/ratelimit
```
