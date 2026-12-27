# Develop a private plugin outside the repository

## Scenario

You can maintain a Go plugin in a separate repository and add it to `libGoPluginBase.so` through the plugin manifest. When updating LoongCollector, rebuild and test the plugin against the target commit's interfaces. Adding YAML at runtime cannot load an uncompiled Go package.

## Steps

This example builds an input named `service_example_plugin` that emits one metric at regular intervals. It assumes `loongcollector/` and `my_plugins/` are sibling directories. Replace the sample module path `example.com/my_plugins` with your own when publishing.

### 1. Initialize a Go project

Run these commands from the parent directory of `loongcollector/` with a Go toolchain that meets the requirements in [`pkg/go.mod`](https://github.com/alibaba/loongcollector/blob/main/pkg/go.mod).

```bash
mkdir my_plugins
cd my_plugins
go mod init example.com/my_plugins
```

### 2. Import the plugin API as a Go module

The plugin interfaces belong to the separate `github.com/alibaba/ilogtail/pkg` module. For local development, load your plugin and the target commit's `pkg` together in a Go workspace to avoid resolving interfaces from a different release.

```bash
go work init . ../loongcollector/pkg
go env GOWORK
```

Run the next steps under `my_plugins/`. Use `go.work` only for local integration. When publishing, declare resolvable dependencies in the module's `go.mod` and verify that it builds outside your workspace.

### 3. Create a plugin directory

```bash
mkdir example_plugin
```

### 4. Implement the plugin

Save the code below as `example_plugin/input.go`. The plugin validates the interval in milliseconds in `Init`, starts a timer in `StartService`, and signals and waits for the collection goroutine in `Stop`. The framework calls `StartService` asynchronously. During a fast reload, `Stop` may run first. This example starts each instance at most once. A stopped instance stays stopped, and a reload uses a new instance.

```go
package example_plugin

import (
    "fmt"
    "sync"
    "time"

    "github.com/alibaba/ilogtail/pkg/models"
    "github.com/alibaba/ilogtail/pkg/pipeline"
)

type MyServiceInput struct {
    IntervalMs int

    mu      sync.Mutex
    stopped bool
    stop    chan struct{}
    done    chan struct{}
}

func (m *MyServiceInput) Init(pipeline.Context) (int, error) {
    const maxMs = int64((1<<63 - 1) / time.Millisecond)
    if m.IntervalMs <= 0 || int64(m.IntervalMs) > maxMs {
        return 0, fmt.Errorf("IntervalMs must be in [1, %d]", maxMs)
    }
    return 0, nil
}

func (*MyServiceInput) Description() string {
    return "Emit one metric per interval"
}

func (m *MyServiceInput) StartService(ctx pipeline.PipelineContext) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    if m.stopped {
        return nil
    }
    if m.stop != nil {
        return fmt.Errorf("service already started")
    }
    m.stop = make(chan struct{})
    m.done = make(chan struct{})
    go m.run(ctx.Collector(), m.stop, m.done)
    return nil
}

func (m *MyServiceInput) run(c pipeline.PipelineCollector, stop, done chan struct{}) {
    defer close(done)
    ticker := time.NewTicker(time.Duration(m.IntervalMs) * time.Millisecond)
    defer ticker.Stop()
    for {
        select {
        case <-stop:
            return
        case now := <-ticker.C:
            metric := models.NewSingleValueMetric(
                "example_value", models.MetricTypeGauge,
                models.NewTagsWithKeyValues("source", "demo"), now.UnixNano(), 1,
            )
            c.Collect(models.NewGroup(models.NewMetadata(), models.NewTags()), metric)
        }
    }
}

func (m *MyServiceInput) Stop() error {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.stopped = true
    if m.stop != nil {
        close(m.stop)
        <-m.done
        m.stop = nil
    }
    return nil
}
```

### 5. Register the plugin in init

Append this code to the same file. Each configuration gets its own plugin instance from the constructor. The default `IntervalMs` is 5000 milliseconds.

```go
func init() {
    pipeline.AddServiceCreator("service_example_plugin", func() pipeline.ServiceInput {
        return &MyServiceInput{IntervalMs: 5000}
    })
}
```

```bash
gofmt -w example_plugin/input.go
go test ./example_plugin
```

Without test files, `go test` checks only whether the package builds. Test nonpositive intervals and overflow, normal output, repeated stops, stopping before startup, and concurrent start and stop calls. Run `go test -race ./example_plugin` to detect races.

### 6. Optionally import all plugins in a Go file at the module root

If a module contains several plugins, register them together using blank imports in `my_plugins/all.go`.

```go
package my_plugins

import _ "example.com/my_plugins/example_plugin"
```

```text
my_plugins/
├── all.go
├── example_plugin/
│   └── input.go
├── go.mod
└── go.work
```

### 7. Write the plugin manifest

Return to the root of `loongcollector/` and create or update `external_plugins.yml`. For a build on the development host, set `path` to the local module directory. Use `v0.0.0` as a placeholder version for the local replacement.

```yaml
plugins:
  common:
    - gomod: example.com/my_plugins v0.0.0
      import: example.com/my_plugins/example_plugin
      path: ../my_plugins
```

From the repository root, run these commands to check the generated imports. Check again for the target package after the final build. Use a separate checkout because the builder updates module files and generated sources.

Configure a trusted module source and `GOPRIVATE` before building private plugins. Do not run `make check-dependency-licenses` in a checkout that includes private dependencies. The target imports external plugins and uses `wget` to look up licenses for new modules on external sites. `GOPRIVATE` does not apply to those requests. Review private dependencies locally. See [Check dependency licenses](../../code-check/check-dependency-license.md).

```bash
(
  set -eu
  test -s external_plugins.yml
  make import_plugins
  grep -F '"example.com/my_plugins/example_plugin"' plugins/all/all.go
)
```

When you build a Docker image from the repository root, `COPY . .` copies only files inside the build context. Host absolute paths and relative paths outside the context, such as `../my_plugins`, are unavailable. After publishing the private module and granting the build environment read-only access, use the following configuration with your module path and version. If you use the `all.go` from step 6, `import` can point to the module's root package.

```yaml
plugins:
  common:
    - gomod: example.com/my_plugins v1.0.0
      import: example.com/my_plugins
```

Follow the [build guide](../../../installation/sources/build.md) to build and deploy a matching executable and plugin library. Load the configuration below and look for the `example_value` metric on stdout. See [Select plugins to include in a build](how-to-custom-builtin-plugins.md) for manifest details.

```yaml
enable: true
inputs:
  - Type: service_example_plugin
    IntervalMs: 1000
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
