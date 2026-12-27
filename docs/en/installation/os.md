# Supported operating systems

The table lists the prebuilt packages in [community release v3.4.4](https://github.com/alibaba/loongcollector/releases/tag/v3.4.4). For other versions, check the release assets and choose the package that matches the target operating system and processor architecture.

| Operating system | Processor architecture | Package suffix |
| --- | --- | --- |
| Linux | x86-64 (`x86_64`) | `.linux-amd64.tar.gz` |
| Linux | ARM64 (`aarch64`) | `.linux-arm64.tar.gz` |
| Windows | x86-64 (`AMD64`) | `.windows-amd64.zip` |

On Linux, run `uname -m` to identify the architecture. Check shared library dependencies and directory permissions before startup. Even with a matching architecture, kernel features, runtime libraries and plugin dependencies can affect compatibility.

* Collecting container logs on Linux requires access to the relevant container runtime and log directories. eBPF plugins also require kernel support, probe libraries and appropriate permissions.
* Only Windows builds register the [Windows Event Log](../plugins/input/extended/service-wineventlog.md) and [ETW](../plugins/input/extended/service-etw.md) inputs.
* See [plugins.yml](https://github.com/alibaba/loongcollector/blob/main/plugins.yml) for Go plugins by platform and [PluginRegistry.cpp](https://github.com/alibaba/loongcollector/blob/main/core/collection_pipeline/plugin/PluginRegistry.cpp) for native plugin registration conditions.

After verifying the Linux package, run `ldd ./loongcollector` in the extracted directory. For example, the v3.4.4 ARM64 binary needs `libsasl2.so.3`, while `libsasl2-2` on Ubuntu 24.04 supplies `.so.2`. Install a compatible package that provides the required version or use the [official image](start-with-container.md) with the runtime libraries included. Do not rename or symlink a library from another major version to `.so.3`.

To run on the host with Docker installed, copy a compatible library from the official image for the same version and architecture. This Linux ARM64 example sets the search path for processes started from the current shell and leaves system libraries unchanged.

```bash
IMAGE=ghcr.io/alibaba/loongcollector:3.4.4
docker pull "$IMAGE"
mkdir -p "$PWD/runtime-libs"
cid=$(docker create "$IMAGE")
docker cp -L "$cid:/usr/lib/aarch64-linux-gnu/libsasl2.so.3" "$PWD/runtime-libs/libsasl2.so.3"
docker rm "$cid"
export LD_LIBRARY_PATH="$PWD/runtime-libs${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
ldd ./loongcollector
```

Start the collector only after all dependencies resolve. A systemd service does not automatically inherit variables from your login shell. Set `Environment=LD_LIBRARY_PATH=/usr/local/loongcollector/runtime-libs` in the `[Service]` section of the unit file, using the actual library directory. For Kerberos or SASL authentication, also install the required authentication modules. See [Dockerfile_release](https://github.com/alibaba/loongcollector/blob/main/docker/Dockerfile_release).
