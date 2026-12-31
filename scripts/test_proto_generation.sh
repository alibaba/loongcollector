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

# Run in loongcollector-build-linux. Never change the actual generated tree.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/source with spaces/core"
cd "$tmp/source with spaces/core"
cp "$root/core/compile_proto.cmake" .
cat >CMakeLists.txt <<'CMAKE'
cmake_minimum_required(VERSION 3.22)
project(proto_regression NONE)
include(compile_proto.cmake)
set(out "${CMAKE_CURRENT_SOURCE_DIR}/protobuf/shared")
compile_proto("${CMAKE_CURRENT_SOURCE_DIR}" "${out}" "item.proto;other.proto")
compile_proto("${CMAKE_CURRENT_SOURCE_DIR}" "${out}" "service.proto" GRPC)
finish_proto_generation()
file(GLOB collected "${out}/*.cc")
exclude_stale_proto_sources(collected)
file(WRITE "${CMAKE_CURRENT_BINARY_DIR}/sources.txt" "${collected}")
CMAKE
echo 'syntax="proto3"; message Item { string id = 1; }' >item.proto
echo 'syntax="proto3"; message Other {}' >other.proto
echo 'syntax="proto3"; import "item.proto"; service S { rpc Get(Item) returns (Item); }' >service.proto
configure() {
    cmake -S . -B build -Dprotobuf_BIN="$bin/protoc" -DDEPS_BINARY_ROOT="$bin" "$@"
}
snapshot() {
    stat -c '%n %y' "$@"
    sha256sum "$@"
}
bin=${DEPS_BINARY_ROOT:-/opt/logtail/deps/bin}
out=protobuf/shared
configure
[[ $(wc -l <build/proto-outputs.txt) -eq 8 ]]
# The host copies generated files back out of the Docker test build.
restore() { bash "$root/scripts/copy_proto_outputs.sh" build restored; }
mkdir -p restored/shared
echo 'local source' >restored/shared/item.proto
restore
snapshot restored/shared/*.pb.* >copied
restore
snapshot restored/shared/*.pb.* | diff -u copied -
grep -qx 'local source' restored/shared/item.proto
cp build/proto-outputs.txt manifest.old
echo '../invalid.pb.cc' >>build/proto-outputs.txt
if restore 2>/dev/null; then exit 1; fi
mv manifest.old build/proto-outputs.txt
mv restored/shared restored/target
ln -s target restored/shared
if restore 2>/dev/null; then exit 1; fi
rm restored/shared
mv restored/target restored/shared
ln -s restored linked-output
if bash "$root/scripts/copy_proto_outputs.sh" build linked-output 2>/dev/null; then exit 1; fi
snapshot "$out"/* >original
configure
snapshot "$out"/* | diff -u original -
cp item.proto item.old
snapshot "$out"/{other,service}.* >unrelated
sed -i 's/string id/uint32 id/' item.proto
cmake --build build
grep -q 'uint32_t id(' "$out/item.pb.h"
restore
cmp "$out/item.pb.h" restored/shared/item.pb.h
grep -qx 'local source' restored/shared/item.proto
snapshot "$out"/{other,service}.* | diff -u unrelated -
cp item.old item.proto
configure
rm "$out/other.pb.cc"
cmake --build build
test -s "$out/other.pb.cc"
snapshot "$out"/* >before_failure
# The first group is valid, but its renamed message breaks the gRPC import.
sed -i 's/message Item/message RenamedItem/' item.proto
if configure >failure.log 2>&1; then exit 1; fi
cp item.old item.proto
snapshot "$out"/* | diff -u before_failure -
sed -i 's/string id/bytes id/' item.proto
if configure -DDEPS_BINARY_ROOT="$PWD/missing" >failure.log 2>&1; then exit 1; fi
snapshot "$out"/* | diff -u before_failure -
if restore 2>/dev/null; then exit 1; fi
cp item.old item.proto
configure
restore
echo 'local edit' >>restored/shared/other.pb.h
touch "$out/unmanaged.pb.h"
sed -i 's/;other.proto//' CMakeLists.txt
rm other.proto
configure
[[ ! -e "$out/other.pb.h" && ! -e "$out/other.pb.cc" && -f "$out/unmanaged.pb.h" ]]
test -s "$out/service.grpc.pb.h"
restore
[[ ! -e restored/shared/other.pb.cc ]]
grep -Fxq 'local edit' restored/shared/other.pb.h
grep -Fxq 'local source' restored/shared/item.proto
# Reuse the same message name across a real make clean and a schema rename.
# Keep both a locally edited header and an unmanaged C++ file on the host.
echo 'local edit' >>restored/shared/item.pb.h
echo 'handwritten' >restored/shared/manual.cc
touch "$out/manual.cc"
echo 'module example.invalid/clean' >../go.mod
env -i PATH="$PATH" HOME="$tmp" GOPROXY=off make -C .. -f "$root/Makefile" clean
[[ ! -e build && -f restored/shared/item.pb.cc ]]
mv item.proto renamed.proto
sed -i 's/item[.]proto/renamed.proto/g' CMakeLists.txt service.proto
configure
# Simulate an old source left in a bind mount after its build tree was deleted.
test -f "$out/item.pb.cc"
if grep -Fq '/item.pb.cc' build/sources.txt; then exit 1; fi
for src in renamed.pb.cc service.grpc.pb.cc manual.cc; do
    grep -Fq "/$src" build/sources.txt
done
restore
[[ ! -e restored/shared/item.pb.cc && -s restored/shared/renamed.pb.cc ]]
grep -Fxq 'local edit' restored/shared/item.pb.h
grep -Fxq 'local source' restored/shared/item.proto
grep -Fxq 'handwritten' restored/shared/manual.cc
echo 'Protobuf generation regression checks passed'
