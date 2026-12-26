# Check dependency licenses

When adding or updating a dependency, check its upstream license and the declarations in [`licenses/`](https://github.com/alibaba/loongcollector/tree/main/licenses). The automated check compares dependency lists. Review the license terms and attribution manually.

## Check dependency licenses

Use a separate checkout in which all dependency paths are public. Check `external_plugins.yml`, `go.mod`, and transitive dependencies first. The script uses `wget` to send newly added module paths directly to `pkg.go.dev`. For entries containing `iLogtail`, it also contacts the fork over HTTP. `GOPRIVATE` does not prevent these requests. For private modules, review the local sources, licenses, and dependency lists offline.

Run the command from the repository root. This target cleans build artifacts, updates plugin imports, then checks the Go plugins and test engine in sequence. If the first check fails, fix the issue and rerun the target to reach the second check.

```bash
make check-dependency-licenses
```

- `DEPENDENCIES CHECKING IS PASSED` means only that the current lists match. Confirm that both checks ran and look for `go list` errors for each Linux, Windows, and macOS target. The script can continue after dependency enumeration fails. Resolve these errors before reviewing additions and removals.
- `SHOULD BE ADDED` lists undeclared dependencies. Verify the versions, source URLs, and licenses in use, then update the indicated manifest.
- `SHOULD BE REMOVED` lists entries that no longer match. Check that each dependency has been removed, taking platform and build conditions into account.

## Managing forks

The project uses several forks under the [iLogtail organization](https://github.com/iLogtail). When introducing a fork, document the original source, the reason for the changes, and the upstream version.

### Managing go.mod

Keep the original module import path and use `replace` to point to the fork. The root [`go.mod`](https://github.com/alibaba/loongcollector/blob/main/go.mod) contains the following example for `metrics`.

```go.mod
require github.com/VictoriaMetrics/metrics v1.23.0

replace github.com/VictoriaMetrics/metrics => github.com/iLogtail/metrics v1.23.0-ilogtail
```

### License declarations

The [check script](https://github.com/alibaba/loongcollector/blob/main/scripts/dependency_licenses.sh) writes results to `find_licenses/`. Each invocation recreates this directory, so running both checks in sequence leaves only the files from the last one. To keep the results, save the terminal output or run the two script commands from the [Makefile](https://github.com/alibaba/loongcollector/blob/main/Makefile) separately and archive the results after each run. Review the [plugin dependency list](https://github.com/alibaba/loongcollector/blob/main/licenses/LICENSE_OF_ILOGTAIL_DEPENDENCIES.md) and [test engine dependency list](https://github.com/alibaba/loongcollector/blob/main/licenses/LICENSE_OF_TESTENGINE_DEPENDENCIES.md). Identify the upstream project for each fork as shown below.

```markdown
- [github.com/iLogtail/metrics fork from github.com/VictoriaMetrics/metrics](https://github.com/iLogtail/metrics) based on MIT
```

### Recommendations

Submit generally applicable fixes to the upstream project. Once upstream releases the fix, verify compatibility, update the dependency and its license declaration, and remove any obsolete `replace` directive.
