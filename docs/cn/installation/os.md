# 支持的操作系统

下表列出[社区版 v3.4.4](https://github.com/alibaba/loongcollector/releases/tag/v3.4.4) 提供的预编译包。其他版本请核对对应发布页的资产，选择与目标操作系统和处理器架构一致的包。

| 操作系统 | 处理器架构 | 安装包后缀 |
| --- | --- | --- |
| Linux | x86-64（`x86_64`） | `.linux-amd64.tar.gz` |
| Linux | ARM64（`aarch64`） | `.linux-arm64.tar.gz` |
| Windows | x86-64（`AMD64`） | `.windows-amd64.zip` |

在 Linux 上用 `uname -m` 查看架构。启动前检查动态库依赖和目标目录权限。发行包的架构匹配仅是前提，内核特性、运行库和插件依赖也会影响可用性。

* Linux 容器采集需要访问相应的容器运行时和日志目录。eBPF 插件还依赖内核、探针库和权限。
* [Windows 事件日志](../plugins/input/extended/service-wineventlog.md)和 [ETW](../plugins/input/extended/service-etw.md) 仅在 Windows 构建中注册。
* Go 插件的分平台清单见 [plugins.yml](https://github.com/alibaba/loongcollector/blob/main/plugins.yml)，原生插件的注册条件见 [PluginRegistry.cpp](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/PluginRegistry.cpp)。

对于已校验的 Linux 发行包，在解压目录运行 `ldd ./loongcollector`。例如，v3.4.4 的 ARM64 程序依赖 `libsasl2.so.3`，而 Ubuntu 24.04 的 `libsasl2-2` 提供 `.so.2`。请安装提供所需版本的兼容包，或使用带有运行库的[官方镜像](start-with-container.md)。不要把其他主版本的库直接改名或软链接为 `.so.3`。

如需在本机运行，且已安装 Docker，可从相同版本、相同架构的官方镜像中复制兼容库。下例适用于 Linux ARM64。仅对当前终端启动的进程设置查找路径，不修改系统库。

```bash
IMAGE=ghcr.io/alibaba/loongcollector:3.4.4
docker pull "$IMAGE"
mkdir -p "$PWD/runtime-libs"
cid=$(docker create "$IMAGE")
docker cp -L "$cid:/usr/lib/aarch64-linux-gnu/libsasl2.so.3" "$PWD/runtime-libs/libsasl2.so.3"
docker rm "$cid"
export LD_LIBRARY_PATH="$PWD/runtime-libs${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
ldd ./loongcollector
```

确认所有依赖均可解析后再启动。通过 systemd 启动时，登录终端中的变量不会自动传给服务，需在服务的 `[Service]` 段用 `Environment=LD_LIBRARY_PATH=/usr/local/loongcollector/runtime-libs` 指定实际目录。涉及 Kerberos 或 SASL 认证时还需相应的认证模块，详见 [Dockerfile_release](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_release)。
