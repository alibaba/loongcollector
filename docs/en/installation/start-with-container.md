# Running with Docker

## Prerequisites

Install [Docker Engine](https://docs.docker.com/engine/install/) on a dedicated Linux test host and confirm that `docker version` can reach the local daemon. This example uses the standard Docker socket at `/var/run/docker.sock` and the `json-file` log driver for the test container. Host paths may differ for a remote Docker daemon, rootless mode or Docker Desktop.

This example reads the host's `/proc` and Docker container log directory and accesses the Docker socket. A process with access to the socket can call the Docker API even through a read-only mount. Use trusted hosts and images. See [Docker security](https://docs.docker.com/engine/security/). If you only collect ordinary mounted files, omit container discovery and the socket, `/proc` and Docker log directory mounts.

## Collecting Docker container logs

This example tests two independent pipelines. The collector reads a test file inside its own container and prints the results to stdout. It also captures stdout from a labeled test container and writes those records to a separate file. This prevents the collector from reading its own output repeatedly.

1. Prepare the configuration in an empty directory and use the same Bash terminal throughout. Avoid commas in directory paths. Check that no other container uses the `lc.docs.source=demo` label. Stop and troubleshoot any failed step. For cleanup, use only the IDs of containers created successfully for this test. The example pins v3.4.4. For other image locations, see [Download](sources/download.md).

    ```bash
    IMAGE=ghcr.io/alibaba/loongcollector:3.4.4
    docker pull "$IMAGE"
    mkdir config data
    ```

    Save this configuration as `config/file_simple.yaml`.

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

    Save this configuration as `config/stdout_simple.yaml`.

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

2. Start the test container. Its shell writes one log line every two seconds using the same image.

    ```bash
    source_id=$(docker run -d --log-driver=json-file \
      --label lc.docs.source=demo --entrypoint /bin/sh "$IMAGE" \
      -c 'while true; do echo hello-from-container; sleep 2; done') &&
      docker logs --tail 3 "${source_id:?}"
    ```

3. Start the collector. Mount the configuration directory read-only at `local/`. Mount a writable `data/` directory from the host to persist checkpoints and store the container discovery cache there. Map the Docker container directory beneath `/logtail_host` using the original absolute path. Mount the host `/proc` so that the collector can check container process status. Make sure that the root directory returned by `docker info` contains `containers/`. If a source directory is missing, `--mount` fails. Check the Docker data directory and runtime mode.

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

4. Allow a few seconds for discovery and batch output, then check the results from `service_docker_stdout`. Look for `hello-from-container` in `simple.stdout`.

    ```bash
    docker exec "${collector_id:?}" grep -F -m 1 'hello-from-container' /usr/local/loongcollector/simple.stdout
    ```

5. Append a line to the test file inside the collector container.

    ```bash
    docker exec "${collector_id:?}" sh -c 'echo hello-from-file >> /usr/local/loongcollector/simple.log'
    ```

6. Wait for collection and check the file pipeline. The output should contain `"message":"hello-from-file"`.

    ```bash
    docker logs "${collector_id:?}" 2>&1 | grep -F '"message":"hello-from-file"'
    ```

    If you see no output, run `docker inspect -f '{{.LogPath}}' "${source_id:?}"` to check the actual log path. Verify the label, log driver, and mounts, then inspect `log/loongcollector.LOG` and `log/go_plugin.LOG` in the collector container.

7. Remove the two test containers when finished. The current directory retains the configuration and checkpoints. Use a new empty directory for another test.

    ```bash
    docker stop "${source_id:?}" "${collector_id:?}" &&
      docker rm "${source_id:?}" "${collector_id:?}"
    ```

## Collection templates

See [Collection configuration](../configuration/collection-config.md), the [container stdout plugin](../plugins/input/extended/service-docker-stdout.md) and [sample configurations](../../../example_config/README.en.md).
