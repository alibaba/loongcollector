# E2E 测试：如何添加新的测试行为

每个测试行为对应一个 Gherkin 步骤。引擎通过 [`ScenarioInitializer`](https://github.com/alibaba/loongcollector/blob/main/test/engine/steps.go) 注册正则表达式和处理函数。编写新步骤前，先检查已有步骤能否组合完成验证。

## 目前支持的测试行为

下表列出常用写法。花括号属于步骤文本，使用时保留。需要多行配置或断言的步骤要紧跟一段用 `"""` 包围的文档字符串。

| 类型 | 示例 | 作用 |
| --- | --- | --- |
| Given | `{docker-compose} environment` | 初始化 Compose 环境。 |
| Given | `loongcollector depends on containers {mysql}` | 声明依赖的容器。 |
| Given | `loongcollector container mount {./input.log} to {/root/test/input.log}` | 将用例文件挂载到指定位置。 |
| Given | `loongcollector container environment {APP_ENV} {test}` | 设置容器环境变量。 |
| Given | `loongcollector expose port {9000} to {9000}` | 配置端口映射。 |
| Given | `{demo} local config as below` | 在文档字符串中提供本地采集配置。 |
| Given | `{demo} onetime pipeline local config as below` | 指定一次性采集配置。 |
| Given | `{demo} http config as below` | 通过 HTTP 添加配置。 |
| Given | `remove http config {demo}` | 通过 HTTP 移除配置。 |
| Given | `subcribe data from {grpc} with config` | 选择订阅器，按已注册的拼写使用 `subcribe`。 |
| When | `start docker-compose {processor_v2}` | 从用例目录启动服务。 |
| When | `generate {100} regex logs to file {input.log}, with interval {10}ms` | 向指定文件写入正则测试日志。 |
| When | `generate {10} json logs to file {input.log}, with interval {20}ms` | 生成 JSON 测试日志。 |
| Then | `there is {100} logs` | 断言日志总数。 |
| Then | `there is at least {5} logs` | 断言至少收到指定数量的日志。 |
| Then | `the log fields match kv` | 按文档字符串核对字段值。 |
| Then | `the log labels match as below` | 核对标签。 |
| Then | `the log is in order` | 检查日志顺序。 |

## 如何添加新的测试行为

以现有的日志计数步骤为例。扩展时使用新的步骤名称和表达式，避免与已有注册项匹配同一段文本。

### 1. 编写行为函数

在 `test/engine/verify/` 中编写断言。在 [`LogCount`](https://github.com/alibaba/loongcollector/blob/main/test/engine/verify/count.go) 中，引擎从上下文获取起始时间，调用订阅器的 `GetData`，对返回的 `Batch.Records` 计数，并在超时范围内重试。处理函数可接收 `context.Context` 和正则捕获的参数，返回更新后的上下文和错误。

下面的函数复用已有计数逻辑，同时拒绝非正数。将它放在 `verify` 包中。

```go
package verify

import (
    "context"
    "fmt"
)

func PositiveLogCount(ctx context.Context, expected int) (context.Context, error) {
    if expected <= 0 {
        return ctx, fmt.Errorf("expected a positive count, got %d", expected)
    }
    return LogCount(ctx, expected)
}
```

### 2. 注册行为函数

在 `test/engine/steps.go` 的 `ScenarioInitializer` 函数中添加下面一行。表达式只有一个捕获组，Godog 将匹配的数字传入 `expected` 参数。

```go
ctx.Then(`^exactly \{(\d+)\} nonempty batch records$`, verify.PositiveLogCount)
```

### 3. 在配置文件中使用

在会产生固定条数日志的场景中添加断言。例如，上游只发送 100 条日志时可以使用以下步骤。

```gherkin
Then exactly {100} nonempty batch records
```

按 [E2E 测试](e2e-test.md)运行目标场景。测试新增行为时，覆盖成功与失败路径，并确认不匹配的计数会在超时后报告实际值。
