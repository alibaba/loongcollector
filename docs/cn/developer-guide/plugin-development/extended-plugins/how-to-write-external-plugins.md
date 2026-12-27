# 如何开发外部私有插件

## 场景

可将 Go 插件维护在独立仓库中，通过插件引用配置把它编译进 `libGoPluginBase.so`。更新 LoongCollector 时，用目标提交的接口重新编译并测试插件。运行时仅添加一份 YAML 不会加载尚未编译的 Go 包。

## 步骤

下面开发名为 `service_example_plugin` 的输入插件，定期产生一条指标。假设 `loongcollector/` 和 `my_plugins/` 是同一级目录。`example.com/my_plugins` 为示例模块路径，实际发布时请替换为自己的模块路径。

### 1. 初始化 Go 工程

从 `loongcollector/` 的上一级目录运行，使用符合 [`pkg/go.mod`](https://github.com/alibaba/loongcollector/blob/main/pkg/go.mod) 要求的 Go 工具链。

```bash
mkdir my_plugins
cd my_plugins
go mod init example.com/my_plugins
```

### 2. 引入插件 API（Go module）

插件接口属于独立模块 `github.com/alibaba/ilogtail/pkg`。本地开发可使用 Go 工作区同时加载插件和目标提交的 `pkg`，避免从其他发布版本解析接口。

```bash
go work init . ../loongcollector/pkg
go env GOWORK
```

以下步骤在 `my_plugins/` 下操作。`go.work` 仅用于本地联调。发布插件模块时，需在其 `go.mod` 中声明可解析的依赖版本，脱离本地工作区验证构建。

### 3. 创建插件目录

```bash
mkdir example_plugin
```

### 4. 编写插件代码

将以下代码保存到 `example_plugin/input.go`。插件在 `Init` 中校验毫秒间隔，`StartService` 启动定时器，`Stop` 通知采集协程退出并等待它结束。框架异步调用 `StartService`，快速重载时 `Stop` 可能先执行。此示例对每个实例只启动一次，停止后拒绝再次启动，重载时使用新实例。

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

### 5. 添加 init 函数，注册插件

在同一文件末尾追加以下代码。每份采集配置通过创建函数取得独立的插件实例。`IntervalMs` 默认为 5000 毫秒。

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

没有测试文件时，`go test` 只检查包能否构建。测试应覆盖间隔非正或溢出、正常输出、重复停止、停止早于启动以及并发启动和停止。用 `go test -race ./example_plugin` 排查数据竞争。

### 6. 在模块根目录创建引用全部插件的 Go 文件（可选）

同一模块提供多个插件时，可以在 `my_plugins/all.go` 中用空白导入统一注册。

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

### 7. 编写插件引用配置文件

回到 `loongcollector/` 根目录，创建或合并 `external_plugins.yml`。在开发机直接构建时可用 `path` 引用本地模块，`v0.0.0` 是配合本地替换使用的版本号。

```yaml
plugins:
  common:
    - gomod: example.com/my_plugins v0.0.0
      import: example.com/my_plugins/example_plugin
      path: ../my_plugins
```

从仓库根目录执行以下命令检查生成的导入文件。最后一次构建后再次核对目标包是否出现在生成文件中。构建工具会更新模块文件和生成文件，请在独立的开发副本中操作。

构建私有插件前，请配置可信的模块源和 `GOPRIVATE`。不要在包含私有依赖的副本中执行 `make check-dependency-licenses`。该目标会导入外部插件，随后用 `wget` 对外查询新增模块的许可证，`GOPRIVATE` 对这些请求无效。请在本地核对私有依赖，详见[依赖包许可证检查](../../code-check/check-dependency-license.md)。

```bash
(
  set -eu
  test -s external_plugins.yml
  make import_plugins
  grep -F '"example.com/my_plugins/example_plugin"' plugins/all/all.go
)
```

从仓库根目录构建 Docker 镜像时，`COPY . .` 只包含构建上下文中的文件，无法直接使用宿主机的绝对路径或上下文之外的相对路径（例如 `../my_plugins`）。发布私有模块并配置好构建环境的只读访问权限后，可改用以下配置，替换模块地址和版本。如果采用第 6 步的 `all.go`，`import` 可以指向模块根包。

```yaml
plugins:
  common:
    - gomod: example.com/my_plugins v1.0.0
      import: example.com/my_plugins
```

按[编译](../../../installation/sources/build.md)构建并部署匹配的主程序和插件库。加载以下配置，确认标准输出出现 `example_value` 指标。插件引用配置的细节见[自定义内置插件](how-to-custom-builtin-plugins.md)。

```yaml
enable: true
inputs:
  - Type: service_example_plugin
    IntervalMs: 1000
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
