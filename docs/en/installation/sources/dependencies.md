# Build dependencies

Choose the target branch, platform and architecture before building. The matching [build image](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_build) includes the compilers, headers and static libraries. See [Build](build.md) for instructions.

| Component | Main dependencies | Purpose |
| --- | --- | --- |
| C++ core | Boost, gflags, spdlog | Filesystem access, startup options and runtime logging |
| Configuration and serialization | jsoncpp, yaml-cpp, Protobuf, gRPC | Configuration parsing, protocol code generation and data transport |
| Parsing and compression | RE2, LZ4, zlib, Zstandard | Regular expression matching and data compression |
| Networking and storage | libcurl, OpenSSL, LevelDB | HTTP, TLS and checkpoint storage |
| Native Kafka flusher | librdkafka | Kafka client and authentication support |
| Go plugins | Go toolchain, C compiler and system development libraries required by each plugin | Building a shared library with cgo |
| Unit tests | GoogleTest and Go testing tools | Running C++ and Go unit tests |

When checking dependencies for a specific version, review these files at the same commit. The links open `main` by default.

- [core/dependencies.cmake](https://github.com/alibaba/loongcollector/blob/main/core/dependencies.cmake) defines C++ dependency discovery, platform-specific logic and linking. The build image tag, submodule versions and compiler options determine which libraries the build uses.
- [go.mod](https://github.com/alibaba/loongcollector/blob/main/go.mod) declares the Go version, modules and replacements. [go.sum](https://github.com/alibaba/loongcollector/blob/main/go.sum) records module checksums. Run `go list -m all` from the repository root to see the resolved module versions.
- Review the [list of C++ dependency licenses](https://github.com/alibaba/loongcollector/blob/main/licenses/LICENSE_OF_ILOGTAIL_CPP_DEPENDENCIES.md) and the [dependency license check](../../developer-guide/code-check/check-dependency-license.md).

If the compiler reports missing headers or the linker reports unresolved symbols, check that the submodules are initialized, the container architecture matches the target platform, and the headers and libraries come from the same build environment.
