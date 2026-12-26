# Benchmarks

## How it works

Performance tests reuse the [end-to-end test](e2e-test.md) step engine. Docker Compose starts the container under test and cAdvisor. The monitor periodically samples CPU and memory usage and writes both summary statistics and time series.

## Test workflow

### Prepare the environment

Use a dedicated Linux test host with Go, Docker, Compose, and the LoongCollector test image prepared as described in [E2E tests](e2e-test.md#prepare-the-environment). Check the host mounts and ports required by cAdvisor and verify that you can pull the scenario images. Each local performance scenario specifies its image separately in `docker-compose.yaml`. The current LoongCollector scenarios use `aliyun/loongcollector:0.0.1`. If this tag differs from the E2E image tag, update the scenario in your test checkout to use the image you just built and verify its image ID. Reserve enough disk space for inputs and outputs. The data generator also requires Python 3 and Faker from `test/requirements.txt`.

The engine starts the privileged container `gcr.io/cadvisor/cadvisor:v0.49.1` and queries container statistics on local port `8080`. Use an isolated host and keep this port available and inaccessible from outside. If cAdvisor logs `failed to identify the read-write layer ID` and `/api/v1.3/docker` returns an empty object, check the storage driver with `docker info`. This can occur with the [containerd image store](https://docs.docker.com/engine/storage/containerd/). Try a dedicated test host already configured with `overlay2`.

### Configuration file

Local benchmarks run from [`test/benchmark/local`](https://github.com/alibaba/loongcollector/tree/main/test/benchmark/local). Create a directory for each scenario in `test_cases/` with a `case.feature`, a `docker-compose.yaml`, and collector configuration. This example adds a wait for cAdvisor to the [file-to-file test](https://github.com/alibaba/loongcollector/tree/main/test/benchmark/local/test_cases/performance_file_to_file_loongcollector). To run it, replace the scenario's `case.feature` in your test copy with the following content.

```gherkin
@input
Feature: performance file to file LoongCollector
  Performance file to file LoongCollector

  @e2e-performance @docker-compose @loongcollector-file
  Scenario: PerformanceFileToFileLoongCollector
    Given {docker-compose} environment
    Given docker-compose boot type {benchmark}
    When start docker-compose {performance_file_to_file_loongcollector}
    Then wait {15} seconds
    When start monitor {LoongCollector}, with timeout {6} min
    When generate random nginx logs to file, speed {10}MB/s, total {5}min, to file {./test_cases/performance_file_to_file_loongcollector/a.log}
    When wait monitor until log processing finished
```

- The engine selects scenarios using `@e2e-performance` and `@docker-compose`. Use `AGENT` to filter by an additional tag.
- `start docker-compose` takes the test directory name. `start monitor` takes the Compose service name. Both are case-sensitive.
- The example generates logs for five minutes at a target rate of 10 MiB/s, or about 3 GiB of input. Actual throughput depends on the script and the load on the test host. Monitoring times out after six minutes. Adjust the load for your host and keep inputs, outputs, and resource limits consistent when comparing implementations.

### Run the tests

From the repository root, enter the `test` module and set `WORK_DIR` to its absolute path. The engine uses this path to locate `engine/trigger/log/remote_file_benchmark.py`. By default it uses the parent of the test working directory, which resolves to `test/benchmark` when running `./benchmark/local`. Run the entire block so the subshell stops if it cannot create the temporary directory.

> The Compose engine deletes YAML files from `LOCAL_CONFIG_DIR` and logs from `GENERATED_LOG_DIR` on the **host**. Always use separate, empty temporary directories. Leaving the first variable unset can cause deletion of YAML files in the host user's home directory. The second defaults to `/tmp/loongcollector`. The engine also removes `config/` and `onetime_pipeline_config/` from the test process's working directory. Use a separate test copy of the repository.

```bash
(
  set -eu
  cd test
  root=$(mktemp -d /tmp/loongcollector-benchmark.XXXXXXXX)
  mkdir "$root/config" "$root/logs"
  export LOCAL_CONFIG_DIR="$root/config" GENERATED_LOG_DIR="$root/logs"
  export WORK_DIR="$PWD"
  printf 'Test directories: %s\n' "$root"
  python3 -m venv "$root/venv"
  . "$root/venv/bin/activate"
  python3 -m pip install -r requirements.txt
  mkdir -p benchmark/local/report
  AGENT=loongcollector-file go test -count=1 -v -timeout 30m \
    -run '^TestE2EOnDockerComposePerformance$' ./benchmark/local
)
```

To run all local performance scenarios, use a separate clean copy of the repository. Add the wait step above to each scenario as needed. The generator appends data to `a.log` in each scenario directory and rotates the file periodically. Cleaning up `GENERATED_LOG_DIR` at the end of the test leaves these files in place. Rerunning a scenario also overwrites its reports. Archive the reports and keep previous inputs and outputs separate before running the following commands from the root of the new copy.

```bash
(
  set -eu
  cd test
  root=$(mktemp -d /tmp/loongcollector-benchmark.XXXXXXXX)
  mkdir "$root/config" "$root/logs"
  export LOCAL_CONFIG_DIR="$root/config" GENERATED_LOG_DIR="$root/logs"
  export WORK_DIR="$PWD"
  printf 'Test directories: %s\n' "$root"
  python3 -m venv "$root/venv"
  . "$root/venv/bin/activate"
  python3 -m pip install -r requirements.txt
  mkdir -p benchmark/local/report
  unset AGENT
  go test -count=1 -v -timeout 2h \
    -run '^TestE2EOnDockerComposePerformance$' ./benchmark/local
)
```

Check which scenarios ran and what input they received. The single scenario above should write to `a.log` and `test.out`. Blackhole scenarios do not require an output file. `performance_file_to_file_loongcollectorcgo`, `performance_file_to_blackhole_loongcollector`, and `performance_file_to_blackhole_loongcollectorspl` keep only records whose `user_agent` is `no-agent`. This may filter out every generated access log. In the Fluent Bit and Vector file output scenarios, `clear_files.sh` truncates `test.out` when it exceeds 5 MiB. If monitoring fails to connect or cannot find the container, check the cAdvisor logs and container name, then increase the startup delay if necessary. If CPU usage is too low, check for `EXEC_ALARM` and verify the generator path, dependencies, and collector logs.

### Results

The [monitor](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/monitor/monitor.go) writes to `report/` in the test process's working directory. For the commands above, this is `test/benchmark/local/report/` in the repository.

- `<case_directory>_statistic.json` contains peak and average CPU and memory usage.
- `<case_directory>_records.json` contains the CPU and memory samples.

The [statistics code](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/monitor/statistic.go) divides the change in CPU time by elapsed time. A value of 100% represents roughly one fully utilized logical core. The first sample is zero. The memory label reads `MB`, but values are in MiB. The maximum includes all samples. To compute the mean, the code sorts the `n` samples of each metric and takes Q1 and Q3 at zero-based indices `n/4` and `3n/4`, rounded down. The interquartile range (IQR) is Q3 minus Q1. Only values in `[Q1 - 1.5 × IQR, Q3 + 1.5 × IQR]` contribute to the mean.

After the first minute, the monitor sets its low-load threshold to 30% of the median CPU usage. If the threshold is below 1%, it reports that CPU usage is too low. Otherwise, it considers processing complete when the latest sample falls below the threshold in six consecutive polls. This check cannot guarantee that all data has arrived.

A timeout still produces a report, and the scenario may still show `PASS`. Check for `MONITOR_TIMEOUT_ALARM` and unprocessed data. If monitoring times out, verify the workload and filters. In an isolated test copy, adjust the generation rate or extend the monitoring timeout and rerun the test. Exclude timed-out runs from performance comparisons.

The `scripts/benchmark_collect_result.sh` script reads files from `test/benchmark/report/`. Put only the files for the current comparison into a clean report directory, then run the script from the repository root. `loongcollector_statistic_all.json` includes only files matching `*loongcollector*_statistic.json`. File names must contain `loongcollector` in lowercase. `records_all.json` combines all samples matching `*records.json`. When comparing collectors, read the original statistics files for each collector and check scenario completion and timeout alarms.

By default, the [file flusher](../../plugins/flusher/native/flusher-file.md) rotates at 10 MiB and keeps 10 previous files. The files left on disk may contain only a fraction of the input. To verify each record, reserve enough space and increase `MaxFileSize` or `MaxFiles` before the run.
