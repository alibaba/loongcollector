# 编译依赖

构建前先确定目标分支、平台和架构。使用仓库匹配的[构建镜像](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_build)可复用已安装的编译器、头文件和静态库。编译步骤见[编译](build.md)。

| 组件 | 主要依赖 | 用途 |
| --- | --- | --- |
| C++ 核心 | Boost、gflags、spdlog | 文件系统、启动参数和运行日志 |
| 配置与序列化 | jsoncpp、yaml-cpp、Protobuf、gRPC | 解析配置、生成协议代码、传输数据 |
| 解析与压缩 | RE2、LZ4、zlib、Zstandard | 正则匹配和数据压缩 |
| 网络与存储 | libcurl、OpenSSL、LevelDB | HTTP、TLS 和检查点存储 |
| Kafka 原生输出 | librdkafka | Kafka 客户端及相关认证能力 |
| Go 插件 | Go 工具链、C 编译器和各插件的系统开发库 | 通过 cgo 生成共享库 |
| 单元测试 | GoogleTest、Go 测试工具 | 运行 C++ 和 Go 单元测试 |

按目标版本检查依赖时，请在相同的提交上核对以下文件。链接默认打开 `main`。

- [core/dependencies.cmake](https://github.com/alibaba/loongcollector/blob/main/core/dependencies.cmake) 定义 C++ 依赖查找、平台分支和链接方式。构建镜像的标签、子模块版本和编译选项共同决定实际使用的库。
- [go.mod](https://github.com/alibaba/loongcollector/blob/main/go.mod) 声明 Go 版本、模块和替换规则，[go.sum](https://github.com/alibaba/loongcollector/blob/main/go.sum) 保存模块校验值。在仓库根目录运行 `go list -m all` 查看当前解析的模块版本。
- [C++ 依赖许可证清单](https://github.com/alibaba/loongcollector/blob/main/licenses/LICENSE_OF_ILOGTAIL_CPP_DEPENDENCIES.md) 和[依赖许可证检查](../../developer-guide/code-check/check-dependency-license.md)用于核对许可证。

如果编译时缺少头文件或链接时找不到符号，请检查子模块是否已初始化、容器架构与目标平台是否一致，以及头文件和库是否来自同一构建环境。
