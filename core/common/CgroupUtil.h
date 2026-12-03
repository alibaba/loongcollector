/*
 * Copyright 2024 iLogtail Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

#pragma once

#include <cstdint>

#include <optional>
#include <string>

namespace logtail {

inline constexpr char kDefaultCgroupRoot[] = "/sys/fs/cgroup";

struct CgroupLimits {
    std::optional<float> cpuCores;
    std::optional<int64_t> memoryMiB;
};

// At the default root, resolve process membership and collect limits up to each visible mount root.
// A custom root selects the configured cgroup directory directly.
CgroupLimits ReadCgroupLimits(const std::string& root, const std::string& procSelfDir = "/proc/self");

} // namespace logtail
