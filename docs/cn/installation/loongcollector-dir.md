# LoongCollector 的目录结构说明

## 产品更名说明

iLogtail 已更名为 LoongCollector。新版可执行文件名为 `loongcollector`，配置、检查点、日志和运行信息分别放在独立目录中。保留旧布局时，请参见 [Logtail 兼容模式](logtail-mode.md)。

## 新版目录结构

以下以 Linux 安装目录 `/opt/loongcollector` 为例。解压发行包时会看到主程序、动态库和初始配置。其余目录和文件按运行情况创建，具体内容取决于平台和启用的插件。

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

- `conf/` 存放[实例参数](../configuration/system-config.md)、[采集配置](../configuration/collection-config.md)和[日志配置](../configuration/logging.md)。本地采集配置写入对应的 `local/` 子目录，远程下发的文件由配置提供方管理。
- `data/` 存放文件读取进度、Go 插件检查点、容器路径映射和发送缓冲等状态。容器重建后需要续读时，应持久化整个目录。不同实例不要共用同一份可写状态。
- `log/` 存放运行日志。Linux 路径区分大小写，请注意两个主日志的 `.LOG` 后缀。
- `run/` 存放进程运行信息。`thirdparty/` 存放按需安装的第三方组件。

## 目录自定义配置

### 支持的自定义目录参数

| 目录 | 启动参数 | 环境变量 |
| --- | --- | --- |
| 配置 | `--conf_dir` | `LOONG_CONF_DIR` |
| 日志 | `--logs_dir` | `LOONG_LOGS_DIR` |
| 数据 | `--data_dir` | `LOONG_DATA_DIR` |
| 运行信息 | `--run_dir` | `LOONG_RUN_DIR` |
| 第三方组件 | `--third_party_dir` | `LOONG_THIRD_PARTY_DIR` |

### 配置方式

在启动前准备好包含 `instance_config/local/` 等子目录的配置根目录。以下两种方式任选一种。设置了对应环境变量时，启动阶段会用它覆盖同名目录参数。相对路径按可执行文件所在目录解析，建议使用绝对路径。

```bash
./loongcollector --conf_dir=/opt/loongcollector/conf
```

```bash
LOONG_CONF_DIR=/opt/loongcollector/conf ./loongcollector
```

## 命名变更对照表

以下是 Linux 社区版相对于可执行文件所在目录的默认路径。若复用旧的 `apsara_log_conf.json` 或 `plugin_logger.xml`，请检查其中的日志输出路径。自定义路径可能仍指向原安装目录。

| 文件或目录 | 兼容模式 | 默认模式 |
| --- | --- | --- |
| Go 插件检查点 | `checkpoint/` | `data/go_plugin_checkpoint/` |
| Go 插件运行日志 | `go_plugin.LOG` | `log/go_plugin.LOG` |
| 本地持续采集配置 | `config/local/` | `conf/continuous_pipeline_config/local/` |
| Exactly Once 检查点 | `checkpoint_v2/` | `data/exactly_once_checkpoint/` |
| 进程运行日志 | `loongcollector.LOG` | `log/loongcollector.LOG` |

## 配置兼容性说明

使用默认模式时，请按新版目录布局放置配置，并通过上表的参数指定目录。旧版 `logtail_sys_conf_dir` 和 `ilogtail_config` 的用法见 [Logtail 兼容模式](logtail-mode.md)。

文件采集检查点可以单独指定。两种模式都会读取[实例配置](../configuration/system-config.md)中的 `check_point_filename`，未设置时再读取 `check_point_file_path`。环境变量 `ALIYUN_LOGTAIL_CHECK_POINT_PATH` 可覆盖实例配置。相对路径按可执行文件所在目录解析。

未指定路径时，默认模式使用数据目录下的 `file_check_point`，Linux 社区版兼容模式使用 `checkpoint/logtail_check_point`。启动后在运行日志中搜索 `logtail checkpoint path`，核实最终路径。指定的检查点不存在时，加载逻辑还会尝试默认文件。

## 升级建议

1. 记录旧进程的启动参数、环境变量、目录挂载和文件权限。从启动日志核实实际的检查点路径，先在隔离环境验证配置能否加载。
2. 停止旧实例后，备份配置、数据目录和上一步核实的检查点文件，保留原版本程序。避免两个实例同时读取同一日志或更新同一份检查点。
3. 选择兼容模式或迁移到新目录。检查绝对路径、状态目录权限和磁盘剩余空间。
4. 启动一个实例，追加可识别的测试日志，核对下游接收结果和读取进度。观察是否出现积压、漏采或重复，再逐步扩大范围。
