#!/usr/bin/env bash

# Copyright 2021 iLogtail Authors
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

# There are 3 kinds of test, which are e2e, core and performance.
TYPE=$1
TEST_SCOPE=$2
AGENT=$3

ROOT_DIR=$(cd $(dirname "${BASH_SOURCE[0]}") && cd .. && pwd)
TESTDIR=$ROOT_DIR/test

cd "$TESTDIR"
if [ "$TEST_SCOPE" = "performance" ]; then
  if [ -n "$AGENT" ]; then
    export AGENT="$AGENT"
    if [ "$TYPE" = "benchmark" ]; then
      go test -v -timeout 30m -run ^TestE2EOnDockerComposePerformance$ github.com/alibaba/ilogtail/test/$TYPE/local
    else
      go test -v -timeout 30m -run ^TestE2EOnDockerComposePerformance$ github.com/alibaba/ilogtail/test/$TYPE
    fi
  else
    if [ "$TYPE" = "benchmark" ]; then
      go test -v -timeout 30m -run ^TestE2EOnDockerComposePerformance$ github.com/alibaba/ilogtail/test/$TYPE/local
    else
      go test -v -timeout 30m -run ^TestE2EOnDockerComposePerformance$ github.com/alibaba/ilogtail/test/$TYPE
    fi
  fi
elif [[ "$TYPE" == e2e && -n "${E2E_TEST_BINARY:-}" ]]; then
  # Match the working directory, test selector and per-process timeout used by go test.
  cd "$TESTDIR/e2e" || exit 1
  "$E2E_TEST_BINARY" -test.v -test.timeout=30m -test.run '^TestE2EOnDockerCompose$'
else
  go test -v -timeout 30m -run ^TestE2EOnDockerCompose$ github.com/alibaba/ilogtail/test/$TYPE
fi

if [ $? = 0 ]; then
  echo "========================================="
  echo "All testing cases are passed"
  echo "========================================="
else
  exit 1
fi
