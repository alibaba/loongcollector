# 快速开始

## 采集主机日志

以下示例在 Linux 上把一行文本写入 `simple.log`，用 `input_file` 读取，将内容解析为字符串字段 `message`，再用 `flusher_stdout` 打印。无需连接外部服务。请在一个空目录中操作，避免与已有实例共用配置和检查点。

1. 下载并校验安装包。示例固定使用 [v3.4.4](https://github.com/alibaba/loongcollector/releases/tag/v3.4.4)。其他版本、架构和 Windows 安装包见[下载](sources/download.md)。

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

    确认校验结果为 `OK`，当前目录包含 `loongcollector` 和 `conf`。下文所有命令均在这个目录执行。

    在 Linux 主机上检查动态库。如果输出包含 `not found`，请先按[运行库检查](os.md)补齐依赖。某些系统只提供 `libsasl2.so.2`，v3.4.4 的 Linux ARM64 程序需要 `libsasl2.so.3`。

    ```bash
    ldd ./loongcollector
    ```

2. 在 `conf/continuous_pipeline_config/local/` 下创建 `file_simple.yaml`，内容如下。`FilePaths` 只允许配置一个路径。示例中的相对路径以采集器的工作目录为基准。不要把示例放入[实例配置](../configuration/system-config.md)目录。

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

3. 创建空日志文件，后台启动采集器并记录进程号。

    ```bash
    touch simple.log
    nohup ./loongcollector >stdout.log 2>stderr.log &
    collector_pid=$!
    ```

4. 在同一终端追加一行带换行符的日志。

    ```bash
    printf '%s\n' 'Hello, LoongCollector!' >>simple.log
    ```

5. 等待文件发现和批量输出，然后检索这行日志。

    ```bash
    grep -F 'Hello, LoongCollector!' stdout.log
    ```

    输出行带时间前缀。下面只展示本例要核对的两个 JSON 字段。

    ```json
    {"eventType":"log","message":"Hello, LoongCollector!"}
    ```

    若暂时没有结果，先用 `kill -0 "$collector_pid"` 检查进程，再查看 `stderr.log`、`log/loongcollector.LOG` 和 `log/go_plugin.LOG`。核对配置文件的扩展名、工作目录和读取权限，配置加载成功后再追加一行。已有检查点会影响旧内容的读取。

    测试结束后，在启动进程的终端执行 `kill "$collector_pid"` 并用 `wait "$collector_pid"` 等待退出。长期运行可使用[守护进程](daemon.md)。

## 更多采集配置

* [采集配置](../configuration/collection-config.md)介绍配置目录、热加载和插件组合规则。
* [文本日志](../plugins/input/native/input-file.md)介绍首次读取位置、通配符和多行日志。
* [示例配置](../../../example_config/README.md)使用的文件路径可能与本文不同。直接下载示例时，请同步调整 `FilePaths` 和写入日志的路径。
