# Development environment

[Chinese version](README.md)

This directory contains the LoongCollector development container configuration. Edit code on the host and build and test it in the project's build environment. See the [Dockerfile](Dockerfile) for the image version. If your editor's remote service cannot run in this image, follow [Development environment](../docs/en/developer-guide/development-environment.md) to build in a separate container.

1. Open the repository on a trusted development machine with Docker and Bash. Inspect [devcontainer.json](devcontainer.json) first. The default configuration enables privileged mode, mounts `/` and `/sys` from the host, and uses a separate data volume for Docker inside the container. Do not run it on a shared production machine.
2. Make sure `$HOME/.ssh/id_rsa.pub` exists on the host. The [initialization script](gen_env.sh) generates `.env` in this directory and copies the public key to `authorized_keys`. Do not copy the private key or commit the generated files.
3. In VS Code, run `Dev Containers: Reopen in Container`. The SSH service starts when the container is created and [start-dind.sh](start-dind.sh) runs when the container starts. In the container terminal, run `go version`, `cmake --version`, and `docker info` to verify the environment.

The container does not publish the SSH port by default. To connect from the host, append `"-p", "127.0.0.1:2322:22"` to the `runArgs` array, recreate the container, then run `ssh -p 2322 "$USER"@127.0.0.1` with the corresponding private key. If the connection fails after a restart, use the container terminal to check that `sshd` is running.
