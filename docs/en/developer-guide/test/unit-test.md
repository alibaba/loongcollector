# Unit tests

## C++ unit tests

The core uses GoogleTest. You can find the tests in [`core/unittest/`](https://github.com/alibaba/loongcollector/tree/main/core/unittest). Follow the [development environment guide](../development-environment.md) to set up the Linux build container and submodules. Enable tests at the repository root and build the targets you need. For example, run the following commands.

```bash
(
  set -eu
  cmake -S core -B core/build -DBUILD_LOGTAIL_UT=ON -DCMAKE_BUILD_TYPE=Debug
  cmake --build core/build --target yaml_util_unittest --parallel 2
  find core/build -type f -name yaml_util_unittest
)
```

Run the resulting test binaries in an environment with the required dependencies. Check the exit status and any failed assertions. Some tests require additional runtime libraries, files or container permissions. See [Linux CI](https://github.com/alibaba/loongcollector/blob/main/.github/workflows/build-linux.yaml) for the full setup.

### Measuring coverage

1. Build all test targets in the same worktree. Linux test builds enable coverage when `BUILD_LOGTAIL_UT=ON` is set and `BUILD_LOGTAIL_UT_WITH_BENCHMARK` is off.
2. By default, `run_core_ut.sh` runs each test program with `sudo -E`. Linux CI also runs a privileged container with the host root directory mounted. Use these privileges only for trusted code on a dedicated, isolated host without sensitive data. The following commands run from the repository root and disable `sudo` in the script. Use an unprivileged account and adjust concurrency to suit your machine. Some tests, such as those that load eBPF programs, require additional privileges. Rerun tests that fail due to permissions in an isolated environment with the required privileges.

    ```bash
    (
      set -eu
      cmake --build core/build --parallel 2
      RUN_CORE_UT_USE_SUDO=0 MAX_JOBS=2 ./scripts/run_core_ut.sh
    )
    ```

3. Generate a report with gcov and gcovr versions that match your compiler. The following example is for local checks. See the workflow for the exclusions used in CI.

    ```bash
    (
      set -eu
      cd core
      gcovr --root . --exclude '.*unittest.*' --exclude '.*_thirdparty.*' \
        --json coverage.json --json-summary summary.json
    )
    ```

## Go plugin unit tests

### Test framework

Write `*_test.go` files using Go's `testing` package. In [testify](https://github.com/stretchr/testify), use `require` to check prerequisites and `assert` to compare outputs. The root module, `pkg` and `test` each have their own `go.mod`. Check your working directory before running commands.

```bash
(
  set -eu
  go test -short ./plugins/processor/addfields ./plugins/processor/ratelimit
  (cd pkg && go test ./models ./selfmonitor)
  (cd test && go test ./engine/setup/dockercompose ./engine/verify)
)
```

### Test utilities

[`mock.NewEmptyContext`](https://github.com/alibaba/loongcollector/tree/main/plugins/test/mock) creates a context for initialization. For processor tests, build events with `processortest.Log` and run the processor with `processortest.Apply` to retrieve the output. This helper package lives under `plugins/processor/internal`. Only packages in `plugins/processor` and its subdirectories can import it.

Save the following test in `plugins/processor/addfields/docs_test.go` to verify that `IgnoreIfExist` preserves existing fields and adds missing ones.

```go
package addfields

import (
    "testing"

    "github.com/stretchr/testify/require"

    "github.com/alibaba/ilogtail/plugins/processor/internal/processortest"
    "github.com/alibaba/ilogtail/plugins/test/mock"
)

func TestKeepExistingField(t *testing.T) {
    p := &ProcessorAddFields{
        Fields: map[string]string{"source": "new", "region": "west"},
        IgnoreIfExist: true,
    }
    require.NoError(t, p.Init(mock.NewEmptyContext("project", "store", "example")))
    out := processortest.Apply(p, processortest.Log("source", "original"))
    require.Len(t, out, 1)
    require.Equal(t, "original", out[0].GetIndices().Get("source"))
    require.Equal(t, "west", out[0].GetIndices().Get("region"))
}
```

```bash
go test -count=1 -run '^TestKeepExistingField$' ./plugins/processor/addfields
```

### Testing plugin behavior

Cover normal input, empty event groups, missing fields and invalid configurations. For plugins that process only logs, also test mixed event groups and verify that metrics and traces pass through as expected. See the [logging API](../plugin-development/plugin-debug/logger-api.md) for how to assert on error logs.
