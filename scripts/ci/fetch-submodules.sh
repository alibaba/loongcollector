#!/usr/bin/env bash
# Copyright 2026 iLogtail Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# CI checks out an empty submodule tree. Fetch only the two gitlinks in HEAD.
set -euo pipefail
export GIT_TERMINAL_PROMPT=0

fetch_module() (
    local path=$1 url=$2 rev
    rev=$(git rev-parse "HEAD:$path")
    [[ "$rev" =~ ^[0-9a-f]{40}$ ]]
    [[ "$(git ls-tree HEAD -- "$path" | cut -d' ' -f1)" == 160000 ]]
    # Do not follow a symlink, replace a developer checkout or fetch a moving branch.
    [[ ! -L "$path" ]]
    mkdir -p "$path"
    if [[ ! -e "$path/.git" ]]; then
        git -C "$path" init -q
    fi
    if ! git -C "$path" cat-file -e "$rev^{commit}" 2>/dev/null; then
        for attempt in 1 2 3; do
            if git -C "$path" -c http.lowSpeedLimit=1024 -c http.lowSpeedTime=30 \
                fetch --quiet --depth=1 --no-tags "$url" "$rev"; then
                break
            fi
            if [[ "$attempt" == 3 ]]; then exit 1; fi
            sleep "$((attempt * 2))"
        done
    fi
    git -C "$path" checkout -q --detach "$rev"
    [[ "$(git -C "$path" rev-parse HEAD)" == "$rev" ]]
    git -C "$path" diff --quiet HEAD --
    echo "$path at $rev"
)

fetch_module core/_thirdparty/coolbpf https://github.com/aliyun/coolbpf.git &
coolbpf_pid=$!
fetch_module core/_thirdparty/DCGM https://github.com/NVIDIA/DCGM.git &
dcgm_pid=$!
status=0
wait "$coolbpf_pid" || status=1
wait "$dcgm_pid" || status=1
exit "$status"
