# Windows x64 3.0.0 开发镜像

在仓库根目录打开 PowerShell。日常在宿主机执行 `scripts/windows/run.ps1` 启动容器。GitHub 的 `Build Windows` 和发布工作流在自托管的 Windows 容器内直接执行 `scripts/windows/build.ps1`。两种入口使用同一套编译和打包脚本。

```powershell
# 第一次拉取并执行完整检查
.\scripts\windows\run.ps1 -Pull -WithTests -Version 3.4.0
# 修改源文件后复用本地镜像和构建目录
.\scripts\windows\run.ps1 -WithTests -Version 3.4.0 -Jobs 4
```

## 镜像版本

开发镜像从 3.0.0 开始提供 Windows SDK 依赖层。Linux 与 Windows 采用相同的镜像版本号，2.x 保留给原有 Linux 构建环境。脚本的 `-Version` 指定采集器版本。要更换开发镜像，使用 `-Image`。

## 编译并行度与测试环境

默认使用最多 24 个逻辑处理器。内存较少时用 `-Jobs` 限制并行度。每次构建会输出并行度、MSVC 和 SDK 版本。核心与测试库分别生成预编译头，避免跨编译宏复用。切换编译器或 SDK 后使用全新的构建目录。

英文 Windows 的默认 ANSI 代码页可能是 1252。读取 GBK 样例的测试程序通过 `core/unittest/gbk.manifest` 请求中文代码页。此设置只影响这些测试进程，采集器仍使用目标主机的系统代码页。时间戳样例以 UTC 为基准。CI 会报告每个测试程序的结果，任一失败都会阻止上传 ZIP。

在 Windows Server 2022 Core 上，实测部分环境会忽略清单中的语言设置。自托管的 Windows Pod 可在一次性容器内、启动构建子进程之前执行以下步骤。只在容器内执行，避免改变开发机的时区和区域设置。自托管 runner 在接收任务之前检查新进程是否已使用代码页 936。

```powershell
tzutil.exe /s UTC
if ($LASTEXITCODE -ne 0 -or (tzutil.exe /g) -ne 'UTC') { throw 'Expected UTC in container' }
Set-WinSystemLocale -SystemLocale zh-CN
$cp = powershell.exe -NoProfile -NonInteractive -Command '[Text.Encoding]::Default.CodePage'
if ($cp -ne '936') { throw "Unexpected child code page $cp" }
```

## 准备宿主机

- 使用 x64 Windows 容器引擎。运行 `docker info --format '{{.OSType}}'` 应显示 `windows`。Linux Docker 主机无法直接运行此容器。在自托管池 `loongcollector-windows-x64` 中，每个任务使用独立的 Windows Server Core 2022 容器。工作流不需要 Docker 套接字，也不改宿主机服务。仅在专用开发虚拟机上传 `-StartDocker`，它会按需把禁用的 Docker 服务改为手动启动并启动服务。
- 安装 Visual Studio Build Tools 的 MSVC x64 工具、C++ CMake 工具、Windows SDK、VC 运行库、Git for Windows 和 x64 MinGW-w64。无需启动 Visual Studio IDE。用 `vswhere` 选择安装有 C++ 的最新工具集，选择具备 rc.exe、UCRT 和 x64 导入库的 Windows SDK。Git 和 gcc 需要在 PATH 中，也可以用 `-MinGW C:\local\mingw64` 指定工具目录。
- 配套预编译 SDK 建议用 MSVC 14.52 或更新的兼容工具集和 x64 CMake、Ninja。实测 14.44 链接时缺少部分 STL 符号。必须继续用旧工具集时，请用该工具集按下文从源码重建整套 SDK，并重新验证。更换工具集后不要复用旧的构建目录。
- 镜像提供 Server Core、Go 1.26.12、protoc、头文件及静态库。上面的宿主机工具仅只读挂载，MSVC 编译核心与 Adapter，MinGW 仅用于 CGO。每次运行打印实际工具版本，升级宿主机工具后请用新的构建目录验证。源码目录可写，请在独立工作副本中运行受信任代码。
- 默认使用 LTSC 2022 镜像 `sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector-build-windows:3.0.0` 对应的固定摘要。进程隔离要求宿主机兼容该容器。Server 2019 的进程隔离模式选择本机的 `lc-win:3.0.0-ltsc2019`，先按下文构建，不传 `-Pull`。也可用 `-Image` 显式选择镜像。

## 构建产物与复验

MSVC 使用 C++17、Release、静态 CRT 和 Ninja。Windows 关闭 SPL。容器执行项目的插件生成器并构建 Go 共享库，使用包内 Adapter 加载 DLL，检查四个导出符号。Go 固定 `GOTOOLCHAIN=local`。默认通过 Go 公共代理获取开源依赖。可用 `-GoProxy` 指定可信代理，或提供完整的模块下载缓存，例如 `-ModuleProxy "$HOME\go\pkg\mod\cache\download"`。后者以只读方式挂载并关闭容器网络，需包括生成器、tidy、测试依赖和历史模块元数据。

