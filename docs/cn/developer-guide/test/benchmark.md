# Benchmark 测试

## 工作原理

性能测试复用 [E2E 测试](e2e-test.md)的步骤引擎，通过 Docker Compose 启动待测容器与 cAdvisor。监控器定期采集 CPU 和内存使用情况，输出汇总值及时间序列。

## 测试流程

### 环境准备

使用独立的 Linux 测试机，按 [E2E 测试](e2e-test.md#环境准备)准备 Go、Docker、Compose 和 LoongCollector 测试镜像。检查 cAdvisor 需要的宿主机挂载与端口，确保可拉取场景使用的镜像。本地性能场景的 `docker-compose.yaml` 单独指定镜像。当前 LoongCollector 场景使用 `aliyun/loongcollector:0.0.1`。若与 E2E 镜像标签不同，请在测试副本中将场景的镜像改为刚构建的版本，并核对镜像 ID。运行前预留输入和输出文件所需的磁盘空间。运行造数脚本还需要 Python 3 和 `test/requirements.txt` 中的 Faker。

引擎启动特权容器 `gcr.io/cadvisor/cadvisor:v0.49.1`，通过本机 `8080` 端口查询容器统计。请在隔离的测试机上运行，确认端口空闲且外部无法访问。如果 cAdvisor 日志出现 `failed to identify the read-write layer ID`，且 `/api/v1.3/docker` 返回空对象，请用 `docker info` 检查存储驱动。在使用 [containerd 镜像存储](https://docs.docker.com/engine/storage/containerd/)的环境中可能遇到这个问题，建议改用已配置 `overlay2` 的独立测试机。

### 配置文件

本地性能测试入口位于 [`test/benchmark/local`](https://github.com/alibaba/loongcollector/tree/main/test/benchmark/local)。在 `test_cases/` 下按场景创建目录，包含 `case.feature`、`docker-compose.yaml` 和采集器配置。以下示例基于[文件到文件用例](https://github.com/alibaba/loongcollector/tree/main/test/benchmark/local/test_cases/performance_file_to_file_loongcollector)，增加了等待 cAdvisor 启动的步骤。要运行下列版本，请先在测试副本中将对应目录的 `case.feature` 替换为以下内容。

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

- `@e2e-performance` 和 `@docker-compose` 用于筛选性能场景。`AGENT` 可进一步按标签筛选。
- `start docker-compose` 使用测试目录名，`start monitor` 使用 Compose 中的服务名。两者区分大小写。
- 示例以 10 MiB/s 的目标速率连续生成 5 分钟日志，预计输入约 3 GiB。实际速率取决于造数脚本和测试机负载。监控超时为 6 分钟。请根据测试机能力调整负载，比较不同实现时保持输入、输出和资源限制一致。

### 运行测试

从仓库根目录进入 `test` 模块，设置 `WORK_DIR` 为该目录的绝对路径。引擎据此查找 `engine/trigger/log/remote_file_benchmark.py`，默认从测试工作目录取上一级目录，运行 `./benchmark/local` 时会指向 `test/benchmark`。请完整执行命令，临时目录创建失败时子 shell 会立即退出。

> Compose 引擎会在**宿主机**上清理 `LOCAL_CONFIG_DIR` 中的 YAML 文件和 `GENERATED_LOG_DIR` 中的日志。请始终将两者设为独立的空临时目录。前者未设置时可能清理宿主机主目录中的 YAML，后者未设置时会使用 `/tmp/loongcollector`。引擎还会移除测试进程工作目录中的 `config/` 和 `onetime_pipeline_config/`，请在独立的测试副本中运行。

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

要运行全部本地性能场景，请另用一份干净的测试副本，并在需要时为各场景添加上面的等待步骤。造数脚本会向场景目录的 `a.log` 追加数据并定时轮转，测试结束时清理 `GENERATED_LOG_DIR` 不会清空这些文件。同一场景的报告也会被覆盖。重跑前请归档报告，隔离上次的输入和输出，再从新副本的仓库根目录执行以下命令。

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

核对实际运行的场景及其输入。上面的单场景应向 `a.log` 和 `test.out` 写入数据。黑洞场景不要求生成输出文件。`performance_file_to_file_loongcollectorcgo`、`performance_file_to_blackhole_loongcollector` 和 `performance_file_to_blackhole_loongcollectorspl` 都只保留 `user_agent` 为 `no-agent` 的记录，正常生成的访问日志可能全部被过滤。Fluent Bit 和 Vector 文件输出场景中的 `clear_files.sh` 会截断超过 5 MiB 的 `test.out`。若启动监控时报连接错误或找不到容器，请先检查 cAdvisor 日志及容器名称，再按需延长等待时间。若提示 CPU 过低，请检查 `EXEC_ALARM`、造数脚本路径、依赖和采集器日志。

### 测试结果

[监控器](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/monitor/monitor.go)将结果写入测试进程工作目录下的 `report/`。上述命令对应仓库内的 `test/benchmark/local/report/`。

- `<用例目录名>_statistic.json` 包含 CPU 和内存的最大值与平均值。
- `<用例目录名>_records.json` 包含 CPU 和内存的采样序列。

[统计代码](https://github.com/alibaba/loongcollector/blob/main/test/engine/setup/monitor/statistic.go)按 CPU 时间增量除以经过时间计算使用率，100% 约为占满一个逻辑核，首个样本为 0。内存标为 `MB`，实际按 MiB 换算。最大值使用全部样本。平均值先按指标排序，将样本数记为 `n`，取从 0 开始、向下取整的 `n/4` 和 `3n/4` 位置作为 Q1 和 Q3。四分位距 IQR 为 Q3 与 Q1 之差。只对区间 `[Q1 - 1.5 × IQR, Q3 + 1.5 × IQR]` 内的样本取平均。

监控器在首分钟后将 CPU 使用率中位数的 30% 作为低负载阈值。阈值低于 1% 时，监控器会报告 CPU 使用率过低。否则，连续 6 次轮询的最新样本都低于阈值时，监控器认为处理完毕。这项判断不能保证数据已全部送达。

监控超时也会写入报告，且场景可能仍显示 `PASS`。请检查 `MONITOR_TIMEOUT_ALARM` 和未处理的数据。出现超时时，先核对负载与过滤条件，再在独立测试副本中调整造数速率或延长监控时间后重跑。不要直接使用超时的报告做性能对比。

如果使用 `scripts/benchmark_collect_result.sh`，请留意它从 `test/benchmark/report/` 读取文件。在干净的汇总目录中只放入本次要合并的文件，再从仓库根目录运行脚本。`loongcollector_statistic_all.json` 只汇总匹配 `*loongcollector*_statistic.json` 的文件，文件名中的 `loongcollector` 必须小写。`records_all.json` 则合并所有匹配 `*records.json` 的采样记录。比较不同采集器时，请分别读取各自的原始统计文件，并检查场景完成状态和超时告警。

[文件发送插件](../../plugins/flusher/native/flusher-file.md)默认按 10 MiB 轮转，保留 10 个历史文件。磁盘上剩余的输出文件无法用于核对全部输入条数。若需逐条核对，请提前预留空间并调大 `MaxFileSize` 或 `MaxFiles`。
