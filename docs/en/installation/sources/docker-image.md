# Docker images

## Prerequisites

[Download the source](download.md) and install [Docker Engine](https://docs.docker.com/engine/install/). Run the commands from the repository root on Linux. This example uses a Linux release package for the host architecture and reuses the runtime dependencies in the official v3.4.4 image. If you build the package locally, check its dependencies against those libraries.

## Building the image

1. Prepare the distribution package. To build from source, follow the [build instructions](build.md) to prepare a clean checkout and install the host packaging tools. Running `make dist` removes the existing `dist/` directory. On x86-64 it also downloads runtime libraries from OSS. Back up any archives you want to keep. The commands below use public dependencies and disable host configuration imports and SSH agent forwarding. If you have a [release package](../release-notes/release-notes.md), verify it, put it in `dist/`, set `VERSION=3.4.4` in the same terminal and skip to step 2. The version and architecture in the filename must match the build arguments. Check the exit status and inspect the file list with `tar -tzf` to confirm that the executable, runtime libraries, and configuration are present and match the expected version.

    ```bash
    VERSION=0.0.2
    make dist VERSION="$VERSION" DOCKER_BUILD_EXPORT_GO_ENVS=false DOCKER_BUILD_COPY_GIT_CONFIGS=false DOCKER_BUILD_USE_BUILDKIT=false
    ```

2. Build and inspect the image. The command below copies the archive and startup script to a temporary build directory. It does not push the image. The Dockerfile removes files only in the new image layer. You can remove the temporary directory after the build.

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

To test the result with the [Docker guide](../start-with-container.md), keep the current `IMAGE` value and skip the `IMAGE=ghcr.io/...` and `docker pull` lines in the example. If the package cannot be found, check the version and architecture under `dist/`. An example file name is `loongcollector-3.4.4.linux-amd64.tar.gz`.

The repository target `make docker VERSION="$VERSION" DOCKER_BUILD_USE_BUILDKIT=false DOCKER_PUSH=false` uses the CentOS-based [Dockerfile_production](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_production), builds `aliyun/loongcollector:$VERSION` by default and relies on legacy package repositories. The official [release workflow](https://github.com/alibaba/loongcollector/blob/main/.github/workflows/auto-release.yaml) uses the Ubuntu-based [Dockerfile_release](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_release). To reproduce a release build, check the base image and dependencies in the workflow for that version.
