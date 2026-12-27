# LoongCollector directory layout

## Product name change

iLogtail is now LoongCollector. The new executable is named `loongcollector`. Configuration, checkpoints, logs and runtime information have separate directories. To retain the old layout, see [Logtail compatibility mode](logtail-mode.md).

## New directory layout

The example below uses `/opt/loongcollector` as the Linux installation directory. The distribution archive contains the executable, shared libraries and initial configuration. The collector creates other directories and files as needed, depending on the platform and enabled plugins.

```text
/opt/loongcollector/
├── loongcollector
├── libGoPluginAdapter.so
├── libGoPluginBase.so
├── libeBPFDriver.so
├── conf/
│   ├── apsara_log_conf.json
│   ├── plugin_logger.xml
│   ├── continuous_pipeline_config/
│   │   └── local/
│   ├── onetime_pipeline_config/
│   │   └── local/
│   └── instance_config/
│       └── local/
│           └── loongcollector_config.json
├── data/
│   ├── file_check_point
│   ├── exactly_once_checkpoint/
│   ├── go_plugin_checkpoint/
│   └── docker_path_config.json
├── log/
│   ├── loongcollector.LOG
│   ├── go_plugin.LOG
│   └── logger_initialization.log
├── run/
│   ├── inotify_watcher_dirs
│   └── app_info.json
└── thirdparty/
```

- `conf/` holds [instance settings](../configuration/system-config.md), [collection configurations](../configuration/collection-config.md) and [logging configuration](../configuration/logging.md). Put local collection configurations in the appropriate `local/` subdirectory. The configuration provider manages files delivered remotely.
- `data/` stores file read positions, Go plugin checkpoints, container path mappings and send buffers. Persist the entire directory to resume reading after recreating a container. Give each instance its own writable state.
- `log/` holds runtime logs. Linux paths are case-sensitive. Note the uppercase `.LOG` extension on both main log files.
- `run/` holds process information. `thirdparty/` contains third-party components installed as needed.

## Custom directories

### Directory settings

| Directory | Startup option | Environment variable |
| --- | --- | --- |
| Configuration | `--conf_dir` | `LOONG_CONF_DIR` |
| Logs | `--logs_dir` | `LOONG_LOGS_DIR` |
| Data | `--data_dir` | `LOONG_DATA_DIR` |
| Runtime information | `--run_dir` | `LOONG_RUN_DIR` |
| Third-party components | `--third_party_dir` | `LOONG_THIRD_PARTY_DIR` |

### Setting the directories

Before starting the collector, prepare a configuration root with subdirectories such as `instance_config/local/`. Choose one of the following methods. At startup, a corresponding environment variable overrides the directory option. Relative paths resolve from the executable directory. Use absolute paths where possible.

```bash
./loongcollector --conf_dir=/opt/loongcollector/conf
```

```bash
LOONG_CONF_DIR=/opt/loongcollector/conf ./loongcollector
```

## File and directory name changes

The following paths are relative to the executable directory in the Linux community build. If you reuse `apsara_log_conf.json` or `plugin_logger.xml`, check the configured output paths. They may still point to the previous installation.

| File or directory | Compatibility mode | Default mode |
| --- | --- | --- |
| Go plugin checkpoints | `checkpoint/` | `data/go_plugin_checkpoint/` |
| Go plugin log | `go_plugin.LOG` | `log/go_plugin.LOG` |
| Local continuous pipeline configurations | `config/local/` | `conf/continuous_pipeline_config/local/` |
| Exactly-once checkpoints | `checkpoint_v2/` | `data/exactly_once_checkpoint/` |
| Process log | `loongcollector.LOG` | `log/loongcollector.LOG` |

## Configuration compatibility

In default mode, arrange configuration files according to the new layout and use the settings above to specify directories. See [Logtail compatibility mode](logtail-mode.md) for the legacy `logtail_sys_conf_dir` and `ilogtail_config` options.

You can set the file collection checkpoint path separately. Both modes read `check_point_filename` from the [instance configuration](../configuration/system-config.md) and fall back to `check_point_file_path` if it is unset. The `ALIYUN_LOGTAIL_CHECK_POINT_PATH` environment variable overrides these settings. Relative paths resolve from the executable directory.

If no path is specified, default mode uses `file_check_point` under the data directory. In compatibility mode, the Linux community edition uses `checkpoint/logtail_check_point`. After startup, search the runtime log for `logtail checkpoint path` to confirm the effective path. If the specified checkpoint is missing, the loader also tries the default file.

## Upgrade checklist

1. Record the current startup options, environment variables, directory mounts and file permissions. Confirm the effective checkpoint path in the startup log and test configuration loading in an isolated environment first.
2. Stop the old instance. Back up the configuration, the data directory and the checkpoint file identified above. Keep the old binaries. Avoid having two instances read the same log or update the same checkpoint.
3. Choose compatibility mode or migrate to the new directories. Check absolute paths, permissions on the state directories and available disk space.
4. Start one instance, append a distinctive test message and check downstream delivery and the read position. Look for backlogs, missing records or duplicates before rolling out more instances.
