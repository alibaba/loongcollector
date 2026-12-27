# Docker 使用

## 使用前提

在单独的 Linux 测试主机上安装 [Docker Engine](https://docs.docker.com/engine/install/)，确认 `docker version` 能访问本机守护进程。以下示例使用常规 Docker 套接字 `/var/run/docker.sock`，测试容器使用 `json-file` 日志驱动。远程 Docker、Rootless 模式和 Docker Desktop 的宿主机路径可能不同。

本例需要读取宿主机的 `/proc` 和 Docker 容器日志目录，并访问 Docker 套接字。即使套接字以只读方式挂载，能够访问它的进程仍可以调用 Docker API。只在受信任的主机和镜像中使用，参见 [Docker 安全说明](https://docs.docker.com/engine/security/)。仅采集普通挂载文件时可省略容器发现配置、套接字、`/proc` 和 Docker 日志目录挂载。

## 采集 Docker 容器日志

本例验证两条独立链路。采集器读取自身容器内的测试文件并打印到标准输出，同时只收集带指定标签的测试容器的标准输出，写入单独的文件。这样可避免采集器反复读取自己的输出。

1. 在一个空目录中准备配置。下面的命令在同一 Bash 终端执行。目录路径请避免逗号，先确认没有其他容器使用 `lc.docs.source=demo` 标签。任一步失败时请停止并排查，清理时只使用本次成功创建的容器 ID。镜像固定为 v3.4.4，其他镜像地址见[下载](sources/download.md)。

    ```bash
    IMAGE=ghcr.io/alibaba/loongcollector:3.4.4
    docker pull "$IMAGE"
    mkdir config data
    ```

    将以下配置保存为 `config/file_simple.yaml`。

    ```yaml
    enable: true
    inputs:
      - Type: input_file
        FilePaths:
          - /usr/local/loongcollector/simple.log
    processors:
      - Type: processor_parse_regex_native
        SourceKey: content
        Regex: '^(.*)$'
        Keys:
          - message
    flushers:
      - Type: flusher_stdout
        OnlyStdout: true
    ```

    将以下配置保存为 `config/stdout_simple.yaml`。

    ```yaml
    enable: true
    inputs:
      - Type: service_docker_stdout
        Stdout: true
        Stderr: false
        IncludeContainerLabel:
          lc.docs.source: "demo"
    processors:
      - Type: processor_regex
        SourceKey: content
        Regex: '^(.*)$'
        Keys:
          - message
    flushers:
      - Type: flusher_stdout
        FileName: /usr/local/loongcollector/simple.stdout
    ```

2. 启动测试容器，使用同一镜像中的 shell 每两秒写一行测试日志。

    ```bash
    source_id=$(docker run -d --log-driver=json-file \
      --label lc.docs.source=demo --entrypoint /bin/sh "$IMAGE" \
      -c 'while true; do echo hello-from-container; sleep 2; done') &&
      docker logs --tail 3 "${source_id:?}"
    ```

3. 启动采集器。将配置目录只读挂载到 `local/`，将可写的 `data/` 挂载到宿主机以保留检查点，并把容器发现缓存路径配置在这个目录下。将 Docker 的容器目录按原绝对路径映射到 `/logtail_host` 下。挂载宿主机 `/proc` 供采集器检查容器进程状态。请确认 `docker info` 返回的根目录下存在 `containers/`。`--mount` 在源目录缺失时会报错，请核对 Docker 的数据目录和运行模式。

    ```bash
    collector_id=$(
      set -eu
      DOCKER_ROOT=$(docker info --format '{{.DockerRootDir}}')
      [[ "$DOCKER_ROOT" == /* && "$DOCKER_ROOT" != *,* ]] || \
        { echo 'Expected an absolute Docker root directory without commas' >&2; exit 1; }
      test -s config/file_simple.yaml
      test -s config/stdout_simple.yaml
      docker run -d --log-driver=json-file \
        -e LOONG_SEND_RUNNING_STATUS=false \
        -e docker_file_cache_path=/usr/local/loongcollector/data/docker_path_config.json \
        --mount type=bind,src=/var/run/docker.sock,dst=/var/run/docker.sock,readonly \
        --mount type=bind,src=/proc,dst=/logtail_host/proc,readonly \
        --mount "type=bind,src=$DOCKER_ROOT/containers,dst=/logtail_host$DOCKER_ROOT/containers,readonly" \
        --mount "type=bind,src=$PWD/config,dst=/usr/local/loongcollector/conf/continuous_pipeline_config/local,readonly" \
        --mount "type=bind,src=$PWD/data,dst=/usr/local/loongcollector/data" \
        "$IMAGE"
    ) && printf 'Collector: %s\n' "${collector_id:?}"
    ```

4. 等待容器发现和批量输出后（通常需要几秒），查看 `service_docker_stdout` 的结果。可在 `simple.stdout` 中找到 `hello-from-container`。

    ```bash
    docker exec "${collector_id:?}" grep -F -m 1 'hello-from-container' /usr/local/loongcollector/simple.stdout
    ```

5. 向采集器容器内的测试文件追加一行日志。

    ```bash
    docker exec "${collector_id:?}" sh -c 'echo hello-from-file >> /usr/local/loongcollector/simple.log'
    ```

6. 等待采集后，检查文件采集链路。预期输出中包含 `"message":"hello-from-file"`。

    ```bash
    docker logs "${collector_id:?}" 2>&1 | grep -F '"message":"hello-from-file"'
    ```

    如果没有输出，运行 `docker inspect -f '{{.LogPath}}' "${source_id:?}"` 核对实际路径，再检查标签、驱动、挂载和采集器的 `log/loongcollector.LOG`、`log/go_plugin.LOG`。

7. 验证后删除本例创建的两个容器。配置和检查点保留在当前目录，再次测试时使用新的空目录。

    ```bash
    docker stop "${source_id:?}" "${collector_id:?}" &&
      docker rm "${source_id:?}" "${collector_id:?}"
    ```

## 采集模板

参见[采集配置](../configuration/collection-config.md)、[容器标准输出插件](../plugins/input/extended/service-docker-stdout.md)和[示例配置](../../../example_config/README.md)。
