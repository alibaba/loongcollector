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

# Restore only generated files from the Docker test build.
set -euo pipefail
build=$1
out=$2
manifest="$build/proto-outputs.txt"
test -s "$manifest"
# make clean removes core/build, but the files copied into the source tree survive.
restored="$out/.proto-restored.txt"
if [[ -L $out || -L $restored || -d $restored ]]; then
    echo "Invalid protobuf restore location: $restored" >&2
    exit 1
fi
previous="$restored"
if [[ ! -e $previous ]]; then
    previous="$build/proto-restored.txt" # Migrate an existing build if still available.
fi
valid_path() {
    local file="$1" dir
    [[ $file =~ ^([A-Za-z0-9_-]+/)+[A-Za-z0-9_.-]+\.pb\.(cc|h)$ ]] || return 1
    dir="$out/$file"
    while [[ $dir != "$out" ]]; do
        [[ ! -L $dir ]] || return 1
        dir=${dir%/*}
    done
}
while IFS= read -r file; do
    if ! valid_path "$file" || [[ ! -f "$build/proto-stage/$file" || -L "$build/proto-stage/$file" ]]; then
        echo "Invalid protobuf output: $file" >&2
        exit 1
    fi
done <"$manifest"

mkdir -p "$out"
tmp=$(mktemp "$out/.proto-restored.XXXXXX")
trap 'rm -f "$tmp"' EXIT
while IFS= read -r file; do
    src="$build/proto-stage/$file"
    dest="$out/$file"
    if ! cmp -s "$src" "$dest"; then
        mkdir -p "$(dirname "$dest")"
        cp "$src" "$dest"
    fi
    printf '%s %s\n' "$file" "$(cksum <"$src")" >>"$tmp"
done <"$manifest"

# Only retire previously copied files that have not been edited on the host.
if [[ -f $previous && ! -L $previous ]]; then
    while read -r file checksum; do
        if valid_path "$file" && [[ -f "$out/$file" ]] && ! grep -Fxq -- "$file" "$manifest" &&
           [[ $(cksum <"$out/$file") == "$checksum" ]]; then
            rm -- "$out/$file"
        fi
    done <"$previous"
fi
mv "$tmp" "$restored"
