# 开发环境

虽然[源代码编译](../installation/sources/build.md)已经提供了方便的 LoongCollector 编译方法，但却不适合开发场景。因为开发过程中需要不断进行编译调试，重复全量编译的速度太慢，因此需要构建支持增量编译开发环境。

## 进程结构

LoongCollector 为了支持插件系统，引入了 libGoPluginAdaptor 和 libGoPluginBase（以下简称 adaptor 和 base）这两个动态库，它们与 LoongCollector 之间的关系如下：<br />
LoongCollector 动态依赖于这两个动态库（即 binary 中不依赖），在初始化时，LoongCollector 会尝试使用动态库接口（如 dlopen）动态加载它们，获取所需的符号。<br />
Adaptor 充当一个中间层，LoongCollector 和 base 均依赖它，LoongCollector 向 adaptor 注册回调，adpator 将这些回调记录下来以接口的形式暴露给 base 使用。<br />
Base 是插件系统的主体，它包含插件系统所必须的采集、处理、聚合以及输出（向 LoongCollector 递交可以视为其中一种）等功能。<br />
因此，完整的 LoongCollector 包含loongcollector 、libGoPluginAdaptor.so 和 libGoPluginBase.so 3个二进制文件。

![image.png](https://sls-opensource.oss-us-west-1.aliyuncs.com/ilogtail/ilogtail-adapter-cgo.png)

## 目录结构 <a name="iKc61"></a>

LoongCollector 的大致目录结构如下：

```shell
.
├── core                  # C++核心代码
│   ├── CMakeLists.txt    # C++项目描述文件
│   └── logtail.cpp       # C++ 主函数入口（当前仓库）
├── plugins               # Go插件代码
├── go.mod                # Go项目描述文件
├── docker                # 辅助编译的镜像描述目录
├── scripts               # 辅助编译的脚本目录
└── Makefile              # 编译描述文件
```

`core` 目录包含 LoongCollector C++ 核心代码，主函数入口为 `logtail.cpp`。C++ 工程使用 CMake 描述，`CMakeLists.txt` 为总入口，各子目录中的 `CMakeLists.txt` 描述对应编译目标。

顶层目录.本身就是一个Go项目，该项目为 LoongCollector 插件，go.mod为其描述文件。插件代码主体在plugins目录。

docker目录和scripts目录分别为辅助编译的镜像描述目录和脚本目录。Makefile为整个 LoongCollector 的编译描述文件，对编译命令进行了封装。

## 开发镜像

LoongCollector 依赖了诸多第三方库（详见[编译依赖](../installation/sources/dependencies.md)

LoongCollector 提供了预编译依赖的镜像辅助编译。开发镜像的地址在`sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector-build-linux`，可通过下面命令获取。

```shell
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector-build-linux
```

开发镜像预先安装了gcc和go编译器，更新了git，为了代码风格统一安装了clang-format、go-tools，为了便于调试也安装了gdb、go-delve等工具。为方便国内开发者，预先设置了GOPROXY="[https://goproxy.cn,direct"](https://goproxy.cn,direct")。

```shell
$ gcc --version
gcc (GCC) 9.3.1 20200408 (Red Hat 9.3.1-2)
$ go version
go version go1.26.12 linux/amd64
$ git --version
git version 2.46.2
```

C++核心的编译依赖在/opt/logtail/deps/目录下，该路径是CMakeLists.txt的DEFAULT_DEPS_ROOT（可以查看./core/dependencies.cmake找到修改路径的变量）。

```shell
$ ls /opt/logtail/deps/
bin  include  lib  lib64  share  ssl
```

如果需要安装更多工具或编译依赖，可以在开发镜像上镜像叠加，制作自定义的开发镜像。

```dockerfile
from sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector-build-linux
yum -y install ...
go install ...
```

## 使用VS Code构建开发环境

[VS Code](https://code.visualstudio.com/)通过[Remote Development](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.vscode-remote-extensionpack)插件可以实现远程开发、在镜像中开发，甚至远程+镜像中开发，在镜像中开发的功能使得编译环境在不同部署间都能保持统一。由于VS Code免费而功能强大，因此我们选用VS Code来为 LoongCollector 创建一致的、可移植的开发环境。

### 1. 安装插件  <a name="zpMpx"></a>

在VS Code的Marketplace中搜索“Remote Development”安装插件。<br />![image.png](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/developer-guide/development-environment/vscode-remote-development-plugin.png)

### 2. 创建镜像开发环境配置  <a name="S3QyX"></a>

在 LoongCollector 代码库的顶层目录创建`.devcontainer`目录，并在里面创建`devcontainer.json`文件，文件的内容如下：

```json
{
  "image": "sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector-build-linux:3.0.0",
  "customizations": {
    "vscode": {
      "extensions": [
        "golang.Go",
        "ms-vscode.cpptools-extension-pack",
        "DavidAnson.vscode-markdownlint",
        "redhat.vscode-yaml"
      ]
    }
  }
}
```

其中，image指定了 LoongCollector 的开发镜像地址，customizations.vscode.extensions指定了开发环境的插件。部分插件介绍如下，开发者也可以按照自己的习惯进行修改，[欢迎讨论](https://github.com/alibaba/loongcollector/discussions/299)。

| **插件名** | **用途** |
| --- | --- |
| golang.Go | Go开发必备插件 |
| ms-vscode.cpptools-extension-pack | C++开发必备插件 |
| DavidAnson.vscode-markdownlint | Markdown代码风格检查 |
| redhat.vscode-yaml | YAML语言支持 |

### 3. 在容器中打开代码库  <a name="Rsqu1"></a>

使用Shift + Command + P（Mac）或Ctrl + Shift + P（Win）打开命令面板，输入`reopen`，选择`Remote-Containers: Reopen in Container`。<br />![image.png](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/developer-guide/development-environment/reopen-in-palette.png)<br />或者若出现如下图提示，则可以直接点击在容器中重新打开。<br />![image.png](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/developer-guide/development-environment/reopen-in-tip.png)<br />首次打开时会比较慢，因为要下载编译镜像并安装插件，后面再次打开时速度会很快。按照提示进行镜像Build。<br />完成上述步骤后，我们已经可以使用VS Code进行代码编辑，并在其中进行代码编译。<br />注：如果以前拉取过编译镜像，可能需要触发`Remote-Containers: Rebuild Container Without Cache`重新构建。

### 4. 在容器中进行编译  <a name="wEf4T"></a>

打开新Terminal（找不到的可以在命令面板中打Terminal，选择新开一个）<br />![image.png](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/developer-guide/development-environment/terminal.png)

- 编译Go插件

```bash
go mod tidy       # 若需要更新插件库
make plugin_local # 每次更新插件代码后从这里开始
```

![image.png](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/developer-guide/development-environment/go-compile-result.png)<br />如果只是对插件代码进行了修改，则只需要执行最后一行命令即可增量编译。

- 编译C++代码

```bash
git submodule update --init # 初始化并更新所有子模块
mkdir -p core/build # 若之前没有建过
cd core/build
# 新目录使用 Ninja，并保留本机编译缓存
cmake -G Ninja -DCMAKE_C_COMPILER_LAUNCHER=ccache -DCMAKE_CXX_COMPILER_LAUNCHER=ccache ..
cmake --build . --parallel "$(nproc)"
```

![image.png](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/developer-guide/development-environment/c%2B%2B-compiling.png)<br />![image.png](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/developer-guide/development-environment/c%2B%2B-compile-result.png)

修改 C++ 代码或已有的 .proto 文件后，执行最后一行即可。CMake 重新配置时只写回内容改变的 Protobuf 和 gRPC 文件。增加或删除 C++ 文件后，先重新执行 `cmake ..`。

已有 Makefiles 构建目录可以直接用 `cmake --build .`。切换生成器时另建构建目录，避免混用缓存。用 `ccache -s` 查看命中率。跨容器复用时保留工作目录和 ccache 目录，按架构和代码信任范围隔离缓存。

Windows x64 的镜像、编译和单测步骤见 [Windows 开发镜像](../../../docker/windows/README.md)。

### 复现 CI 构建与端到端测试

- Linux x86-64 构建和静态检查使用自托管的 Ubuntu runner，预装 Go 1.26.12。`BuildCoreArm64` 使用原生自托管池 `loongcollector-linux-arm64`，同样预装 Go 1.26.12。CI 在空工作区按当前提交记录的 SHA 并行拉取 coolbpf 和 DCGM。开发机已有工作树时仍使用 `git submodule update --init`。
- 在仓库根目录执行 `python3 scripts/ci/list_e2e.py` 列出测试套件。工作流并行构建采集器镜像和 Go 测试程序，各构建一次。`test/e2e/test_cases` 每个子目录对应一个独立作业，例如 `E2E (input_canal)`。新增目录自动进入矩阵，耗时较长的套件优先提交。
- 构建作业始终上传 GitHub 产物。在同一集群内，测试作业可优先按构建作业给出的 SHA-256 取回镜像和工具。取不到或校验失败时，自动从 GitHub 下载。缓存只保存短期副本，本地复现无需部署缓存。
- 每个测试作业在小型自托管 runner 池 `loongcollector-e2e-small` 上使用独立的 Docker 服务和工作区，资源不足时排队。测试进程超时为 30 分钟。一个作业失败时，其他套件继续运行。有写权限的成员可[单独重跑对应作业](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/re-run-workflows-and-jobs)，下游时间线也会重新汇总。工作流只在下载或完整性校验失败时自动重试一次下载。
- 复现失败项时，先准备测试镜像 `aliyun/loongcollector:0.0.1` 和 Docker Compose v2.7.0，在仓库根目录运行 `TEST_CASE=input_canal ./scripts/e2e.sh e2e`，将 `input_canal` 替换为作业名中的目录名。使用 Docker-in-Docker 时，runner 和 Docker 服务须共享相同路径下的工作区和本地套接字，设置 `LOONGCOLLECTOR_DOCKER_SOCKET` 指向该套接字。不要挂载物理主机的 Docker 套接字。

默认的编译选项代码可能被优化，若需要Debug建议修改CMAKE_BUILD_TYPE开关。替换上述第2行为

```bash
cmake -D CMAKE_BUILD_TYPE=Debug ..
```

同理，若需要明确需要代码优化，则将上面的Debug改为Release。

默认的编译开关没有打开UT，如果需要编译UT，需要增加BUILD_LOGTAIL_UT开关。替换上述第2行为

```bash
cmake -DBUILD_LOGTAIL_UT=ON ..
```

**AgentSight（`libagentsight.so` / `InputAgentSight`）**：Linux 上 `core/CMakeLists.txt` 默认 `ENABLE_AGENTSIGHT=ON`，一般 **`cmake ..` 无需额外开关** 即会编译 coolbpf 里的 AgentSight FFI。若曾显式关过或 CMake 缓存里为 OFF，需重新打开：

```bash
cmake -DENABLE_AGENTSIGHT=ON ..
```

确认是否开启：在 `core/build` 下查看 `cmake` 输出中的 `ENABLE_AGENTSIGHT=ON`，或检查是否存在 `core/build/_thirdparty/coolbpf/src/agentsight/release/libagentsight.so`。CI / `make core` 也会传 `-DENABLE_AGENTSIGHT=ON`（见 `scripts/gen_build_scripts.sh`、`Makefile`）。

- 制作镜像

目前不支持，没有安装docker，请直接在主机上进行编译。

### 5. 获取编译产出  <a name="X0fef"></a>

**编译目录与产物目录是同一个：`core/build/`。** 上述 C++ 编译步骤在容器内执行 `cd core/build && make` 后，产物直接落在该目录下；不要在仓库根目录另建 `build/` 编译。

由于 VS Code 将代码库目录挂载进镜像，主机与容器看到的是同一路径，主机上可直接访问 `core/build/` 下的文件。<br />![image.png](https://ilogtail-community-edition.oss-cn-shanghai.aliyuncs.com/images/developer-guide/development-environment/artifacts-on-host.png)<br />镜像内默认使用 root 编译，主机上若遇权限问题可执行 `sudo chown -R $USER .`。

#### 主要产物路径（相对仓库根目录）

| 用途 | 路径 |
|------|------|
| 主程序 | `core/build/loongcollector` |
| Go 插件适配层 | `core/build/go_pipeline/libGoPluginAdapter.so` |
| Go 插件基础库 | `core/build/go_pipeline/libGoPluginBase.so` |
| eBPF 驱动 | `core/build/ebpf/driver/libeBPFDriver.so` |
| coolbpf 运行时 | `core/build/_thirdparty/coolbpf/src/libcoolbpf.so.1.0.0` |
| AgentSight FFI | `core/build/_thirdparty/coolbpf/src/agentsight/release/libagentsight.so` |
| 单元测试可执行文件 | `core/build/unittest/<模块>/<名称>_unittest` |
| 跑全部 core UT | 仓库根目录执行 `./scripts/run_core_ut.sh`（默认扫描 `core/build/unittest`） |

单元测试必须在 `core/build` 目录下运行，例如：

```bash
cd core/build
./unittest/ebpf/agentsight_message_util_unittest
```

#### 组装可运行目录 `output/`

本地调试推荐用脚本（从 `core/build` 拷贝二进制与 so，并同步配置）：

```bash
./run_scripts/restart.sh
```

也可手动拷贝核心文件：

```bash
mkdir -p output
cp -a ./core/build/loongcollector ./output/
cp -a ./core/build/go_pipeline/libGoPluginAdapter.so ./output/
cp -a ./core/build/go_pipeline/libGoPluginBase.so ./output/
cp -a ./core/build/ebpf/driver/libeBPFDriver.so ./output/
cp -a ./core/build/_thirdparty/coolbpf/src/libcoolbpf.so.1.0.0 ./output/
cp -a ./core/build/_thirdparty/coolbpf/src/agentsight/release/libagentsight.so ./output/
```

最终 `./output` 目录结构示例：

```text
./output
├── loongcollector              # 主程序（来自 core/build/loongcollector）
├── libGoPluginAdapter.so       # 插件接口
├── libGoPluginBase.so          # 插件 lib
├── libeBPFDriver.so
├── libcoolbpf.so.1.0.0
└── libagentsight.so            # AgentSight（restart.sh 会一并拷贝）
```

## 直接使用镜像编译  <a name="VsYKL"></a>

开发镜像 3.x 将工具链、依赖和语言环境分层，Linux 与 Windows 共用镜像版本号。2.x 继续维护原有构建环境。镜像版本与采集器发布版本独立。Windows 宿主机要求和编译命令见 [Windows 开发镜像](../../../docker/windows/README.md)。


如果不方便使用VS Code，也可以通过Docker手动挂载代码库目录的方式，启动编译镜像进入编译。

### 1. 进入源代码顶层目录

### 2. 创建编译容器，并挂载代码目录

```bash
docker run --name loongcollector-build -d \
  -v `pwd`:/src -w /src \
  sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector-build-linux:3.0.0 \
  bash -c "sleep infinity"
```

### 3. 进入容器

```bash
docker exec -it loongcollector-build bash
```

### 4. 在容器内编译

后续步骤均与VS Code的操作步骤相同。

## 使用编译产出

在主机上，编译的后的产出可以直接替换对应的文件使用。而对于容器场景，虽然在编译镜像内没有制作镜像能力，但通过下面的方法可以在不制作新镜像的情况下实现快速测试。

### 1. 修改官方镜像entrypoint

基于官方镜像包进行调试，首先用bash覆盖官方镜像的entrypoint，避免杀死 LoongCollector 后容器直接退出。

- docker：指定CMD

```bash
docker run -it --name docker_loongcollector -v /:/logtail_host:ro -v /var/run:/var/run aliyun/loongcollector:<VERSION> bash
```

- k8s：用command覆盖entrypoint

```yaml
   command:
        - sleep
        - 'infinity'
  # 删除livenessProbe，要不然会因为探测不到端口重启
```

### 2. 将自己编的二进制文件、so，替换到容器里

由于 LoongCollector 容器挂载了主机目录，因此将需要替换掉文件放到主机目录上容器内就能访问。

```bash
# 将开发机上编译的so scp到container所在node上
scp libGoPluginBase.so <user>@<node>:/home/<user>
```

主机的根路径在 LoongCollector 容器中位于/logtail_host，找到对应目录进行copy即可。

```bash
cp /logtail_host/home/<user>/libGoPluginBase.so /usr/local/loongcollector
```

## 改善vscode开发体验

### 1. 图形界面调试

我相信在有可能的情况下，没人愿意使用gdb命令界面进行调试，繁琐，不友好，因此第一步需要解决的就是使用现代图形化的调试界面调试代码。

1. 首先使用vscode打开ilogtail的项目目录；
2. 安装`devcontainer`插件（如果没有的话）；
3. 使用新的devcontainer配置文件：将项目目录下`.devcontainer`目录下的`devcontainer.json`里面的内容替换成`devcontainer.json.lldb`文件里面的内容。
4. 在开发容器里打开项目：打开`Command Palette`，输入`Reopen in container` 回车，如下图：

![1.png](https://s2.loli.net/2024/01/18/Y3WVivjBhnD1yfL.png)

![image-20240115003845492.png](https://s2.loli.net/2024/01/18/BGM17Etcyo6puKn.png)

5. `launch.json` 文件：进入`.vscode`目录下，修改`launch.json`文件输入内容如下：

```json
{
    "version": "0.2.0",
    "configurations": [
        {
            // 这个配置的目的主要用于第一次全量编译c++ core代码
            "type": "lldb",
            "request": "launch",
            "name": "First run",
            "program": "${workspaceFolder}/output/ilogtail",
            "args": [
                "--version"
            ],
            "preLaunchTask": "c++ first build",
            "cwd": "${workspaceFolder}"
        },
        {
            // 这个配置用于后续修改相关c++ core代码之后增量编译以及调试
            "type": "lldb",
            "request": "launch",
            "name": "Debug c++",
            "program": "${workspaceFolder}/output/ilogtail",
            "args": [
                // "--ilogtail_local_config_dir=${workspaceFolder}/config"
            ],
            "preLaunchTask": "c++ build",
            "cwd": "${workspaceFolder}",
            "preRunCommands": [
                "pro hand -p true -n false -s false SIGURG"
            ],
            "env": {
                "ALIYUN_LOGTAIL_USER_DEFINED_ID": "test",
                "default_container_host_path": "/logtail_host"
            }
        },
        {
            // 这个配置用于单独调试go插件代码
            "name": "Debug go",
            "type": "go",
            "request": "launch",
            "mode": "debug",
            "preLaunchTask": "go build",
            "program": "${workspaceFolder}/plugin_main/",
            "args": [
                // "--file-io=true",
                "--plugin=${workspaceFolder}/config/json-kafka.json",
                "--input-file=${workspaceFolder}/config/input.log",
                "--output-file=${workspaceFolder}/config/output.log"
            ],
            "env": {
                "LD_LIBRARY_PATH": "${workspaceFolder}/output/"
            }
        },
    ]
}

```

6. `tasks.json`文件：同样在`.vscode`目录下，新建文件`tasks.json`，文件内容如下：

```
{
    "version": "2.0.0",
    "tasks": [
        {
            "label": "mkdir build",
            "type": "shell",
            "command": "mkdir",
            "args": [
                "-p",
                "${workspaceFolder}/core/build"
            ]
        },
        {
            "label": "mkdir output",
            "type": "shell",
            "command": "mkdir",
            "args": [
                "-p",
                "${workspaceFolder}/output"
            ]
        },
        {
            "label": "cmake",
            "type": "shell",
            "command": "cmake",
            "args": [
                "-D",
                "CMAKE_BUILD_TYPE=Debug",
                "-D",
                "CMAKE_EXPORT_COMPILE_COMMANDS=1",
                "../"
            ],
            "options": {
                "cwd": "${workspaceFolder}/core/build"
            }
        },
        {
            "label": "make",
            "type": "shell",
            "command": "make",
            "args": [
                "-j",
                "$(nproc)"
            ],
            "options": {
                "cwd": "${workspaceFolder}/core/build"
            }
        },
        {
            "label": "make plugin_local",
            "type": "shell",
            "command": "make",
            "args": [
                "plugin_local",
            ],
            "options": {
                "cwd": "${workspaceFolder}"
            }
        },
        {
            "label": "cp",
            "type": "shell",
            "command": "cp",
            "args": [
                "-a",
                "./ilogtail",
                "./go_pipeline/libPluginAdapter.so",
                "${workspaceFolder}/output"
            ],
            "options": {
                "cwd": "${workspaceFolder}/core/build"
            }
        },
        {
            "label": "cp plugin_main",
            "type": "shell",
            "command": "cp",
            "args": [
                "-a",
                "${workspaceFolder}/output/libPluginAdapter.so",
                "${workspaceFolder}/core/go_pipeline/LogtailPluginAdapter.h",
                "${workspaceFolder}/pkg/logtail/"
            ]
        },
        {
            "label": "c++ first build",
            "type": "shell",
            "dependsOrder": "sequence",
            "dependsOn": [
                "make plugin_local",
                "mkdir build",
                "cmake",
                "make",
                "cp",
                "cp plugin_main"
            ],
        },
        {
            "label": "c++ build",
            "type": "shell",
            "dependsOrder": "sequence",
            "dependsOn": [
                "make",
                "cp"
            ],
        },
        {
            "label": "go build",
            "type": "shell",
            "command": "make",
            "args": [
                "plugin_main"
            ],
            "options": {
                "cwd": "${workspaceFolder}"
            }
        }
    ]
}
```

7. 打开vscode的调试那一栏，可以看到以下内容：

![image-20240115000234066.png](https://s2.loli.net/2024/01/18/bKZNQadM2fTltH8.png)

运行第一个选项`First run`：该选项主要进行第一次C++代码编译，并复制相关文件当指定目录；

8. 运行第二个选项`Debug c++`：打开`logtail.cpp`文件并打上断点

   ![image-20240115000951727.png](https://s2.loli.net/2024/01/18/SqoIDVCnf8OrTHv.png)

接着运行`Debug c++`选项，可以看到程序将中断在断点处：

![image-20240115001306196.png](https://s2.loli.net/2024/01/18/sV9lcoH7bEtiLJm.png)

后续修改相关c++代码之后需要进行调试就只需要执行`Debug c++`选项就可以了。

> launch.json和tasks.json文件的结合会使调试过程变得非常灵活，上面我提供的launch.json和tasks.json文件只是我自己开发的时候用的，各位可以自行进行修改以满足需求。
>
> 各位也可以通过为调试相关选项配置快捷键，配合`launch.json和tasks.json`文件实现真正的一键调试，这将极大的改善开发体验。

9. `Debug go`选项就是用来调试go插件系统的，比较简单，就不多说了，可以结合[纯插件模式启动](https://ilogtail.gitbook.io/ilogtail-docs/developer-guide/plugin-development/pure-plugin-start)这篇文档和`launch.json`文件中的`Debug go`配置以及`plugin_main.go`源码文件自行领悟；我提供两份配置文件方便做测试：

```json
{
    "inputs": [
        {
            "detail": {
                "FieldName": "content",
                "InputFilePath": "/workspaces/ilogtail_src/config/input.log",
                "LineLimit": 1000
            },
            "type": "metric_debug_file"
        }
    ],
    "processors": [
        {
            "type": "processor_json",
            "detail": {
                "SourceKey": "content",
                "KeepSource": false,
                "ExpandDepth": 0,
                "IgnoreFirstConnector": true,
                "ExpandConnector": "_",
                "NestJsonKey": "message"
            }
        },
        {
            "type": "processor_add_fields",
            "detail": {
                "Fields": {
                    "config_file": "wo giao"
                }
            }
        }
    ],
    "flushers": [
        {
            "type": "flusher_kafka_v2_compatible",
            "detail": {
                "Brokers": [
                    "192.168.6.11:32245"
                ],
                "Topic": "test-topic"
            }
        }
    ]
}
```

```json
{
    "inputs": [
        {
            "detail": {
                "FieldName": "content",
                "InputFilePath": "/workspaces/ilogtail_src/config/input.log",
                "LineLimit": 1000
            },
            "type": "metric_debug_file"
        }
    ],
    "processors": [
        {
            "type": "processor_json",
            "detail": {
                "SourceKey": "content",
                "KeepSource": false,
                "ExpandDepth": 0,
                "IgnoreFirstConnector": true,
                "ExpandConnector": "",
                "NestJsonKey": "message"
            }
        },
        {
            "type": "processor_add_fields",
            "detail": {
                "Fields": {
                    "config_file": "wo giao"
                }
            }
        }
    ],
    "flushers": [
        {
            "type": "flusher_otlp",
            "detail": {
                "Logs": {
                    "Endpoint": "100.105.62.83:4317"
                }
            }
        }
    ]
}
```

### 2. 代码跳转

有了一键调试可以方便修改代码之后，下面就需要解决阅读代码的问题，毕竟为了看一个调用函数实现得靠全文搜索那效率也太低了。

#### 2.1 安装clangd

1. 当你第一次通过`Command Palette`执行`Reopen in container`完成之后，vscode应该会跳出以下提示：

![image-20240115002642430.png](https://s2.loli.net/2024/01/18/BhZapEeMVYG9ygw.png)

这时候点击`Install`安装`clangd`，该程序就是提供代码跳转的；

如果出于某些原因你没有点的话可以通过呼出`Command Palette`执行`Rstart language server`，如果没有安装`clangd`那么它会再次跳出上面的提示框，接着就可以再次点击安装了：

![image-20240115003845492.png](https://s2.loli.net/2024/01/18/BGM17Etcyo6puKn.png)

又或者这样：

![PixPin_2024-01-18_23-00-23.png](https://s2.loli.net/2024/01/18/irsLjwBogf6cauI.png)

2. 点开vscode的设置页面，定位到`clangd`插件：

![image-20240115003340641.png](https://s2.loli.net/2024/01/18/EH5AnYhKO3ZbQ9w.png)

为`clangd` 添加以上截图中的运行参数：

```json
  "clangd.arguments": [
    "--background-index",
    "-j=32",
    "--all-scopes-completion",
    "--completion-style=detailed",
    "--header-insertion=iwyu",
    "--pch-storage=memory",
    "--enable-config",
    "--pretty",
    "--clang-tidy",
    "--header-insertion-decorators",
    "--fallback-style=Webkit"
  ],
```

> 其中的的`-j`选项后面的数字是你cpu的核心数，可以根据自己的实际情况进行修改。

#### 2.2 编译指令信息文件

当你执行完前面调试选项`First run`之后，会在`ilogtail项目目录/core/build`目录下生成一个名为`compile_commands.json`的文件，该文件包含了项目中每个文件的编译指令，例如编译器参数、定义的宏、包含的目录等，这些信息是从实际的构建过程中提取的；该文件也是clangd程序提供代码跳转能力的关键。

当你有了`clangd`以及`compile_commands.json`文件之后就可以通过鼠标点击来自由的在各个函数及其实现之间跳转了，极大的提升阅读代码的体验。

实际上此时你就应该可以通过鼠标随意点击任意函数进行代码跳转了，如果不行的话请呼出`Command Palette`执行`Rstart language server`来重启`clangd`程序。当第一次启动`clangd`的时候会读取`compile_commands.json`文件进行索引：

![image-20240115005943930.png](https://s2.loli.net/2024/01/18/QbYCDSvVIAocap6.png)

索引完成之后是下面这个状态：

![image-20240115010037830.png](https://s2.loli.net/2024/01/18/4eFKldVtGRzscYM.png)

## 常见问题

### 1. 更新代码后编译错误

如果发生编译错误，如

``` shell
/src/core/common/CompressTools.cpp:18:23: fatal error: zstd/zstd.h: No such file or directory
 #include <zstd/zstd.h>
                       ^
compilation terminated.
```

请确保本地编译镜像为最新版本。可使用以下命令更新：

``` shell
docker pull sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector-build-linux
```

若使用VS Code进行开发，请重新编译开发容器镜像。使用Shift + Command + P（Mac）或Ctrl + Shift + P（Win）打开命令面板，输入rebuild，选择`Dev-Containers: Rebuild Without Cache and Reopen in Container`。

### 2. 更新代码后无法编译C++代码

如果发生编译错误，如

``` shell
CMake Error at ebpf/driver/CMakeLists.txt:22 (add_subdirectory):
  The source directory

    /workspaces/loongcollector/core/_thirdparty/coolbpf

  does not contain a CMakeLists.txt file.
```

这是因为新代码增加了coolbpf子模块依赖，请使用以下命令拉取：

```bash
git submodule update --init # 初始化并更新所有子模块
```

拉取后，重新执行cmake命令即可正常编译。
