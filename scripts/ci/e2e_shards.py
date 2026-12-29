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

"""Balance the full Docker Compose suite across ephemeral runners."""
import json
import re
import sys
from pathlib import Path

# Approximate seconds with the shared Go build removed. New directories are
# always included. These weights affect order only, never test selection.
SECONDS = {
    "flusher_kafka_native_dynamic_topic": 530,
    "input_docker_stdout": 330,
    "input_internal_metrics_prometheus": 210,
    "flusher_kafka_native_3.x.x": 155,
    "flusher_kafka_native_kerberos": 150,
    "flusher_kafka_native_tls": 130,
    "flusher_kafka_native_sasl_plain": 125,
    "processor_v2": 110,
    "input_prometheus": 100,
    "input_canal": 90,
    "input_canal_binfile_mode": 80,
    "input_container_stdio": 90,
    "input_docker_static_file": 80,
    "reader_log_rotate": 85,
    "reader_flush_timeout": 80,
}


def shards(root, count=8):
    names = [p.name for p in root.iterdir() if p.is_dir() and not p.is_symlink()]
    if not names or count < 1:
        raise ValueError("Empty E2E matrix")
    for name in names:
        if not re.fullmatch(r"[A-Za-z0-9_][A-Za-z0-9_.-]*", name):
            raise ValueError(f"Invalid test directory {name!r}")
    loads = [0] * min(count, len(names))
    groups = [[] for _ in loads]
    for name in sorted(names, key=lambda n: (-SECONDS.get(n, 50), n)):
        index = loads.index(min(loads))
        groups[index].append(name)
        loads[index] += SECONDS.get(name, 50)
    if sorted(n for g in groups for n in g) != sorted(names):
        raise ValueError("The matrix must contain each test directory exactly once")
    print(f"{len(names)} suites on {len(groups)} runners", file=sys.stderr)
    return [{"shard": i, "cases": " ".join(g)} for i, g in enumerate(groups, 1)]


if __name__ == "__main__":
    print(json.dumps(shards(Path("test/e2e/test_cases")), separators=(",", ":")))
