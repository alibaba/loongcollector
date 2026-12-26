# 检查依赖包许可证

引入或更新依赖时，请核对上游项目的许可证和仓库 [`licenses/`](https://github.com/alibaba/loongcollector/tree/main/licenses) 中的声明。自动检查只对比依赖清单，仍需人工确认许可条款和归属信息。

## 检查依赖包 License

只在依赖路径全部可公开的独立副本中运行以下命令。先检查 `external_plugins.yml`、`go.mod` 和传递依赖。脚本会用 `wget` 将新增依赖的模块路径直接发往 `pkg.go.dev`，对含 `iLogtail` 的条目还会通过 HTTP 访问派生仓库。`GOPRIVATE` 无法阻止这些请求。涉及私有模块时，请离线核对本地源码、许可证和依赖清单。

在仓库根目录执行。此目标会先清理构建产物并更新插件导入文件，然后依次检查 Go 插件和测试引擎。第一项失败时，修复后重新运行以检查第二项。

```bash
make check-dependency-licenses
```

- `DEPENDENCIES CHECKING IS PASSED` 只表示当前清单比对通过。请确认两个检查项均已运行，并检查 Linux、Windows 和 macOS 各目标的 `go list` 错误。脚本可能在依赖枚举失败后继续运行，修复错误后再核对增删项。
- `SHOULD BE ADDED` 列出缺少声明的依赖。核对实际使用的版本、源码地址和许可证后，补充到输出指定的清单。
- `SHOULD BE REMOVED` 列出不再匹配的条目。先确认依赖确已移除，注意区分平台和构建条件。

## Fork 代码库管理

项目使用 [iLogtail 组织](https://github.com/iLogtail)下的部分派生仓库。引入派生版本时，应记录其来源、改动原因和上游版本。

### go.mod 管理

保留原始模块的导入路径，通过 `replace` 指向派生版本。例如，根目录 [`go.mod`](https://github.com/alibaba/loongcollector/blob/main/go.mod) 对 `metrics` 的配置如下。

```go.mod
require github.com/VictoriaMetrics/metrics v1.23.0

replace github.com/VictoriaMetrics/metrics => github.com/iLogtail/metrics v1.23.0-ilogtail
```

### License 声明

[检查脚本](https://github.com/alibaba/loongcollector/blob/main/scripts/dependency_licenses.sh)会在 `find_licenses/` 下生成检查结果。每次调用都会重建该目录，连续运行两项检查时只保留最后一项的文件。如需存档，先保存终端输出，或分两次执行 [Makefile](https://github.com/alibaba/loongcollector/blob/main/Makefile) 中的脚本命令并分别保存结果。分别核对[插件依赖清单](https://github.com/alibaba/loongcollector/blob/main/licenses/LICENSE_OF_ILOGTAIL_DEPENDENCIES.md)和[测试引擎依赖清单](https://github.com/alibaba/loongcollector/blob/main/licenses/LICENSE_OF_TESTENGINE_DEPENDENCIES.md)。派生版本的条目需要注明上游项目，例如：

```markdown
- [github.com/iLogtail/metrics fork from github.com/VictoriaMetrics/metrics](https://github.com/iLogtail/metrics) based on MIT
```

### 建议

适用于上游的通用修复可先向原项目提交 PR。上游发布包含修复的版本后，验证兼容性，更新依赖及声明，移除已不再需要的 `replace`。
