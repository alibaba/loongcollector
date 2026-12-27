# Using Logtail compatibility mode in LoongCollector

Logtail compatibility mode retains legacy directory and file names for phased migrations. Check that your plugins, configuration fields and checkpoint format are compatible with the target version before upgrading.

> First, review the [LoongCollector directory layout](loongcollector-dir.md).

## Why use compatibility mode?

In default mode, `conf/`, `log/` and `data/` hold configuration, logs and data respectively. Deployments that depend on the legacy `ilogtail_config.json`, `config/` and `checkpoint/` paths can temporarily enable compatibility mode. This skips initialization of the new directory settings.

## Configuration

### 1. Host setup

Choose one of the following ways to enable compatibility mode.

**Option 1. Command-line flag**

```bash
./loongcollector --logtail_mode=true
```

**Option 2. Environment variable**

```bash
LOGTAIL_MODE=true ./loongcollector
```

The current Linux community build checks only whether `LOGTAIL_MODE` exists. Even `false`, `0`, or an empty string enables compatibility mode, including when `--logtail_mode=false` is set. The command above sets the variable only for this invocation. To exit compatibility mode, run `unset LOGTAIL_MODE` in the launching shell, remove the variable from the service configuration, remove `--logtail_mode=true`, and restart the process.

### 2. Container setup

The official image uses `/usr/local/loongcollector` as its working directory. Keep the existing host volumes when changing images and check each mount target inside the container. If your deployment uses the legacy directories below, update the mounts as shown.

| Purpose | Original container path | Container path in compatibility mode |
| --- | --- | --- |
| Instance configuration | `/usr/local/ilogtail/ilogtail_config.json` | `/usr/local/loongcollector/ilogtail_config.json` |
| Continuous collection | `/usr/local/ilogtail/config` | `/usr/local/loongcollector/config` |
| Checkpoints | `/usr/local/ilogtail/checkpoint` | `/usr/local/loongcollector/checkpoint` |

Set `LOGTAIL_MODE=true` in the container environment. If the old instance kept its configuration file elsewhere, set `LOONG_CONFIG` to the actual file path inside the container. See [Docker images](sources/docker-image.md) for image names, versions and architectures.

Place local continuous pipeline configurations in the `local/` subdirectory of the mounted `config/` directory, for example `/usr/local/loongcollector/config/local/app.yaml`. To leave compatibility mode, remove `LOGTAIL_MODE` from the container environment, restore the default directory mounts, remove the enabling flag, and recreate the container.

## Migration checklist

1. Copy the configuration and state to a test environment. Start the collector the same way you would in production and verify that it loads the old configuration.
2. Check the [effective checkpoint path](loongcollector-dir.md#configuration-compatibility) and read and write permissions for the container mounts. The default checkpoint file in compatibility mode for the Linux community edition is `checkpoint/logtail_check_point`. Stop the old instance before switching over to prevent both instances from sharing checkpoints.
3. Append test logs and verify the output, the read position after a restart and the backlog. Migrate in batches once the results are correct. Keep backups of the previous binaries, configuration and state until verification is complete.
