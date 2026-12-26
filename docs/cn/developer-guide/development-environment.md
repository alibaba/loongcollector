# 开发环境

初次构建完整发行包可参考[源代码编译](../installation/sources/build.md)。日常开发可让构建容器保留 CMake 缓存和已编译的目标文件，修改代码后只重建受影响的部分。

## 进程结构

Linux 下，主程序 `loongcollector` 通过 `libGoPluginAdapter.so` 与 Go 插件库 `libGoPluginBase.so` 交互。适配库保存 C++ 侧注册的回调，插件库负责 Go 输入、处理、聚合和输出。修改接口时，主程序、适配库和 Go 插件库需要使用同一版本的接口重新构建。运行时还要准备当前构建启用的其他动态库。

![C++ 主程序、适配库和 Go 插件库之间的调用关系](https://sls-opensource.oss-us-west-1.aliyuncs.com/ilogtail/ilogtail-adapter-cgo.png)

## 目录结构 <a name="iKc61"></a>

```text
.
├── core                  # C++ 核心
│   ├── CMakeLists.txt    # CMake 入口
│   ├── go_pipeline       # Go 插件适配层
│   └── logtail.cpp       # Linux 主程序入口
├── pkg                   # Go 数据模型、接口和公共库，含独立 go.mod
├── plugin_main           # Go 动态库入口
├── pluginmanager         # Go 插件的加载与调度
├── plugins               # Go 插件实现
├── go.mod                # 根模块及依赖
├── docker                # 构建和运行镜像定义
├── scripts               # 构建与测试脚本
└── Makefile              # 构建目标
```

## 开发镜像

按[下载](../installation/sources/download.md)获取仓库和子模块。以下命令都从仓库根目录开始。在宿主机确认 Docker 可用，从当前分支的 [Dockerfile_build](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_build) 读取编译镜像，避免使用其他分支的依赖版本。

```bash
docker version
image=$(awk '$1 == "FROM" && /loongcollector-build-linux/ {print $2; exit}' docker/Dockerfile_build)
test -n "$image" && docker pull "$image"
```

镜像提供编译器和[编译依赖](../installation/sources/dependencies.md)。Linux 依赖默认位于 `/opt/logtail/deps`。可以使用仓库内的开发容器配置，也可[直接启动编译容器](#VsYKL)。

## 使用 VS Code 构建开发环境

### 1. 安装插件 <a name="zpMpx"></a>

安装 [VS Code Dev Containers](https://code.visualstudio.com/docs/devcontainers/containers)，并确认编辑器可以连接 Docker。请在独立、受信任的开发机上操作。

### 2. 创建镜像开发环境配置 <a name="S3QyX"></a>

仓库已包含 [`.devcontainer/devcontainer.json`](https://github.com/alibaba/loongcollector/blob/main/.devcontainer/devcontainer.json) 和对应的 Dockerfile。使用前请检查以下设置。

- `initializeCommand` 在宿主机运行 `.devcontainer/gen_env.sh`。该脚本需要 `$HOME/.ssh/id_rsa.pub`，将公钥复制到构建上下文。不要将私钥放入仓库或镜像。
- 默认配置启用特权模式、Docker 守护进程、SSH 服务，并挂载宿主机的 `/` 和 `/sys`。只需编译时可使用下文的单目录挂载方式。
- 容器的系统版本必须满足编辑器服务端的运行要求。若无法启动远程扩展，请在宿主机编辑代码，在独立编译容器中运行构建命令。

### 3. 在容器中打开代码库 <a name="Rsqu1"></a>

在 VS Code 中打开仓库根目录，执行 `Dev Containers: Reopen in Container`。进入容器终端后检查工作目录、Go 工具链和 CMake。Go 最低版本由 `go.mod` 指定，CMake 最低版本由 `core/CMakeLists.txt` 指定。

```bash
pwd
go version
cmake --version
git submodule status --recursive
```

### 4. 在容器中进行编译 <a name="wEf4T"></a>

在已初始化子模块的 Linux 构建环境中执行。首次编译可以先限制并行度，再根据可用内存调整。构建会写入工作树及依赖目录，请使用独立的开发副本。

```bash
(
  set -eu
  cmake -S core -B core/build \
    -DCMAKE_BUILD_TYPE=Debug -DLOGTAIL_VERSION=0.0.1 \
    -DBUILD_LOGTAIL=ON -DBUILD_LOGTAIL_UT=OFF \
    -DENABLE_AGENTSIGHT=ON -DCMAKE_EXPORT_COMPILE_COMMANDS=ON
  cmake --build core/build --parallel 2
  ./scripts/upgrade_adapter_lib.sh
  test -s pkg/logtail/libGoPluginAdapter.so
)
```

- 只修改 C++ 源文件时，重新运行 `cmake --build`。增删源文件或修改编译选项后，先重新执行配置命令。要编译[单元测试](test/unit-test.md)，设置 `-DBUILD_LOGTAIL_UT=ON`。
- 按[Go 插件本地编译](../installation/sources/build.md#go-插件本地编译)构建共享库，并核对生成的插件导入。只修改 Go 插件时，重复这一步即可。更新适配接口时，先重新编译 C++ 并运行 `./scripts/upgrade_adapter_lib.sh`。该脚本会替换工作树中的 `pkg/logtail/libGoPluginAdapter.so`，提交前请检查差异。
- `make core` 和 `make all` 等顶层目标会清理构建目录。需要保留增量构建结果时请直接使用上面的命令。

### 5. 获取编译产出 <a name="X0fef"></a>

#### 主要产物路径（相对仓库根目录）

| 产物 | 路径 |
| --- | --- |
| 主程序 | `core/build/loongcollector` |
| 适配库 | `core/build/go_pipeline/libGoPluginAdapter.so` |
| Go 插件库 | `output/libGoPluginBase.so` |
| eBPF 驱动 | `core/build/ebpf/driver/libeBPFDriver.so` |
| 性能分析库 | `core/build/_thirdparty/coolbpf/src/profiler/release/libprofiler.so` |

#### 组装可运行目录 `output/`

以下命令针对前述 Linux 构建选项。`libcoolbpf` 和 `libagentsight` 的路径来自[构建脚本](https://github.com/alibaba/loongcollector/blob/main/scripts/gen_build_scripts.sh)。请在刚完成构建的同一个容器中执行，确保 `output/libGoPluginBase.so` 来自本次编译。自定义依赖安装目录时请同步替换路径。`--version` 仅检查主程序，加载 Go 插件还需用下文的测试配置验证。

```bash
(
  set -eu
  test -s output/libGoPluginBase.so
  mkdir -p output/conf/continuous_pipeline_config/local output/conf/instance_config/local
  cp core/build/loongcollector core/build/go_pipeline/libGoPluginAdapter.so output/
  cp core/build/ebpf/driver/libeBPFDriver.so output/
  cp core/build/_thirdparty/coolbpf/src/profiler/release/libprofiler.so output/
  cp -L /opt/logtail/deps/lib/libcoolbpf.so.1.0.0 /opt/logtail/deps/lib/libagentsight.so output/
  cd output
  test -x ./loongcollector
  for file in loongcollector libGoPluginAdapter.so libGoPluginBase.so libeBPFDriver.so \
    libprofiler.so libcoolbpf.so.1.0.0 libagentsight.so; do
    test -s "$file"
  done
  LD_LIBRARY_PATH=".:${LD_LIBRARY_PATH:-}" ./loongcollector --version
)
```

## 直接使用镜像编译 <a name="VsYKL"></a>

### 1. 进入源代码顶层目录

在宿主机进入专用的仓库副本。确认已执行[开发镜像](#开发镜像)中的命令，并在同一终端使用 `image` 变量。启动容器前在宿主机更新子模块，避免在容器内挂载 Git 凭据。

### 2. 创建编译容器，并挂载代码目录

```bash
build_id=$(docker run -d --user 0 \
  -e PERL=/usr/bin/perl -e OPENSSL_NO_VENDOR=0 \
  -e PERL5LIB=/usr/share/perl5:/usr/lib64/perl5/vendor_perl:/usr/share/perl5/vendor_perl:/usr/lib64/perl5 \
  -v "$PWD:/src" -w /src \
  --entrypoint /bin/bash "${image:?Set image first}" -c 'exec sleep infinity') &&
  printf 'Build container: %s\n' "${build_id:?}"
```

创建失败时请停止操作。保留输出的容器 ID，在同一终端执行后续 Docker 命令。示例按 `Dockerfile_build` 设置容器用户和 Perl 环境。容器内的 root 用户可以写入挂载的代码目录，生成文件可能归 root 所有。只挂载用于本次构建的可信副本。

### 3. 进入容器

```bash
docker exec -it "${build_id:?}" bash
```

### 4. 在容器内编译

按[在容器中进行编译](#wEf4T)和[获取编译产出](#X0fef)操作。退出终端后可以再次进入同一个容器。确认不再需要容器内的缓存后，在宿主机执行 `docker rm -f "${build_id:?}"` 删除该测试容器。

## 使用编译产出

### 1. 修改官方镜像的启动命令

在宿主机新建临时调试容器，选择与构建产物版本和架构匹配的运行镜像。下例使用 3.4.4 的运行环境。请在同一终端执行以下命令，任何一步失败都应停止并排查。无需挂载宿主机根目录或替换正在运行的实例。

```bash
debug_id=$(docker run -d --entrypoint /usr/bin/sleep \
  ghcr.io/alibaba/loongcollector:3.4.4 infinity) &&
  printf 'Debug container: %s\n' "${debug_id:?}"
```

### 2. 将编译的主程序和动态库复制到容器

以下命令检查所有预期产物，并在复制后核对宿主机和容器内的文件摘要。Linux 宿主机需要 `sha256sum`。

```bash
(
  set -eu
  cd output
  set -- loongcollector libGoPluginAdapter.so libGoPluginBase.so libeBPFDriver.so \
    libprofiler.so libcoolbpf.so.1.0.0 libagentsight.so
  for file in "$@"; do
    test -s "$file"
    docker cp "$file" "${debug_id:?}:/usr/local/loongcollector/"
  done
  sums=$(sha256sum "$@")
  printf '%s\n' "$sums" | docker exec -i "${debug_id:?}" sha256sum -c -
  docker exec "${debug_id:?}" ./loongcollector --version
)
```

把[快速开始](../installation/quick-start.md)中的 YAML 另存为宿主机仓库根目录下的 `quickstart.yaml`。以下命令把配置复制到容器并在容器内启动采集器。

```bash
(
  set -eu
  test -s quickstart.yaml
  docker cp quickstart.yaml "${debug_id:?}:/usr/local/loongcollector/conf/continuous_pipeline_config/local/"
  docker exec -d "${debug_id:?}" sh -c 'exec ./loongcollector >stdout.log 2>stderr.log'
)
```

等几秒后，在同一终端向容器内的文件追加一条日志。等待采集后检查输出，预期能看到 `"message":"hello-from-debug"`。若没有结果，请检查容器内的 `stderr.log`、`log/loongcollector.LOG` 和 `log/go_plugin.LOG`。

```bash
docker exec "${debug_id:?}" sh -c 'echo hello-from-debug >> /usr/local/loongcollector/simple.log'
```

```bash
docker exec "${debug_id:?}" grep -F -m 1 '"message":"hello-from-debug"' stdout.log
```

完成后，执行 `docker rm -f "${debug_id:?}"` 删除本次调试容器。需要保留的日志应提前复制出来。

## 常见问题

### 1. 更新代码后编译错误

头文件缺失时，检查当前提交的镜像标签、`/opt/logtail/deps` 和构建缓存中的 `DEPS_ROOT`。如果镜像已更新，重新拉取并创建编译容器。使用 VS Code 时执行 `Dev Containers: Rebuild Container`。更换架构或编译器后，请在新的构建目录中重新配置 CMake。

### 2. 更新代码后无法编译 C++ 代码

如果 CMake 报告 `core/_thirdparty` 下缺少子目录或 `CMakeLists.txt`，请在宿主机仓库根目录执行以下命令，再重新配置 CMake。

```bash
git submodule update --init --recursive
git submodule status --recursive
```
