# 环境说明

[English version](README.en.md)

本目录提供 LoongCollector 的开发容器配置。你可以在宿主机编辑代码，在与项目构建环境相同的容器内编译和测试。镜像版本见 [Dockerfile](Dockerfile)。如果当前编辑器的远程服务无法在该镜像中运行，请参阅[开发环境](../docs/cn/developer-guide/development-environment.md)，用独立容器执行构建命令。

1. 在有 Docker 和 Bash 的受信任开发机上打开仓库。先检查 [devcontainer.json](devcontainer.json)。默认配置启用特权模式、挂载宿主机的 `/` 和 `/sys`，并为容器内的 Docker 使用独立数据卷。请勿在共享生产机上运行。
2. 确认宿主机存在 `$HOME/.ssh/id_rsa.pub`。[初始化脚本](gen_env.sh) 会在本目录生成 `.env`，并将公钥复制为 `authorized_keys`。不要复制私钥，也不要提交生成的文件。
3. 在 VS Code 中执行 `Dev Containers: Reopen in Container`。容器创建时启动 SSH 服务，启动容器时运行 [start-dind.sh](start-dind.sh)。在容器终端执行 `go version`、`cmake --version` 和 `docker info` 检查环境。

默认不发布 SSH 端口。如需从宿主机连接，请在 `runArgs` 数组中追加 `"-p", "127.0.0.1:2322:22"`，重新创建容器，然后使用对应私钥执行 `ssh -p 2322 "$USER"@127.0.0.1`。如果重启容器后无法连接，请在容器终端检查 `sshd` 是否在运行。
