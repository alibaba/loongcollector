# Quick start

## Collect logs from a host

This Linux example writes a line to `simple.log`, reads it with `input_file`, parses the content into a string field named `message` and prints the result with `flusher_stdout`. It requires no external services. Start in an empty directory to avoid sharing configuration and checkpoints with an existing instance.

1. Download and verify the package. This example uses [v3.4.4](https://github.com/alibaba/loongcollector/releases/tag/v3.4.4). See [Downloads](sources/download.md) for other versions, architectures and Windows packages.

    ```bash
    VERSION=3.4.4
    ARCH=amd64  # Linux ARM64: arm64
    PACKAGE="loongcollector-$VERSION.linux-$ARCH.tar.gz"
    BASE="https://github.com/alibaba/loongcollector/releases/download/v$VERSION"
    curl -fLO "$BASE/$PACKAGE" &&
      curl -fLO "$BASE/$PACKAGE.sha256" &&
      sha256sum -c "$PACKAGE.sha256" &&
      tar -xzf "$PACKAGE" &&
      cd "loongcollector-$VERSION"
    ```

    Check that verification reports `OK` and the current directory contains `loongcollector` and `conf`. Run all subsequent commands in this directory.

    Check shared libraries on the Linux host. If the output contains `not found`, follow the [runtime library checks](os.md) to resolve missing dependencies first. Some systems only provide `libsasl2.so.2`, but the v3.4.4 Linux ARM64 binary requires `libsasl2.so.3`.

    ```bash
    ldd ./loongcollector
    ```

2. In `conf/continuous_pipeline_config/local/`, create `file_simple.yaml` with the following content. `FilePaths` accepts only one path. The relative path in this example resolves from the collector's working directory. Keep this example out of the [instance configuration](../configuration/system-config.md) directory.

    ```yaml
    enable: true
    inputs:
      - Type: input_file
        FilePaths:
          - ./simple.log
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

3. Create an empty log file, start the collector in the background and save its process ID.

    ```bash
    touch simple.log
    nohup ./loongcollector >stdout.log 2>stderr.log &
    collector_pid=$!
    ```

4. In the same terminal, append a line ending with a newline.

    ```bash
    printf '%s\n' 'Hello, LoongCollector!' >>simple.log
    ```

5. Allow time for file discovery and batch output, then search for the line.

    ```bash
    grep -F 'Hello, LoongCollector!' stdout.log
    ```

    Each output line starts with a timestamp. Only the two JSON fields to verify are shown below.

    ```json
    {"eventType":"log","message":"Hello, LoongCollector!"}
    ```

    If you see no output, check the process with `kill -0 "$collector_pid"` and inspect `stderr.log`, `log/loongcollector.LOG` and `log/go_plugin.LOG`. Check the configuration file extension, working directory and read permissions. Once the configuration loads, append another line. Existing checkpoints affect which earlier lines the collector reads.

    When finished, run `kill "$collector_pid"` in the terminal where you started the collector and wait for it to exit with `wait "$collector_pid"`. For long-running deployments, see [Running LoongCollector as a service](daemon.md).

## More collection configurations

* [Collection configuration](../configuration/collection-config.md) covers configuration directories, hot reloading and rules for combining plugins.
* [Text logs](../plugins/input/native/input-file.md) covers the initial read position, wildcards and multiline logs.
* [Sample configurations](../../../example_config/README.en.md) may use different file paths. If you download an example, adjust both `FilePaths` and the path where you write the log.
