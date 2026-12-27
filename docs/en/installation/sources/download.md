# Downloads

## Stable releases

On [GitHub Releases](https://github.com/alibaba/loongcollector/releases/latest), choose a version and [target platform](../os.md). Linux packages use `loongcollector-<version>.linux-<arch>.tar.gz` and Windows packages use `loongcollector-<version>.windows-amd64.zip`. Release tags have a leading `v`. File names omit the `v`.

Download the matching `.sha256` file. On Linux, run `sha256sum -c <checksum-file>` in the directory containing both files. On Windows, compare the digest using `Get-FileHash -Algorithm SHA256` in PowerShell. Download the files again if verification fails. For an OSS mirror, get the URL from the same release's notes and follow the same verification steps.

See [Quick start](../quick-start.md) for complete Linux download, verification, and startup commands. To upgrade, follow the [upgrade checklist](../loongcollector-dir.md#upgrade-checklist). Stop the old instance and back up its configuration, data, and checkpoints. Deploy the executable and all libraries from the same release package into a new directory, including the adapter, Go plugin library, and corresponding eBPF components. This prevents loading leftover shared libraries from the old installation.

## Container images and `latest`

* [GHCR](https://github.com/alibaba/loongcollector/pkgs/container/loongcollector) provides version tags such as `ghcr.io/alibaba/loongcollector:3.4.4`. The `latest` tag moves with each release.
* For Alibaba Cloud, use an explicit version such as `sls-opensource-registry.cn-shanghai.cr.aliyuncs.com/loongcollector-community-edition/loongcollector:3.4.4`. Avoid relying on `latest`.

For production, pin a version or image digest. Before pulling, verify that the release includes an image for the target platform.

## Development builds

Clone the development branch from the public repository and initialize the submodules required for the build.

```bash
git clone https://github.com/alibaba/loongcollector.git
cd loongcollector
git submodule update --init --recursive
```

`main` includes unreleased changes. To reproduce a release, check out its tag with a command such as `git checkout v3.4.4` before updating the submodules. Then see [Build](build.md).

We welcome more developers to help with testing and development. Your contributions will make LoongCollector even better.
