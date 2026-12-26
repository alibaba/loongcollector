# Check file licenses

LoongCollector uses the [Apache License 2.0](https://github.com/alibaba/loongcollector/blob/main/LICENSE). When adding source files, follow the license header format in the same directory. See [`scripts/package_license.sh`](https://github.com/alibaba/loongcollector/blob/main/scripts/package_license.sh) for the scope and exclusions.

## Check license headers

Run this target from the repository root in a separate worktree. It runs `clean`, prepares tools, regenerates plugin imports, and saves the results in `license_coverage.txt`.

If tools are missing or versions differ, the `tools` target may download and run the golangci-lint installer or install `addlicense@latest`. Use a trusted, isolated environment. Verify the download sources and versions, and set a separate `GOPATH` to avoid overwriting shared tools in `$(go env GOPATH)/bin`.

```bash
make check-license
```

Set `SCOPE` to restrict the directory passed to the license checker. This does not limit the scope of `clean`.

```bash
make check-license SCOPE=./plugins/processor/ratelimit
```

`make check-license` saves output through `tee`. Review errors and file lists in both the terminal and `license_coverage.txt`. The Make exit status alone can miss failures. To use the checker's exit status in CI, install `$(go env GOPATH)/bin/addlicense` and run the script directly as shown below.

```bash
./scripts/package_license.sh check ./plugins/processor/ratelimit
```

## Add license headers

`make license` modifies files that lack a license header. Run the check first, limit the changes to the directory containing your new source files, and review the diff.

```bash
make license SCOPE=./plugins/processor/ratelimit
git diff -- plugins/processor/ratelimit
make check-license SCOPE=./plugins/processor/ratelimit
```
