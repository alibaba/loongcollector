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

#include "common/CgroupUtil.h"

#if defined(__linux__)

#include <algorithm>
#include <filesystem>
#include <fstream>
#include <map>
#include <sstream>
#include <vector>

#include "common/FileSystemUtil.h"
#include "common/StringTools.h"

namespace logtail {
namespace {

namespace fs = std::filesystem;

bool ReadTrimmedCgroupFile(const std::string& path, std::string& content) {
    if (ReadFileContent(path, content, kDefaultMaxFileSize) != FileReadResult::kOK) {
        return false;
    }
    content = TrimSpace(content);
    return !content.empty();
}

std::optional<float> CoresFromQuotaPeriod(int64_t quota, int64_t period) {
    if (quota <= 0 || period <= 0) {
        return std::nullopt;
    }
    return static_cast<float>(static_cast<double>(quota) / period);
}

std::optional<int64_t> ParseMemBytes(const std::string& content) {
    int64_t bytes = 0;
    // Unlimited sentinels: v1 PAGE_COUNTER_MAX (9223372036854771712) and old-kernel LONG_MAX.
    if (!StringTo(content, bytes) || bytes <= 0 || bytes >= (int64_t(1) << 62)) {
        return std::nullopt;
    }
    return bytes;
}

// v2 cpu.max content: "<quota> <period>", where quota may be "max" (unlimited).
std::optional<float> ParseCpuMax(const std::string& content) {
    std::vector<StringView> tokens;
    for (const auto& token : StringViewSplitter(content, " ", true)) {
        tokens.push_back(token);
    }
    if (tokens.size() != 2 || tokens[0] == StringView("max")) {
        return std::nullopt;
    }
    int64_t quota = 0;
    int64_t period = 0;
    if (!StringTo(tokens[0], quota) || !StringTo(tokens[1], period)) {
        return std::nullopt;
    }
    return CoresFromQuotaPeriod(quota, period);
}

std::optional<float> ReadV1CpuLimit(const fs::path& dir, const std::string& quotaContent) {
    std::string periodContent;
    int64_t quota = 0;
    int64_t period = 0;
    if (!StringTo(quotaContent, quota) || !ReadTrimmedCgroupFile(dir / "cpu.cfs_period_us", periodContent)
        || !StringTo(periodContent, period)) {
        return std::nullopt;
    }
    return CoresFromQuotaPeriod(quota, period);
}

std::optional<int64_t> ToMiB(std::optional<int64_t> bytes) {
    constexpr int64_t kMiB = 1024 * 1024;
    if (bytes && *bytes >= kMiB) {
        return *bytes / kMiB;
    }
    return std::nullopt;
}

CgroupLimits ReadConfiguredDirectory(const fs::path& root) {
    CgroupLimits limits;
    std::string content;
    if (ReadTrimmedCgroupFile(root / "cpu.max", content)) {
        limits.cpuCores = ParseCpuMax(content);
    } else {
        for (const auto* name : {"cpu", "cpu,cpuacct"}) {
            const auto dir = root / name;
            if (ReadTrimmedCgroupFile(dir / "cpu.cfs_quota_us", content)) {
                limits.cpuCores = ReadV1CpuLimit(dir, content);
                break;
            }
        }
    }
    if (ReadTrimmedCgroupFile(root / "memory.max", content)
        || ReadTrimmedCgroupFile(root / "memory" / "memory.limit_in_bytes", content)) {
        limits.memoryMiB = ToMiB(ParseMemBytes(content));
    }
    return limits;
}

std::map<std::string, fs::path> ReadMemberships(const fs::path& file) {
    std::map<std::string, fs::path> members;
    std::ifstream in(file);
    std::string line;
    while (std::getline(in, line)) {
        std::istringstream fields(line);
        std::string id, controllers, path;
        if (!std::getline(fields, id, ':') || !std::getline(fields, controllers, ':') || !std::getline(fields, path)) {
            continue;
        }
        if (id == "0" && controllers.empty()) {
            members[""] = path; // unified v2 hierarchy
        } else if (!controllers.empty()) {
            for (const auto& controller : SplitString(controllers, ",")) {
                members[controller] = path;
            }
        }
    }
    return members;
}

fs::path DecodeMountPath(std::string field) {
    // mountinfo escapes whitespace and backslashes. Decode backslashes last.
    ReplaceString(field, "\\040", " ");
    ReplaceString(field, "\\011", "\t");
    ReplaceString(field, "\\012", "\n");
    ReplaceString(field, "\\134", "\\");
    return field;
}

template <class T>
void KeepMinimum(std::optional<T>& limit, std::optional<T> value) {
    if (value && (!limit || *value < *limit)) {
        limit = value;
    }
}

struct HierarchyLimits {
    std::optional<float> cpuCores;
    std::optional<int64_t> memoryBytes;

