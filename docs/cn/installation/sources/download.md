# 下载

## 稳定版本

在 [GitHub Releases](https://github.com/alibaba/loongcollector/releases/latest) 选择版本和[目标平台](../os.md)。Linux 包名为 `loongcollector-<版本号>.linux-<架构>.tar.gz`，Windows 包名为 `loongcollector-<版本号>.windows-amd64.zip`。发布标签带 `v`，文件名中的版本号不带 `v`。

同时下载同名的 `.sha256` 文件。Linux 下在两个文件所在目录运行 `sha256sum -c <校验文件>`，Windows 下用 PowerShell 的 `Get-FileHash -Algorithm SHA256` 比对摘要。校验失败请重新下载。使用 OSS 镜像时请从同一版本的发布说明取得地址，校验步骤相同。

[快速开始](../quick-start.md)给出了完整的 Linux 下载、校验和启动命令。升级时请按[升级建议](../loongcollector-dir.md#升级建议)先停旧实例，备份配置、数据和检查点。在新目录中部署同一发行包的主程序和全部配套库，包括适配库、Go 插件库以及对应的 eBPF 组件，避免加载旧目录残留的动态库。

## 容器镜像与 `latest`

* [GHCR](https://github.com/alibaba/loongcollector/pkgs/container/loongcollector) 提供版本标签，例如 `ghcr.io/alibaba/loongcollector:3.4.4`。`latest` 是浮动标签。
* 阿里云镜像示例为 `sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector:3.4.4`。请显式填写版本号，不要依赖 `latest`。

生产部署建议固定版本或镜像摘要。拉取前请确认该版本提供目标平台的镜像。

## 开发版本

从公开仓库克隆开发分支，初始化构建需要的子模块。

```bash
git clone https://github.com/alibaba/loongcollector.git
cd loongcollector
git submodule update --init --recursive
```

`main` 包含尚未发布的变更。复现某个版本时先执行 `git checkout v3.4.4` 等命令切换到目标标签，再更新子模块。接下来参见[编译](build.md)。

我们欢迎更多开发者参与测试或者开发，您的贡献将使 LoongCollector 更加出色。
