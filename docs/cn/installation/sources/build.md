# 编译

## Linux 版本编译

### 编译前准备

按[下载](download.md)获取源码及子模块，安装 Git、GNU Make、[Go](https://go.dev/doc/install) 和 [Docker Engine](https://docs.docker.com/engine/install/)。在仓库根目录运行 `docker version` 确认服务端可用，并运行 `go version` 确认 Go 工具链满足 `go.mod` 要求。即使用 Docker 编译，`make all` 也会先在宿主机执行 `go mod tidy` 和 `go run` 生成插件导入文件。宿主机和构建容器都需要访问依赖源。

在 Linux 宿主机上准备 Bash、`nproc`、`curl` 和 `bc`。构建脚本使用它们确定并行度和选择镜像仓库。请使用路径不含空白字符和通配符的独立工作树，脚本中部分路径没有用引号括起。多个目标依赖 `clean`，会清理 `output/`、`core/build/` 和 `dist/` 等目录。先将要保留的制品移出工作树。不要在这些目录中存放运行中的采集器、配置或检查点。

运行 `make dist` 还需要宿主机提供 `file`、`strip`（binutils）、`tar` 和 `gzip`。打包 x86-64 程序时，[下载脚本](https://github.com/alibaba/loongcollector/blob/main/scripts/download_ebpflib.sh)会从北京或美西的 OSS 下载 `libebpf.so`、`libnetwork_observer.so` 和 `libcoolbpf.so.1.0.0`，覆盖打包目录中已有的同名文件。下载失败会中断打包。发布前请用 `tar -tzf` 核对归档内容，并确认随包分发的库符合预期。

### 编译目标 <a name="veSpV"></a>

| 目标 | 用途 |
| --- | --- |
| `all` | 默认目标。在容器内构建完整的 Linux 产物，要求 `ENABLE_AGENTSIGHT=ON`（默认）。 |
| `core` | 构建 C++ 核心，可按需开启单元测试。 |
| `plugin` | 当前独立构建脚本仍在 `core/build/plugin` 下构建适配库，而 CMake 在 `core/build/go_pipeline` 下生成目标。干净构建时请使用 `make all`，仅编译 Go 插件库时，使用下方带检查的本地编译步骤。 |
| `plugin_local` | 调用 `scripts/plugin_build.sh`，使用本机 Go 和 C 工具链构建插件动态库。 |
| `dist` | 先执行 `all`，再生成 `dist/loongcollector-<版本号>.linux-<架构>.tar.gz`。 |
| `docker` | 使用 `dist/` 中已有的同版本、同架构发行包制作[运行镜像](docker-image.md)。 |

`VERSION` 默认是 `0.0.1`，不带 `v`。如果出现头文件缺失，先用 `git submodule status --recursive` 检查子模块，再核对当前分支 [Dockerfile_build](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_build) 中的编译镜像及版本。不要混用其他分支的镜像和头文件。

### 使用镜像编译完整 LoongCollector

在仓库根目录执行以下命令。Docker 会将工作树复制到构建环境，请使用不含敏感文件、带凭证的 Git URL 或私有配置的干净副本。构建脚本可导入宿主机 Go 环境和 Git 配置。检测到 `SSH_AUTH_SOCK` 等条件满足时，还可能转发 SSH Agent。仅需公开依赖时，使用以下三个开关关闭导入和转发。`DOCKER_BUILD_USE_BUILDKIT=false` 在项目脚本中移除 SSH 挂载与 `--ssh default` 选项。

```bash
make all DOCKER_BUILD_EXPORT_GO_ENVS=false DOCKER_BUILD_COPY_GIT_CONFIGS=false DOCKER_BUILD_USE_BUILDKIT=false &&
  ls -l output/loongcollector output/libGoPluginAdapter.so output/libGoPluginBase.so
```

`scripts/gen_build_scripts.sh` 在 `generated_files/` 下生成脚本。Docker 构建完成后，复制脚本将主程序、适配库、插件库和配置复制到 `output/`。在 `output/` 目录中按[快速开始](../quick-start.md)配置并启动采集器。增量构建见[开发环境](../../developer-guide/development-environment.md)。

### Go 插件本地编译

在 Linux 上使用 [Go](https://go.dev/doc/install) 和支持 cgo 的 C 编译器。`scripts/plugin_build.sh` 不支持直接在 macOS 上构建此共享库。脚本会通过 `sudo` 在 Go 模块缓存中安装或重新构建静态库，建议使用独立的构建容器。所需 Go 版本由 [go.mod](https://github.com/alibaba/loongcollector/blob/main/go.mod) 声明，当前为 `1.26.12`。Linux 上构建 Journal 输入还需安装 systemd 开发文件，例如 Debian 或 Ubuntu 的 `libsystemd-dev`。

```bash
(
  set -eu
  go version
  test "$(go env GOOS)" = linux
  test "$(go env CGO_ENABLED)" = 1
  USER=$(id -un)
  export USER
  test -s plugins.yml
  export PLUGINS_CONFIG_FILE=plugins.yml,external_plugins.yml
  export GO_MOD_FILE=go.mod
  make import_plugins
  test -s plugins/all/all.go
  go mod download github.com/valyala/gozstd
  gozstd_dir=$(go list -m -f '{{.Dir}}' github.com/valyala/gozstd)
  test -n "$gozstd_dir" && test -f "$gozstd_dir/Makefile" || exit 1
  bash -e scripts/plugin_build.sh mod c-shared output 0.0.1 "$PLUGINS_CONFIG_FILE" "$GO_MOD_FILE"
  test -s output/libGoPluginBase.so
  grep -F '"github.com/alibaba/ilogtail/plugins/flusher/stdout"' plugins/all/all.go
)
```

以上命令使用默认插件列表，`external_plugins.yml` 可选。`make import_plugins` 和构建脚本都会重新生成导入文件并执行 `go mod tidy` 和 `go mod download`。请使用 `bash -e` 运行脚本，在导入或切换依赖目录失败时立即停止，避免在错误的目录执行清理。若使用自定义插件，请修改 `PLUGINS_CONFIG_FILE`，并将最后一步替换为对所需包和对应平台导入文件的检查。插件清单缺失或为空时，即使构建命令成功也可能没有注册目标插件。

请核对 `go.mod` 和 `go.sum` 的变化，并用对应版本的主程序加载生成的共享库。若 C++ 适配层或目标架构有变动，请先重新构建适配库，详见[开发环境](../../developer-guide/development-environment.md)。

## 编译时替换外部模块

定制 Provider 时，将 `PROVIDER_PATH` 指向实现目录。在已准备[编译依赖](dependencies.md)的环境中，从仓库根目录配置独立构建目录。将示例路径替换为实际路径。

```bash
cmake -S core -B build -DPROVIDER_PATH="$PWD/../core_extensions/provider"
```
