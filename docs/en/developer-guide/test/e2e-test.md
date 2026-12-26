# End-to-end tests

End-to-end tests load a collection configuration in a running collector, generate input and verify the final output. This guide covers the Docker Compose tests in the repository.

## How it works

The engine uses [Godog](https://github.com/cucumber/godog) to run scenarios written in [Gherkin](https://cucumber.io/docs/gherkin/reference/). `Given` sets up the environment and configuration, `When` triggers an action, and `Then` checks the result. Step text must match the regular expressions in [`test/engine/steps.go`](https://github.com/alibaba/loongcollector/blob/main/test/engine/steps.go). Case, spaces and braces can all affect matching.

## Test workflow

### Prepare the environment

Use a dedicated Linux test machine with a Go toolchain compatible with `test/go.mod`, Docker and Compose. The engine first looks for `docker-compose` and falls back to `docker compose`. Test containers have access to the Docker socket and host directories. Check the mounts, ports, dependent services and resource requirements for each scenario before running it.

Build the default test image from the repository root. This target removes existing build artifacts. Use a clean checkout without sensitive data. The commands below disable host Go environment imports, Git configuration imports, and SSH agent forwarding. See [Build](../../installation/sources/build.md) for prerequisites. They read the expected image tag from the [Compose template](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/dockercompose/compose.go) and set `VERSION` and `DOCKER_REPOSITORY` explicitly to avoid using an old image.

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

### Configuration file

Create a directory for the feature under `test/e2e/test_cases/` and write the scenarios in `case.feature`. If you need other services, add a `docker-compose.yaml` file in the same directory. The following excerpt from the [processor test](https://github.com/alibaba/loongcollector/tree/main/test/e2e/test_cases/processor_v2) uses `content_kv.log` from that directory.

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

- `subcribe` is the registered step name. An empty doc string selects the default gRPC subscriber configuration. The engine injects the corresponding flusher configuration.
- The argument to `When start docker-compose` must match the test directory name. File mount sources are relative to that directory. Set `InputFilePath` to the path inside the container.
- The standard Compose runner selects scenarios tagged with both `@e2e` and `@docker-compose` and skips those tagged with `@ebpf` or `@disabled`. Performance tests use a [separate runner](benchmark.md).

### Run the tests

To run a single test directory from the repository root, copy the entire block below. Keep the subshell and `set -eu` so the test stops immediately if it cannot create a temporary directory.

> The Compose engine deletes YAML files from `LOCAL_CONFIG_DIR` and logs from `GENERATED_LOG_DIR` on the **host**. Always use separate, empty temporary directories. Leaving the first variable unset can cause deletion of YAML files in the host user's home directory. The second defaults to `/tmp/loongcollector`. The engine also removes `config/` and `onetime_pipeline_config/` from the test process's working directory. Use a separate test copy of the repository.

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

Confirm in the logs that the expected scenarios ran. An empty selection can hide a configuration error even when the command exits successfully. Check the engine and collector logs under `test/e2e/report/`. Once all external dependencies are ready, run the full Compose suite from the repository root.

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

### Extending the tests

For new test operations or data backends, see [Add test steps](e2e-test-step.md) and [Write a subscriber](How-to-add-subscriber.md).
