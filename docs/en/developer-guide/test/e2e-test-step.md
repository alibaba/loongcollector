# Add an end-to-end test step

Each test action corresponds to a Gherkin step. The engine registers regular expressions and handlers through [`ScenarioInitializer`](https://github.com/alibaba/loongcollector/blob/main/test/engine/steps.go). Check whether a combination of existing steps can perform your test before adding a step.

## Available test steps

The table lists common forms. Keep the braces in the step text. For multiline configuration or assertions, follow the step immediately with a doc string enclosed in `"""`.

| Type | Example | Purpose |
| --- | --- | --- |
| Given | `{docker-compose} environment` | Initialize the Compose environment. |
| Given | `loongcollector depends on containers {mysql}` | Declare required containers. |
| Given | `loongcollector container mount {./input.log} to {/root/test/input.log}` | Mount a test file at the specified path. |
| Given | `loongcollector container environment {APP_ENV} {test}` | Set container environment variables. |
| Given | `loongcollector expose port {9000} to {9000}` | Configure port mappings. |
| Given | `{demo} local config as below` | Provide a local collection configuration in a doc string. |
| Given | `{demo} onetime pipeline local config as below` | Specify a one-time collection configuration. |
| Given | `{demo} http config as below` | Add a configuration over HTTP. |
| Given | `remove http config {demo}` | Remove a configuration over HTTP. |
| Given | `subcribe data from {grpc} with config` | Choose a subscriber. Use the registered spelling `subcribe`. |
| When | `start docker-compose {processor_v2}` | Start services from the scenario directory. |
| When | `generate {100} regex logs to file {input.log}, with interval {10}ms` | Write test logs for regular expressions to a file. |
| When | `generate {10} json logs to file {input.log}, with interval {20}ms` | Generate JSON test logs. |
| Then | `there is {100} logs` | Assert the total number of logs. |
| Then | `there is at least {5} logs` | Assert that at least the specified number of logs arrived. |
| Then | `the log fields match kv` | Check field values against a doc string. |
| Then | `the log labels match as below` | Check tags. |
| Then | `the log is in order` | Check log order. |

## Add a new step

Use the existing log count step as a model. Choose a new step name and pattern that cannot match the same text as an existing step.

### 1. Write the handler

Implement assertions in `test/engine/verify/`. In [`LogCount`](https://github.com/alibaba/loongcollector/blob/main/test/engine/verify/count.go), the engine gets the start time from the context, calls the subscriber's `GetData`, counts `Batch.Records`, and retries until the timeout. The handler can take a `context.Context` and captured arguments, then return the updated context and an error.

The function below reuses the existing count check and rejects nonpositive values. Place it in the `verify` package.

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

### 2. Register the handler

Add the following line to the `ScenarioInitializer` function in `test/engine/steps.go`. The expression has one capture group. Godog passes the matching number to `expected`.

```go
ctx.Then(`^exactly \{(\d+)\} nonempty batch records$`, verify.PositiveLogCount)
```

### 3. Use the step in a feature file

Add an assertion to a scenario with a fixed log count. For example, use this step when the source sends exactly 100 records.

```gherkin
Then exactly {100} nonempty batch records
```

Follow [End-to-end tests](e2e-test.md) to run the scenario. Cover both success and failure and check that a mismatched count reports the actual value after the timeout.
