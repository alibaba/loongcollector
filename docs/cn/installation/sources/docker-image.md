# Docker 镜像

## 制作前准备

[下载源码](download.md)并安装 [Docker Engine](https://docs.docker.com/engine/install/)。在 Linux 上从仓库根目录执行以下命令。示例使用与宿主机同架构的 Linux 发行包，并复用 v3.4.4 官方镜像中的运行时依赖。用于本地验证时，请确认自编译包的依赖与该镜像兼容。

## 镜像制作

1. 准备发行包。使用源码构建时先按[编译说明](build.md)准备干净副本和宿主机打包工具。`make dist` 会删除已有的 `dist/`，在 x86-64 上还需从 OSS 下载运行库。请先备份需要保留的归档。下面的命令仅使用公开依赖，关闭本机配置导入和 SSH Agent 转发。已有[发布包](../release-notes/release-notes.md)时，校验后将压缩包放入 `dist/`，在同一终端设置 `VERSION=3.4.4`，直接执行第 2 步。文件名中的版本和架构必须与构建参数匹配。请检查上一步的退出状态和 `tar -tzf` 列出的文件，确认包含对应版本的主程序、运行库和配置后再继续。

    ```bash
    VERSION=0.0.2
    make dist VERSION="$VERSION" DOCKER_BUILD_EXPORT_GO_ENVS=false DOCKER_BUILD_COPY_GIT_CONFIGS=false DOCKER_BUILD_USE_BUILDKIT=false
    ```

2. 构建并检查镜像。以下命令把发行包和启动脚本复制到临时构建目录，不会上传镜像。Dockerfile 中的删除操作只影响新建的镜像层。构建完成后可删除临时目录。

    ```bash
    IMAGE="loongcollector-local:${VERSION:?Set VERSION first}"
    (
    set -eu
    case "$(uname -m)" in
      x86_64) ARCH=amd64 ;;
      aarch64|arm64) ARCH=arm64 ;;
      *) echo "Unsupported architecture" >&2; exit 1 ;;
    esac
    PACKAGE="dist/loongcollector-$VERSION.linux-$ARCH.tar.gz"
    CONTEXT=$(mktemp -d)
    printf 'Build context: %s\n' "$CONTEXT"
    tar -xzf "$PACKAGE" -C "$CONTEXT"
    cp scripts/loongcollector_control.sh "$CONTEXT/loongcollector-$VERSION/"
    docker build --build-arg VERSION="$VERSION" -t "$IMAGE" -f - "$CONTEXT" <<'EOF'
    FROM ghcr.io/alibaba/loongcollector:3.4.4
    ARG VERSION
    ENV LOONGCOLLECTOR_VERSION=$VERSION
    WORKDIR /usr/local
    RUN rm -rf /usr/local/loongcollector
    COPY loongcollector-${VERSION}/ /usr/local/loongcollector/
    WORKDIR /usr/local/loongcollector
    RUN mkdir -p data/checkpoint log run && chmod +x loongcollector loongcollector_control.sh
    EOF
    docker image inspect "$IMAGE" --format '{{.Os}}/{{.Architecture}}'
    )
    ```

按 [Docker 使用](../start-with-container.md)验证时，保留当前 `IMAGE`，跳过示例中的 `IMAGE=ghcr.io/...` 和 `docker pull` 两行。若提示发行包不存在，请核对 `dist/` 下的版本号和架构，例如 `loongcollector-3.4.4.linux-amd64.tar.gz`。

仓库目标 `make docker VERSION="$VERSION" DOCKER_BUILD_USE_BUILDKIT=false DOCKER_PUSH=false` 使用基于 CentOS 的 [Dockerfile_production](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_production)，默认生成 `aliyun/loongcollector:$VERSION`，依赖旧版软件源。官方[发布流程](https://github.com/alibaba/loongcollector/blob/main/.github/workflows/auto-release.yaml)使用基于 Ubuntu 的 [Dockerfile_release](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_release)。如需复现发布环境，请对照目标版本的发布流程核对基础镜像和依赖。
