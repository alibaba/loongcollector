# Running LoongCollector as a service

Use a process manager to restart the collector after an unexpected exit. This example applies to Linux hosts running systemd.

## Install LoongCollector

Follow the [quick start](quick-start.md) to download and extract the package. This example assumes an installation directory of `/usr/local/loongcollector`. Stop any instance you started manually to prevent two instances from sharing state.

The example uses a dedicated account and group, both named `loongcollector`. Create them first. Make sure the account can traverse the parent directories, execute the program, and read its shared libraries, configuration files, and target logs. For a new installation, run the following commands as an administrator. For an upgrade, check ownership and permissions on existing directories, files, and checkpoints first.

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

In the default layout, the first startup requires `conf`, `log`, `data`, `run`, and `thirdparty`. Give the service account write access to `log`, `data`, and `run`. Keep the executable and libraries under administrator control. For remote configuration or components that write to `thirdparty`, grant access to the required subdirectories as needed.

If the service account has read-only access to `conf`, prepare `conf/apsara_log_conf.json` and `conf/plugin_logger.xml` before startup as described in [Logging](../configuration/logging.md). Adjust the absolute paths in the examples to match your log directory and verify that the account can read both configuration files.

## Linux

1. Save the following unit as `/etc/systemd/system/loongcollectord.service`. Adjust both `WorkingDirectory` and `ExecStart` to match the installation directory. If you keep runtime libraries in a separate directory, see [Operating system requirements](os.md) and set `Environment=LD_LIBRARY_PATH=/usr/local/loongcollector/runtime-libs` in the `[Service]` section.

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

2. Validate and load the unit file as an administrator.

    ```bash
    systemd-analyze verify /etc/systemd/system/loongcollectord.service
    systemctl daemon-reload
    ```

3. Start the service and enable it at boot.

    ```bash
    systemctl enable --now loongcollectord.service
    ```

4. Check the service status and startup logs. By default, the collector writes its [runtime logs](../configuration/logging.md) to `log/` under the installation directory.

    ```bash
    systemctl status loongcollectord.service
    journalctl -u loongcollectord.service -n 50 --no-pager
    ```

    If you see `dir is not existing, create failed` in the startup logs, check permissions on that directory and its parents. The process can exit with status 0 in this case, and `Restart=always` will cause systemd to retry after 60 seconds. Check that the service stays up and that a new test log entry reaches the destination.

5. Stop the service manually. To also disable startup at boot, run `systemctl disable loongcollectord.service`.

    ```bash
    systemctl stop loongcollectord.service
    ```