- 构建目录为 `core/build/community`。Go 缓存位于 `core/build/_go-mod` 与 `core/build/_go-build`。尽量保持 `-WithTests` 设置一致，复用对象文件。切换 SDK 或工具集时使用干净工作副本。
- `-WithTests` 验证移除插件后复用工作区可离线重建，校验重复配置时 Protobuf 文件时间戳不变，运行生成的全部 `*_unittest.exe`，并用原生文件输入和 Go 处理器验证 1,000 条有序记录。
- 生成 `dist/loongcollector-<版本>.windows-amd64.zip`，内含程序、两个 DLL、默认配置及 CGO 生成的头文件。PR 仅上传测试产物，手动运行 Build Windows 也可以只验证、不发布。正式发布使用同一构建入口。仅 auto-release 显式选择测试模式时保留原有模拟包。
- 旧版 SDK 的本地构建仍可使用原有批处理脚本。切换前请隔离构建目录，避免混用不同版本的 Protobuf 生成代码、头文件和静态库。

## GitHub 自托管 runner

- 池使用原生 Windows x64。将 `loongcollector-build-windows:3.0.0` 解析到与 `scripts/windows/run.ps1` 相同的镜像摘要，设置 `LC_WINDOWS_IMAGE_VERSION=3.0.0` 和 `WINDOWS_SDK`，并在容器启动时准备 Git 和一次性 runner。任务在自己的检出目录执行，工作区随 Pod 一起回收。
- 参考 `scripts/windows/run.ps1` 的挂载清单，只读提供工具链。验证 `C:\vc`、`C:\kits`、`C:\crt`、`C:\cm`、`C:\git`、`C:\mingw64` 均存在，确保检出代码前可运行 `git.exe`。不要将集群凭据、宿主工作区或签名密钥挂入任务。
- 进入同等环境的 PowerShell，在检出目录执行 `.\scripts\windows\build.ps1 -WithTests -Version 3.4.0 -Jobs 24` 可复现 PR 构建。调小并行度可用于较小的开发机。只有在测试全部通过之后才上传 ZIP。

## 重新构建镜像

```powershell
# 下载并校验预编译 SDK 和 Go 压缩包。只把这些文件与 Dockerfile 放进临时上下文
.\docker\windows\build-image.ps1 -Image lc-win:3.0.0
.\docker\windows\build-image.ps1 -Image lc-win:3.0.0-ltsc2019 -ServerCore ltsc2019
# 在已初始化 x64 MSVC 环境的开发者 PowerShell 中重建 SDK
.\docker\windows\build-sdk.ps1 -Output C:\lc-sdk
.\docker\windows\build-image.ps1 -Sdk C:\lc-sdk -Image lc-win:local
.\scripts\windows\run.ps1 -Image lc-win:local -WithTests
```

使用新的空输出目录。也可以直接传 `-FromSource`。SDK 可用 `-Part protobuf|boost|common|transport` 分组构建到不同目录，合并各目录内的 `deps` 后传入 `-Sdk`。下载来源及 SHA-256 见 [sources.json](sources.json)。更新时先核对 Linux 的头文件、补丁和链接方式，在自托管 runner 和目标宿主机上验证，再更新预编译包地址、哈希和镜像摘要。镜像中不保存源码工作区、签名密钥或宿主机 VS 安装。

| 依赖 | 原 Windows SDK | 3.0.0 | 兼容性检查 |
| --- | --- | --- | --- |
| Protobuf / protoc | 3.6.1 | 30.0 | 生成器与库成套更新。使用导入目标传递 Abseil 20240722.0 与 utf8_range |
| Boost | 1.68.0 | 1.87.0 | 显式链接静态库，保留 regex 缓存设置。ContainerHash 单独锁定 |
| Boost.ContainerHash | 随 Boost 1.68.0 | 1.80.0 | 保持 Windows 一次性采集的历史检查点哈希，避免升级后重跑任务 |
| curl | 7.61.1 | 8.5.0 | HTTP(S) 使用 OpenSSL，链接 Crypt32 |
| gperftools | 2.7 | 2.9.1 | 关闭跨工具集不兼容的 /GL。补齐 UCRT 入口并测试分配与释放 |
| JsonCpp | 1.8.4 | 1.9.3 | 静态运行库，覆盖 JSON 解析与序列化 |
| LZ4、zlib、Zstd | 1.8.3、1.2.11、1.5.2 | 保持版本 | 复用已对齐的 Windows 静态库 |
| OpenSSL、spdlog | 1.0.2p、1.12.0 | 保持版本 | SDK 仅提取所需头文件与库 |
| 其余公共依赖 | 旧 SDK | RE2 2023-03-01、LevelDB 1.22、gflags 2.2.1、yaml-cpp 0.7.0、GoogleTest 1.8.1 | 按锁定源码重建，RapidJSON 固定提交 |

Breakpad、win_uuid 等平台适配文件和已有 CityHash 继续取自校验过的旧 SDK。Windows 静态库使用 MSVC，Linux 的编译参数不直接套用。

### Windows 一次性采集检查点

[Boost 1.81 改变了 `hash_combine` 的算法](https://www.boost.org/doc/libs/1_87_0/libs/container_hash/doc/html/hash.html)。Windows 旧版用 MSVC 和 Boost 1.68 生成检查点。直接使用 Boost 1.87 的组合算法时，旧检查点可能被当成配置变更。Linux 已使用新版算法，保留它原有的工具链行为。

构建 Windows SDK 时，在编译所有 Boost 静态库之前装入官方 ContainerHash 1.80 头文件。`test-checkpoint.cpp` 用两条旧配置检查 MSVC 的结果。镜像验收继续运行原有 `PipelineConfigUnittest.TestOnetimeConfig`。更新依赖时若校验失败，先检查历史任务的恢复与过期行为，保留原检查点样本。
