# E2E 测试

端到端测试在真实进程中加载采集配置，生成输入数据，并验证最终输出。本文介绍仓库中的 Docker Compose 测试路径。

## 工作原理

引擎使用 [Godog](https://github.com/cucumber/godog) 运行 [Gherkin](https://cucumber.io/docs/gherkin/reference/) 描述的场景。`Given` 准备环境和配置，`When` 触发操作，`Then` 验证结果。步骤文本必须与 [`test/engine/steps.go`](https://github.com/alibaba/loongcollector/blob/main/test/engine/steps.go) 的正则表达式匹配，大小写、空格和花括号都可能影响匹配。

## 测试流程

### 环境准备

使用独立 Linux 测试机，准备与 `test/go.mod` 匹配的 Go 工具链、Docker 和 Compose。引擎优先调用 `docker-compose`，找不到时调用 `docker compose`。测试容器会访问 Docker 套接字和宿主机目录，请先检查对应场景的挂载、端口、依赖服务和资源要求。

在仓库根目录执行以下命令构建默认测试镜像。该目标会清理已有构建产物。请使用不含敏感信息的干净副本。下面的命令关闭本机 Go 环境及 Git 配置导入和 SSH Agent 转发，准备工作见[编译](../../installation/sources/build.md)。命令从 [Compose 模板](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/dockercompose/compose.go)读取测试所需的镜像标签，显式设置 `VERSION` 和 `DOCKER_REPOSITORY`，避免误用旧镜像。

```bash
(
  set -eu
  image=$(awk '$1 == "image:" && $2 ~ /^aliyun\/loongcollector:/ {print $2; exit}' \
    test/engine/setup/dockercompose/compose.go)
  test -n "$image"
  make e2edocker VERSION="${image##*:}" DOCKER_REPOSITORY="${image%:*}" \
    DOCKER_BUILD_EXPORT_GO_ENVS=false DOCKER_BUILD_COPY_GIT_CONFIGS=false \
    DOCKER_BUILD_USE_BUILDKIT=false
  docker image inspect "$image" --format '{{.Id}}'
)
```

### 配置文件

在 `test/e2e/test_cases/` 下按功能创建目录，在 `case.feature` 中编写场景。需要其他服务时，在同一目录提供 `docker-compose.yaml`。以下片段取自[处理器用例](https://github.com/alibaba/loongcollector/tree/main/test/e2e/test_cases/processor_v2)，使用目录中的 `content_kv.log`。

```gherkin
Feature: processor event pipeline
  @e2e @docker-compose
  Scenario: VerifyParsedFields
    Given {docker-compose} environment
    Given subcribe data from {grpc} with config
    """
    """
    Given loongcollector container mount {./content_kv.log} to {/root/test/content_kv.log}
    Given {processor-event-kv-case} local config as below
    """
    enable: true
    inputs:
      - Type: metric_debug_file
        InputFilePath: /root/test/content_kv.log
    processors:
      - Type: processor_split_key_value
        SourceKey: content
        Delimiter: " "
        Separator: "="
    """
    When start docker-compose {processor_v2}
    Then there is at least {5} logs
    Then the log fields match kv
    """
    status: "200"
    """
```

- `subcribe` 是已注册的步骤名。空文档字符串使用 gRPC 订阅器的默认配置。引擎负责注入对应输出配置。
- `When start docker-compose` 的参数应与用例目录名一致。文件挂载的源路径相对于用例目录，`InputFilePath` 使用容器内的路径。
- 常规 Compose 入口只选择同时带 `@e2e` 和 `@docker-compose` 的场景，并跳过 `@ebpf`、`@disabled`。性能测试使用[独立入口](benchmark.md)。

### 运行测试

从仓库根目录运行单个用例目录，完整复制下面的命令。请保留子 shell 和 `set -eu`，确保临时目录创建失败时立即停止。

> Compose 引擎会在**宿主机**上清理 `LOCAL_CONFIG_DIR` 中的 YAML 文件和 `GENERATED_LOG_DIR` 中的日志。请始终将两者设为独立的空临时目录。前者未设置时可能清理宿主机主目录中的 YAML，后者未设置时会使用 `/tmp/loongcollector`。引擎还会移除测试进程工作目录中的 `config/` 和 `onetime_pipeline_config/`，请在独立的测试副本中运行。

```bash
(
  set -eu
  cd test
  root=$(mktemp -d /tmp/loongcollector-e2e.XXXXXXXX)
  mkdir "$root/config" "$root/logs"
  export LOCAL_CONFIG_DIR="$root/config" GENERATED_LOG_DIR="$root/logs"
  export WORK_DIR="$PWD"
  printf 'Test directories: %s\n' "$root"
  TEST_CASE=processor_v2 go test -count=1 -v -timeout 30m \
    -run '^TestE2EOnDockerCompose$' ./e2e
)
```

确认日志中实际执行了目标场景。用例筛选为空时，单看退出码可能漏掉配置错误。检查 `test/e2e/report/` 下的引擎日志和采集器日志。准备好全部外部依赖后，可从仓库根目录运行整套 Compose 测试。

```bash
(
  set -eu
  cd test
  root=$(mktemp -d /tmp/loongcollector-e2e.XXXXXXXX)
  mkdir "$root/config" "$root/logs"
  export LOCAL_CONFIG_DIR="$root/config" GENERATED_LOG_DIR="$root/logs"
  export WORK_DIR="$PWD"
  printf 'Test directories: %s\n' "$root"
  unset TEST_CASE
  go test -count=1 -v -timeout 30m \
    -run '^TestE2EOnDockerCompose$' ./e2e
)
```

### 拓展

需要新的测试操作或数据后端时，参阅[添加测试行为](e2e-test-step.md)和[编写订阅器](How-to-add-subscriber.md)。
