# 代码风格

C++ 代码参考 [Google C++ 风格指南](https://google.github.io/styleguide/cppguide.html)，具体格式由仓库的 [`.clang-format`](https://github.com/alibaba/loongcollector/blob/main/.clang-format) 控制。Go 代码参考 [Effective Go](https://go.dev/doc/effective_go)。

Markdown 使用 [markdownlint](https://github.com/DavidAnson/markdownlint) 和仓库的 [`.markdownlint.json`](https://github.com/alibaba/loongcollector/blob/main/.markdownlint.json)。当前配置关闭行长限制和内联 HTML 限制，只在同一父标题下检查重复标题。

## 格式化 C++ 代码

在仓库根目录执行以下命令，将路径替换为本次修改的文件。`-i` 会直接改写文件，请检查差异。

```bash
clang-format -i core/logtail.cpp
git diff -- core/logtail.cpp
```

## 格式化 Go 代码

只格式化本次修改的源文件，跳过生成的 Protobuf 文件和第三方代码。下例使用 `gofmt -d` 预览差异，确认后用 `-w` 写入。

```bash
gofmt -d plugins/processor/ratelimit/processor_rate_limit.go
gofmt -w plugins/processor/ratelimit/processor_rate_limit.go
```

## 格式化 Markdown

可以在编辑器中使用 markdownlint 检查修改过的文件。编辑文档时保持目录和相对链接一致，为代码块标注语言。使用安装了 PyYAML 的 Python 3 环境，在仓库根目录运行[文档检查](https://github.com/alibaba/loongcollector/blob/main/.github/workflows/docs-cn-check.yaml)。

```bash
python3 scripts/check_docs_cn_relative_links.py
python3 scripts/validate_docs_cn_plugin_samples.py
```

前一条检查中文文档的相对链接，后一条检查中文插件页的 JSON 和 YAML 示例。配置能被解析后，还需要使用目标版本的采集器验证运行结果。
