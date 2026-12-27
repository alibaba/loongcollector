# Development environment

For a first full build, see [Build from source](../installation/sources/build.md). During development, keep the CMake cache and compiled object files in a build container to rebuild only the affected components.

## Process architecture

On Linux, the main `loongcollector` executable communicates with the Go plugin library `libGoPluginBase.so` through `libGoPluginAdapter.so`. The adapter stores callbacks registered by C++. The plugin library runs Go inputs, processors, aggregators, and outputs. After an interface change, rebuild the executable and both libraries against the same interface version. Include the other shared libraries enabled by your build at runtime.

![Calls between the C++ executable, adapter, and Go plugin library](https://sls-opensource.oss-us-west-1.aliyuncs.com/ilogtail/ilogtail-adapter-cgo.png)

## Directory layout <a name="iKc61"></a>

```text
.
├── core                  # C++ core
│   ├── CMakeLists.txt    # CMake entry point
│   ├── go_pipeline       # Go plugin adapter
│   └── logtail.cpp       # Linux executable entry point
├── pkg                   # Go models, interfaces, and shared libraries with a separate go.mod
├── plugin_main           # Go shared library entry point
├── pluginmanager         # Go plugin loading and scheduling
├── plugins               # Go plugin implementations
├── go.mod                # Root module and dependencies
├── docker                # Build and runtime image definitions
├── scripts               # Build and test scripts
└── Makefile              # Build targets
```

## Development image

Follow [Downloads](../installation/sources/download.md) to obtain the repository and its submodules. Start each sequence below at the repository root. Check Docker on your host and read the build image from the current branch's [Dockerfile_build](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_build) to avoid mixing dependency versions across branches.

```bash
docker version
image=$(awk '$1 == "FROM" && /loongcollector-build-linux/ {print $2; exit}' docker/Dockerfile_build)
test -n "$image" && docker pull "$image"
```

The image provides the compiler and [build dependencies](../installation/sources/dependencies.md). Linux dependencies live under `/opt/logtail/deps` by default. Use the repository's development container configuration or [start a build container directly](#VsYKL).

## Set up VS Code

### 1. Install the extension <a name="zpMpx"></a>

Install [VS Code Dev Containers](https://code.visualstudio.com/docs/devcontainers/containers) and verify that VS Code can connect to Docker. Use a dedicated, trusted development host.

### 2. Configure the development container <a name="S3QyX"></a>

The repository includes [`.devcontainer/devcontainer.json`](https://github.com/alibaba/loongcollector/blob/main/.devcontainer/devcontainer.json) and its Dockerfile. Review the following settings before use.

- `initializeCommand` runs `.devcontainer/gen_env.sh` on the host. The script requires `$HOME/.ssh/id_rsa.pub` and copies this public key into the build context. Never put private keys in the repository or image.
- By default, the container runs in privileged mode, starts Docker and SSH services, and mounts `/` and `/sys` from the host. If you only need to compile, use the single directory mount described below.
- The container OS must meet the editor server's runtime requirements. If remote extensions fail to start, edit files on the host and run builds in a separate container.

### 3. Open the repository in the container <a name="Rsqu1"></a>

Open the repository root in VS Code and run `Dev Containers: Reopen in Container`. In the container terminal, check your working directory, Go toolchain, and CMake. See `go.mod` for the minimum Go version and `core/CMakeLists.txt` for the minimum CMake version.

```bash
pwd
go version
cmake --version
git submodule status --recursive
```

### 4. Build in the container <a name="wEf4T"></a>

Run these commands in a Linux build environment with initialized submodules. Start with limited parallelism and adjust according to available memory. Use a dedicated development copy because the build writes to the worktree and dependency directories.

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

- For changes only to existing C++ sources, rerun `cmake --build`. After adding or removing source files or changing build options, rerun the configuration command first. To build [unit tests](test/unit-test.md), set `-DBUILD_LOGTAIL_UT=ON`.
- Follow [Building Go plugins locally](../installation/sources/build.md#building-go-plugins-locally) to build the shared library and check the generated imports. If only Go plugins have changed, repeat that step alone. After an adapter interface change, rebuild the C++ code and run `./scripts/upgrade_adapter_lib.sh` first. The script replaces `pkg/logtail/libGoPluginAdapter.so` in the worktree. Review the diff before committing.
- Top-level targets such as `make core` and `make all` clean the build directory. Use the commands above directly to retain incremental build results.

### 5. Locate the build artifacts <a name="X0fef"></a>

#### Main artifact paths relative to the repository root

| Artifact | Path |
| --- | --- |
| Main executable | `core/build/loongcollector` |
| Adapter library | `core/build/go_pipeline/libGoPluginAdapter.so` |
| Go plugin library | `output/libGoPluginBase.so` |
| eBPF driver | `core/build/ebpf/driver/libeBPFDriver.so` |
| Profiling library | `core/build/_thirdparty/coolbpf/src/profiler/release/libprofiler.so` |

#### Assemble the runnable `output/` directory

The commands below assume the Linux build options above. The paths for `libcoolbpf` and `libagentsight` come from the [build script](https://github.com/alibaba/loongcollector/blob/main/scripts/gen_build_scripts.sh). Run these commands in the same container where you just built the project. Make sure `output/libGoPluginBase.so` comes from this build. Adjust the paths if you customized the dependency installation directory. The `--version` flag checks only the executable. Use the test configuration below to verify Go plugin loading.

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

## Build directly with the image <a name="VsYKL"></a>

### 1. Go to the repository root

On the host, open a dedicated copy of the repository. Run the commands under [Development image](#development-image) and use the `image` variable in the same terminal. Update submodules on the host before starting the container so you can leave Git credentials off the mount.

### 2. Create a build container and mount the source directory

```bash
build_id=$(docker run -d --user 0 \
  -e PERL=/usr/bin/perl -e OPENSSL_NO_VENDOR=0 \
  -e PERL5LIB=/usr/share/perl5:/usr/lib64/perl5/vendor_perl:/usr/share/perl5/vendor_perl:/usr/lib64/perl5 \
  -v "$PWD:/src" -w /src \
  --entrypoint /bin/bash "${image:?Set image first}" -c 'exec sleep infinity') &&
  printf 'Build container: %s\n' "${build_id:?}"
```

Stop if container creation fails. Keep the printed container ID. Run subsequent Docker commands in the same terminal. The example follows `Dockerfile_build` for the container user and Perl environment. The root user in the container can write to the mounted source directory, and generated files may belong to root. Mount only a dedicated, trusted checkout.

### 3. Enter the container

```bash
docker exec -it "${build_id:?}" bash
```

### 4. Compile inside the container

Follow [Build inside the container](#wEf4T) and [Locate the build artifacts](#X0fef). You can reconnect to the same container after leaving the shell. When you no longer need its caches, run `docker rm -f "${build_id:?}"` on the host to remove this test container.

## Use the build artifacts

### 1. Override the official image's startup command

On the host, create a temporary debugging container with a runtime image compatible with the version and architecture of your artifacts. This example uses the 3.4.4 runtime. Use the same terminal throughout. Stop and troubleshoot if any step fails. You do not need to mount the host root directory or replace a running instance.

```bash
debug_id=$(docker run -d --entrypoint /usr/bin/sleep \
  ghcr.io/alibaba/loongcollector:3.4.4 infinity) &&
  printf 'Debug container: %s\n' "${debug_id:?}"
```

### 2. Copy the executable and shared libraries into the container

The commands below check all expected artifacts, copy them, and verify that the checksums match on the host and in the container. Install `sha256sum` on the Linux host.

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

Save the YAML from [Quick start](../installation/quick-start.md) as `quickstart.yaml` in the repository root on the host. The commands below copy it into the container and start the collector there.

```bash
(
  set -eu
  test -s quickstart.yaml
  docker cp quickstart.yaml "${debug_id:?}:/usr/local/loongcollector/conf/continuous_pipeline_config/local/"
  docker exec -d "${debug_id:?}" sh -c 'exec ./loongcollector >stdout.log 2>stderr.log'
)
```

After a few seconds, use the same terminal to append a log entry to the file inside the container. Allow time for collection, then look for `"message":"hello-from-debug"` in the output. If the result is missing, inspect `stderr.log`, `log/loongcollector.LOG`, and `log/go_plugin.LOG` inside the container.

```bash
docker exec "${debug_id:?}" sh -c 'echo hello-from-debug >> /usr/local/loongcollector/simple.log'
```

```bash
docker exec "${debug_id:?}" grep -F -m 1 '"message":"hello-from-debug"' stdout.log
```

Copy out any logs you want to keep. Then run `docker rm -f "${debug_id:?}"` to remove the debugging container created for this example.

## Troubleshooting

### 1. Build errors after updating the source

For missing headers, check the image tag in your current checkout, `/opt/logtail/deps`, and `DEPS_ROOT` in the build cache. If the image changed, pull it again and recreate the container. In VS Code, run `Dev Containers: Rebuild Container`. After changing architecture or compiler, configure CMake in a fresh build directory.

### 2. C++ compilation fails after a source update

If CMake reports missing subdirectories or a missing `CMakeLists.txt` under `core/_thirdparty`, run these commands at the repository root on the host and configure CMake again.

```bash
git submodule update --init --recursive
git submodule status --recursive
```
