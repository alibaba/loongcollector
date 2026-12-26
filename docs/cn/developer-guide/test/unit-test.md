# 单元测试

## C++ 单元测试

核心代码使用 GoogleTest。测试位于 [`core/unittest/`](https://github.com/alibaba/loongcollector/tree/main/core/unittest)。请先按[开发环境](../development-environment.md)准备 Linux 构建容器和子模块。在仓库根目录开启测试并构建需要的目标，例如：

```bash
(
  set -eu
  cmake -S core -B core/build -DBUILD_LOGTAIL_UT=ON -DCMAKE_BUILD_TYPE=Debug
  cmake --build core/build --target yaml_util_unittest --parallel 2
  find core/build -type f -name yaml_util_unittest
)
```

在满足测试依赖的环境中运行生成的测试程序，检查退出状态和失败断言。部分测试需要额外的运行库、文件或容器权限。完整运行条件见 [Linux CI](https://github.com/alibaba/loongcollector/blob/main/.github/workflows/build-linux.yaml)。

### 单测覆盖率统计

1. 在同一工作树构建所有测试目标。`BUILD_LOGTAIL_UT=ON` 且未开启 `BUILD_LOGTAIL_UT_WITH_BENCHMARK` 时，Linux 测试构建启用覆盖率选项。
2. 默认情况下，`run_core_ut.sh` 使用 `sudo -E` 逐个运行测试程序。Linux CI 还会以特权模式运行容器，并挂载宿主机根目录。仅在不含敏感数据的专用隔离主机上对可信代码使用这些权限。以下命令从仓库根目录执行，禁用脚本中的 `sudo`。请用普通用户运行，按机器容量调整并发度。部分测试（如加载 eBPF 程序）需要额外权限，出现权限错误时请在具备相应权限的隔离环境中补测。

    ```bash
    (
      set -eu
      cmake --build core/build --parallel 2
      RUN_CORE_UT_USE_SUDO=0 MAX_JOBS=2 ./scripts/run_core_ut.sh
    )
    ```

3. 在安装了与编译器匹配的 gcov 和 gcovr 的环境中生成报告。以下是本地检查示例，CI 的排除项见工作流。

    ```bash
    (
      set -eu
      cd core
      gcovr --root . --exclude '.*unittest.*' --exclude '.*_thirdparty.*' \
        --json coverage.json --json-summary summary.json
    )
    ```

## Go 插件单元测试

### 测试框架

使用 Go 的 `testing` 包编写 `*_test.go`。可以使用 [testify](https://github.com/stretchr/testify) 中的 `require` 检查前置条件，用 `assert` 比较输出。根模块、`pkg` 和 `test` 分别包含 `go.mod`，运行命令时请确认工作目录。

```bash
(
  set -eu
  go test -short ./plugins/processor/addfields ./plugins/processor/ratelimit
  (cd pkg && go test ./models ./selfmonitor)
  (cd test && go test ./engine/setup/dockercompose ./engine/verify)
)
```

### 测试工具

[`mock.NewEmptyContext`](https://github.com/alibaba/loongcollector/tree/main/plugins/test/mock) 提供初始化上下文。测试处理器时，可用 `processortest.Log` 构造事件，用 `processortest.Apply` 执行处理并取得输出。这个辅助包位于 `plugins/processor/internal` 下，只能从 `plugins/processor` 及其子目录导入。

下面的测试可放在 `plugins/processor/addfields/docs_test.go` 中，验证 `IgnoreIfExist` 会保留已有字段并写入缺少的字段。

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

### 测试插件行为

覆盖正常输入、空事件组、字段缺失和配置错误。仅处理日志的插件还应测试混合事件组，确认指标和链路数据按约定传递。错误日志的断言方法见[日志接口](../plugin-development/plugin-debug/logger-api.md)。
