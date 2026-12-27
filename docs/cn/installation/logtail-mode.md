# LoongCollector 的 Logtail 兼容模式使用指南

Logtail 兼容模式沿用旧版目录和文件名，适合分阶段迁移。升级前仍需确认插件、配置字段和检查点格式与目标版本兼容。

> 在开始之前，请先了解 [LoongCollector 的目录结构说明](loongcollector-dir.md)。

## 为什么需要兼容模式？

默认模式将配置、日志和数据分别放入 `conf/`、`log/` 和 `data/`。依赖旧版 `ilogtail_config.json`、`config/` 和 `checkpoint/` 的部署可暂时启用兼容模式。该模式会跳过新版目录参数的初始化。

## 配置方法

### 1. 主机环境配置

您可以通过以下两种方式之一启用兼容模式：

**方式一：命令行参数**

```bash
./loongcollector --logtail_mode=true
```

**方式二：环境变量**

```bash
LOGTAIL_MODE=true ./loongcollector
```

当前 Linux 社区版只检查环境变量 `LOGTAIL_MODE` 是否存在。设为 `false`、`0` 或空字符串也会启用兼容模式，即使同时传入 `--logtail_mode=false`。上述命令只对本次启动设置变量。退出兼容模式前，在启动终端执行 `unset LOGTAIL_MODE`，清除服务配置中的同名变量并移除 `--logtail_mode=true`，再重启进程。

### 2. 容器环境配置

官方镜像的工作目录为 `/usr/local/loongcollector`。切换镜像时保留原宿主机卷，逐一核对容器内的挂载目标。如果原部署使用以下旧目录，可按表调整。

| 用途 | 原容器路径 | 启用兼容模式后的容器路径 |
| --- | --- | --- |
| 实例配置 | `/usr/local/ilogtail/ilogtail_config.json` | `/usr/local/loongcollector/ilogtail_config.json` |
| 持续采集配置 | `/usr/local/ilogtail/config` | `/usr/local/loongcollector/config` |
| 检查点 | `/usr/local/ilogtail/checkpoint` | `/usr/local/loongcollector/checkpoint` |

在容器环境变量中设置 `LOGTAIL_MODE=true`。如旧实例将配置文件放在其他位置，还需用 `LOONG_CONFIG` 指向容器内的实际文件。镜像地址、版本和架构见 [Docker 镜像](sources/docker-image.md)。

将本地持续采集配置放在所挂载 `config/` 目录下的 `local/` 子目录，例如 `/usr/local/loongcollector/config/local/app.yaml`。退出兼容模式时，从容器环境变量清单中删除 `LOGTAIL_MODE`，恢复默认目录的挂载，移除启用参数并重建容器。

## 迁移建议

1. 在测试环境复制一份配置和状态，使用与生产相同的启动方式，确认旧配置成功加载。
2. 核对[检查点的实际路径](loongcollector-dir.md#配置兼容性说明)和容器路径映射的读写权限。Linux 社区版兼容模式下的默认文件是 `checkpoint/logtail_check_point`。停止原实例后再切换，避免两个实例共用检查点。
3. 追加测试日志，核对输出、重启后的读取位置和积压量。确认无误后再分批迁移。保留升级前的程序、配置和状态备份，直至验证完成。
