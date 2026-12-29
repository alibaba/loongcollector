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

set -euo pipefail
: "${RUNNER_TEMP:?missing runner temp directory}"

# Compare the exact file list as well as the hashes. A partial SHA256SUMS
# containing only one complete line would otherwise pass sha256sum -c.
(
    cd "$RUNNER_TEMP/e2e-tools"
    sha256sum docker-compose e2e.test | cmp - SHA256SUMS
)
(
    cd "$RUNNER_TEMP/e2e-image"
    sha256sum image.tar | cmp - SHA256SUMS
)
