# Build from source

## Building for Linux

### Prerequisites

Follow [Downloads](download.md) to get the source and submodules. Install Git, GNU Make, [Go](https://go.dev/doc/install) and [Docker Engine](https://docs.docker.com/engine/install/). From the repository root, run `docker version` to confirm that the Docker daemon is available. Run `go version` to check that the toolchain meets the requirements in `go.mod`. Even for Docker builds, `make all` first runs `go mod tidy` and `go run` on the host to generate the plugin imports. Both the host and the build container need access to dependency sources.

Install Bash, `nproc`, `curl`, and `bc` on the Linux host. The build scripts use these tools to set concurrency and select an image registry. Some scripts expand paths without quotes, so use a separate worktree whose path contains no whitespace or wildcard characters. Several targets depend on `clean`, which removes directories including `output/`, `core/build/`, and `dist/`. Move any artifacts you want to keep outside the worktree first. Keep running collectors, configurations, and checkpoints out of these directories.

The `make dist` target also requires `file`, `strip` (binutils), `tar`, and `gzip` on the host. When packaging an x86-64 binary, the [download script](https://github.com/alibaba/loongcollector/blob/main/scripts/download_ebpflib.sh) retrieves `libebpf.so`, `libnetwork_observer.so`, and `libcoolbpf.so.1.0.0` from OSS in Beijing or US West. It overwrites any files with those names in the staging directory. A failed download stops packaging. Before publishing, inspect the archive with `tar -tzf` and verify the bundled libraries.

### Build targets <a name="veSpV"></a>

| Target | Purpose |
| --- | --- |
| `all` | Default target. Builds the full Linux distribution in a container. Requires `ENABLE_AGENTSIGHT=ON`, the default. |
| `core` | Builds the C++ core, optionally with unit tests. |
| `plugin` | The standalone build script still looks for the adapter in `core/build/plugin`, but CMake creates the target in `core/build/go_pipeline`. Use `make all` for a clean build. To build only the Go plugin library, follow the local build steps below, including the checks. |
| `plugin_local` | Calls `scripts/plugin_build.sh` to build the plugin shared library with the local Go and C toolchains. |
| `dist` | Runs `all` and creates `dist/loongcollector-<version>.linux-<arch>.tar.gz`. |
| `docker` | Builds a [runtime image](docker-image.md) from a package in `dist/` with the same version and architecture. |

`VERSION` defaults to `0.0.1` without a leading `v`. If headers are missing, first check the submodules with `git submodule status --recursive`. Then verify the build image and version in [Dockerfile_build](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_build) on your branch. Use headers and images from the same branch.

### Building the full collector with Docker

Run the command below from the repository root. Docker copies the worktree into the build environment. Use a clean checkout without sensitive files, Git URLs containing credentials or private configuration. The build scripts can import the host's Go environment and Git configuration. They may also forward your SSH agent if `SSH_AUTH_SOCK` is set and other conditions are met. For public dependencies, use the three switches below to disable imports and forwarding. Setting `DOCKER_BUILD_USE_BUILDKIT=false` tells the project scripts to remove the SSH mount and the `--ssh default` option.

```bash
make all DOCKER_BUILD_EXPORT_GO_ENVS=false DOCKER_BUILD_COPY_GIT_CONFIGS=false DOCKER_BUILD_USE_BUILDKIT=false &&
  ls -l output/loongcollector output/libGoPluginAdapter.so output/libGoPluginBase.so
```

`scripts/gen_build_scripts.sh` generates scripts under `generated_files/`. After the Docker build, the copy script places the executable, adapter, plugin library and configuration in `output/`. From `output/`, follow the [quick start](../quick-start.md) to configure and run the collector. For incremental builds, see [Development environment](../../developer-guide/development-environment.md).

### Building Go plugins locally

On Linux, use [Go](https://go.dev/doc/install) and a C compiler suitable for cgo. `scripts/plugin_build.sh` cannot build this shared library directly on macOS. The script uses `sudo` to install or rebuild static libraries in the Go module cache. Use a dedicated build container. [go.mod](https://github.com/alibaba/loongcollector/blob/main/go.mod) specifies the required Go version, currently `1.26.12`. Building the Journal input on Linux also requires systemd development files such as `libsystemd-dev` on Debian or Ubuntu.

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

These commands use the default plugin list. The file `external_plugins.yml` is optional. Both `make import_plugins` and the build script regenerate the imports and run `go mod tidy` and `go mod download`. Run the script with `bash -e` to stop if an import fails or the script cannot enter the dependency directory. This prevents cleanup in the wrong directory. For custom plugins, change `PLUGINS_CONFIG_FILE` and adapt the final check to look for the required package in the generated file for your platform. A missing or empty list can produce a successful build without registering the intended plugins.

Review the changes to `go.mod` and `go.sum`. Load the resulting shared library with the matching collector binary. Rebuild the adapter first if the C++ adapter or target architecture has changed. See [Development environment](../../developer-guide/development-environment.md).

## Replacing external modules at build time

To use a custom provider, set `PROVIDER_PATH` to its implementation directory. Set up the [build dependencies](dependencies.md), then configure a separate build directory from the repository root. Replace the example paths with your own.

```bash
cmake -S core -B build -DPROVIDER_PATH="$PWD/../core_extensions/provider"
```
