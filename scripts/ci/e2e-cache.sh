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
: "${RUNNER_TEMP:?}" "${GITHUB_OUTPUT:?}"

# Optional cluster-local copy. GitHub artifacts remain the source of truth if
# the service is absent, an entry expired or a digest doesn't match.
transfer() {
    curl -q --fail --silent --show-error --noproxy '*' --connect-timeout 2 --max-time 15 "$@"
}

publish() {
    local key=$1 file=$2 hash
    hash=$(sha256sum "$file")
    hash=${hash%% *}
    if transfer --upload-file "$file" "http://lc-e2e-cache:8081/$hash" -o /dev/null; then
        echo "$key=$hash" >> "$GITHUB_OUTPUT"
    else
        echo "Cache unavailable for $key. Use the GitHub artifact."
    fi
}

fetch() {
    local folder=$1 file=$2 hash=$3
    [[ $hash =~ ^[0-9a-f]{64}$ ]] || return 1
    transfer -o "$stage/$folder/$file" "http://lc-e2e-cache:8080/$hash" || return 1
    printf '%s  %s\n' "$hash" "$file" >> "$stage/$folder/SHA256SUMS"
}

case "${1:-}" in
    publish-tools)
        publish compose "$RUNNER_TEMP/e2e-tools/docker-compose"
        publish test "$RUNNER_TEMP/e2e-tools/e2e.test"
        ;;
    publish-image)
        publish image image.tar
        ;;
    restore)
        stage=$(mktemp -d "$RUNNER_TEMP/cache.XXXXXXXX")
        trap 'rm -rf -- "$stage"' EXIT
        mkdir "$stage/e2e-tools" "$stage/e2e-image"
        # Only accept fixed filenames and hashes supplied by the producer jobs.
        if fetch e2e-image image.tar "${IMAGE_HASH:-}" &&
           fetch e2e-tools docker-compose "${COMPOSE_HASH:-}" &&
           fetch e2e-tools e2e.test "${TEST_HASH:-}" &&
           RUNNER_TEMP="$stage" bash scripts/ci/verify-e2e-artifacts.sh; then
            mv "$stage/e2e-image" "$stage/e2e-tools" "$RUNNER_TEMP/"
            echo 'hit=true' >> "$GITHUB_OUTPUT"
            echo 'Verified the cached image and test tools'
        else
            echo 'Cache miss. Download the GitHub artifacts.'
        fi
        ;;
    *) exit 2 ;;
esac
