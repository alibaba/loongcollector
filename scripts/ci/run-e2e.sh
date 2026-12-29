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

# Each suite gets the same fresh test process and timeout as scripts/e2e.sh.
# The Docker daemon is private to one ARC pod. Run suites serially inside it.
set -euo pipefail
: "${E2E_CASES:?no test cases}"
: "${E2E_TEST_BINARY:?missing E2E test binary}"
: "${GITHUB_STEP_SUMMARY:?missing step summary}"

read -r -a cases <<< "$E2E_CASES"
(( ${#cases[@]} > 0 ))
printf '| Suite | Result | Seconds |\n|---|---|---:|\n' >> "$GITHUB_STEP_SUMMARY"
status=0
for suite in "${cases[@]}"; do
    [[ "$suite" =~ ^[[:alnum:]_][[:alnum:]_.-]*$ && -d "test/e2e/test_cases/$suite" ]]
    echo "::group::E2E $suite"
    start=$SECONDS
    if TEST_CASE="$suite" ./scripts/e2e.sh e2e; then
        result=PASS
    else
        result=FAIL
        status=1
    fi
    echo "::endgroup::"
    printf '| %s | %s | %s |\n' "$suite" "$result" "$((SECONDS - start))" >> "$GITHUB_STEP_SUMMARY"
    if [[ "$result" == FAIL ]]; then echo "::error::E2E $suite failed"; fi
done
exit "$status"
