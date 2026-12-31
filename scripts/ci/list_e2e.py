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

"""Emit one GitHub Actions matrix entry per Docker Compose test directory."""
import json
import re
from pathlib import Path

# Submit the longest suites first, so they can start while short jobs queue.
# This list is only a scheduling hint. It never selects or excludes a suite.
LONG_SUITES = (
    "flusher_kafka_native_dynamic_topic",
    "input_docker_stdout",
    "flusher_kafka_native_kerberos",
    "input_mssql",
    "input_internal_metrics_prometheus",
    "flusher_kafka_native_3.x.x",
)


def discover(root):
    names = []
    for path in root.iterdir():
        if not path.is_dir():
            continue
        if path.is_symlink() or not re.fullmatch(r"[A-Za-z0-9_][A-Za-z0-9_.-]*", path.name):
            raise ValueError(f"Invalid test directory {path.name!r}")
        names.append(path.name)
    if not names:
        raise ValueError("Empty E2E matrix")
    priority = {name: index for index, name in enumerate(LONG_SUITES)}
    return sorted(names, key=lambda name: (priority.get(name, len(priority)), name))


if __name__ == "__main__":
    print(json.dumps(discover(Path("test/e2e/test_cases")), separators=(",", ":")))
