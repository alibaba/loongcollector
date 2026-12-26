# LoongCollector 守护进程

使用进程管理器在采集器异常退出后恢复服务。以下示例适用于使用 systemd 的 Linux 主机。

## 安装 LoongCollector

按[快速开始](quick-start.md)下载并解压安装包。以下假设安装目录为 `/usr/local/loongcollector`。先停止手动启动的进程，避免两个实例读写同一份状态。

示例使用专用用户和同名组 `loongcollector`。请先创建账号，确保它可以进入各级父目录，执行主程序，读取动态库、配置和目标日志。以下命令适用于全新安装，由管理员在安装目录下执行。升级时请先核对已有目录、文件和检查点的属主与权限。

```bash
(
  set -eu
  cd /usr/local/loongcollector
  test -x ./loongcollector
  install -d -m 0750 -o loongcollector -g loongcollector log data run
  umask 022
  mkdir -p thirdparty conf/instance_config/local \
    conf/continuous_pipeline_config/local conf/onetime_pipeline_config/local
)
```

默认布局下，首次启动需要 `conf`、`log`、`data`、`run` 和 `thirdparty` 目录。让服务账号可以写入 `log`、`data` 和 `run`，程序和动态库由管理员维护。启用远程配置或需要写入 `thirdparty` 的组件时，按需授权对应子目录。

如果 `conf` 对服务账号只读，启动前请按[运行日志](../configuration/logging.md)准备 `conf/apsara_log_conf.json` 和 `conf/plugin_logger.xml`，将示例中的绝对路径改为实际日志路径，并确认服务账号可读。

## Linux 环境

1. 将以下内容保存为 `/etc/systemd/system/loongcollectord.service`。按实际安装位置同时修改 `WorkingDirectory` 和 `ExecStart`。如果使用独立的运行库目录，请参照[操作系统要求](os.md)，在 `[Service]` 段设置 `Environment=LD_LIBRARY_PATH=/usr/local/loongcollector/runtime-libs`。

    ```ini
    [Unit]
    Description=LoongCollector
    After=network.target

    [Service]
    Type=simple
    User=loongcollector
    WorkingDirectory=/usr/local/loongcollector
    ExecStart=/usr/local/loongcollector/loongcollector
    Restart=always
    RestartSec=60

    [Install]
    WantedBy=multi-user.target
    ```

2. 以管理员身份校验并加载服务定义。

    ```bash
    systemd-analyze verify /etc/systemd/system/loongcollectord.service
    systemctl daemon-reload
    ```

3. 启动服务并设为开机启动。

    ```bash
    systemctl enable --now loongcollectord.service
    ```

4. 检查服务状态和启动日志。采集器的[运行日志](../configuration/logging.md)默认位于安装目录的 `log/` 下。

    ```bash
    systemctl status loongcollectord.service
    journalctl -u loongcollectord.service -n 50 --no-pager
    ```

    如果启动日志中出现 `dir is not existing, create failed`，请检查对应目录及父目录的权限。此时进程可能以状态码 0 退出，`Restart=always` 又会在 60 秒后重试。请确认服务持续运行，并在目标端核对新写入的测试日志。

5. 手动停止服务。若还需取消开机启动，执行 `systemctl disable loongcollectord.service`。

    ```bash
    systemctl stop loongcollectord.service
    ```