    void Read(const fs::path& mount, const fs::path& relative, bool v2, bool cpu) {
        const auto leaf = relative == "." ? mount : mount / relative;
        for (auto dir = leaf;; dir = dir.parent_path()) {
            std::string value;
            if (cpu) {
                if (ReadTrimmedCgroupFile(dir / (v2 ? "cpu.max" : "cpu.cfs_quota_us"), value)) {
                    KeepMinimum(cpuCores, v2 ? ParseCpuMax(value) : ReadV1CpuLimit(dir, value));
                }
            } else {
                // Older v1 kernels allow an ancestor to disable hierarchical memory accounting.
                if (!v2 && dir != leaf && ReadTrimmedCgroupFile(dir / "memory.use_hierarchy", value) && value == "0") {
                    break;
                }
                if (ReadTrimmedCgroupFile(dir / (v2 ? "memory.max" : "memory.limit_in_bytes"), value)) {
                    KeepMinimum(memoryBytes, ParseMemBytes(value));
                }
            }
            if (dir == mount) {
                break;
            }
        }
    }
};

} // namespace

CgroupLimits ReadCgroupLimits(const std::string& root, const std::string& procSelfDir) {
    if (root.empty()) {
        return {};
    }
    std::string normalizedRoot = fs::path(root).lexically_normal().string();
    TrimLastSeperator(normalizedRoot);
    if (normalizedRoot != kDefaultCgroupRoot) {
        return ReadConfiguredDirectory(root);
    }

    const auto members = ReadMemberships(fs::path(procSelfDir) / "cgroup");
    std::ifstream mounts(fs::path(procSelfDir) / "mountinfo");
    HierarchyLimits limits;
    std::string line;
    while (std::getline(mounts, line)) {
        const auto separator = line.find(" - ");
        if (separator == std::string::npos) {
            continue;
        }
        std::istringstream filesystem(line.substr(separator + 3));
        std::string type, source, options;
        if (!(filesystem >> type >> source >> options) || (type != "cgroup" && type != "cgroup2")) {
            continue;
        }
        std::istringstream fields(line.substr(0, separator));
        std::string id, parent, device, mountRoot, mountPoint;
        if (!(fields >> id >> parent >> device >> mountRoot >> mountPoint)) {
            continue;
        }
        const auto base = DecodeMountPath(mountRoot);
        const auto mount = DecodeMountPath(mountPoint);
        if (!base.is_absolute() || !mount.is_absolute() || std::find(base.begin(), base.end(), "..") != base.end()) {
            continue;
        }
        const bool v2 = type == "cgroup2";
        const auto controllers = SplitString(options, ",");
        for (const std::string controller : {"cpu", "memory"}) {
            if (!v2 && std::find(controllers.begin(), controllers.end(), controller) == controllers.end()) {
                continue;
            }
            const auto member = members.find(v2 ? "" : controller);
            if (member == members.end() || !member->second.is_absolute() || (v2 && members.count(controller))) {
                continue;
            }
            const auto relative = member->second.lexically_relative(base);
            // A bind mount may expose a sibling subtree, or lie outside this cgroup namespace.
            if (relative.empty() || std::find(relative.begin(), relative.end(), "..") != relative.end()) {
                continue;
            }
            limits.Read(mount, relative, v2, controller == "cpu");
        }
    }
    return {limits.cpuCores, ToMiB(limits.memoryBytes)};
}

} // namespace logtail

#else

namespace logtail {

CgroupLimits ReadCgroupLimits(const std::string&, const std::string&) {
    return {};
}

} // namespace logtail

#endif
