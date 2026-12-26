# Coding style

Follow the [Google C++ Style Guide](https://google.github.io/styleguide/cppguide.html) for C++. The repository's [`.clang-format`](https://github.com/alibaba/loongcollector/blob/main/.clang-format) defines the exact formatting rules. For Go, see [Effective Go](https://go.dev/doc/effective_go).

Use [markdownlint](https://github.com/DavidAnson/markdownlint) with the repository's [`.markdownlint.json`](https://github.com/alibaba/loongcollector/blob/main/.markdownlint.json). The current configuration allows long lines and inline HTML. It checks for duplicate headings only under the same parent.

## Format C++ code

Run the command from the repository root, replacing the path with the files you changed. The `-i` option edits files in place. Review the diff afterward.

```bash
clang-format -i core/logtail.cpp
git diff -- core/logtail.cpp
```

## Format Go code

Format only the source files you changed. Skip generated Protobuf files and third-party code. Preview changes using `gofmt -d`, then write them with `-w`.

```bash
gofmt -d plugins/processor/ratelimit/processor_rate_limit.go
gofmt -w plugins/processor/ratelimit/processor_rate_limit.go
```

## Format Markdown

Check edited files with markdownlint in your editor. Keep the table of contents and relative links in sync, and specify a language for code blocks. Run the [documentation checks](https://github.com/alibaba/loongcollector/blob/main/.github/workflows/docs-cn-check.yaml) from the repository root with Python 3 and PyYAML.

```bash
python3 scripts/check_docs_cn_relative_links.py
python3 scripts/validate_docs_cn_plugin_samples.py
```

The first command checks relative links in the Chinese documentation. The second parses JSON and YAML examples on Chinese plugin pages. Once the configurations parse, verify the results with the target collector version.
