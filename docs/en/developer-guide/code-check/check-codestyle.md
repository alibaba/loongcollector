# Check coding style

## Check Go code style

The repository uses [golangci-lint](https://golangci-lint.run/). See `GO_LINT_VERSION` in the [Makefile](https://github.com/alibaba/loongcollector/blob/main/Makefile) for the version. Run the following targets in a separate worktree with Go installed. They run `clean` to remove build artifacts and may update Go module files.

If tools are missing or versions differ, the `tools` target may download and run the golangci-lint installer or install `addlicense@latest`. Use a trusted, isolated environment. Verify the download sources and versions, and set a separate `GOPATH` to avoid overwriting shared tools in `$(go env GOPATH)/bin`.

```bash
make lint
```

The root module's `SCOPE` defaults to `.`. The example below limits the root module check to the rate limit processor. If it passes, the Makefile also checks the separate `pkg` and `test` modules.

```bash
make lint SCOPE=./plugins/processor/ratelimit
```

To check only one submodule, run `make lint-pkg` or `make lint-e2e` from the repository root. Before committing, check `git status --short` for unintended changes to dependencies or generated files.
