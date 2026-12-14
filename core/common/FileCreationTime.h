// Copyright 2026 LoongCollector Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

#pragma once

#include <cstddef>
#include <cstdint>

#if defined(__linux__)
#include <fcntl.h>
#include <sys/stat.h>
#include <sys/syscall.h>
#include <unistd.h>
#elif defined(_WIN32)
#include <windows.h>
#elif defined(__APPLE__)
#include <sys/stat.h>
#endif

namespace logtail::fsutil {

// Query the open file so a rename or rotation cannot change the result.
// Return Unix milliseconds, or -1 if the filesystem cannot supply a birth time.
#if defined(__linux__)
inline int64_t GetFileCreationTimeMs(int fd) {
    // The release images predate both the glibc statx wrapper and its kernel headers.
#if defined(SYS_statx)
    constexpr long kStatx = SYS_statx;
#elif defined(__x86_64__) && !defined(__ILP32__)
    constexpr long kStatx = 332;
#elif defined(__aarch64__)
    constexpr long kStatx = 291;
#else
    constexpr long kStatx = -1;
#endif

#if defined(STATX_BTIME)
    constexpr unsigned kBirthTime = STATX_BTIME;
    struct statx info {};
#else
    // Linux UAPI <linux/stat.h>: stx_mask at 0x00, stx_btime at 0x50, total size 0x100.
    constexpr unsigned kBirthTime = 0x800;
    struct {
        uint32_t stx_mask;
        uint8_t reserved[0x50 - sizeof(uint32_t)];
        struct {
            int64_t tv_sec;
            uint32_t tv_nsec;
            int32_t reserved;
        } stx_btime;
        uint8_t padding[0x100 - 0x60];
    } info{};
    static_assert(offsetof(decltype(info), stx_btime) == 0x50);
    static_assert(sizeof(info) == 0x100);
#endif
    if (kStatx < 0 || syscall(kStatx, fd, "", AT_EMPTY_PATH, kBirthTime, &info) != 0 || !(info.stx_mask & kBirthTime)
        || info.stx_btime.tv_sec <= 0 || info.stx_btime.tv_sec >= INT64_MAX / 1000
        || info.stx_btime.tv_nsec >= 1000000000) {
        return -1;
    }
    return info.stx_btime.tv_sec * 1000 + info.stx_btime.tv_nsec / 1000000;
}
#elif defined(_WIN32)
inline int64_t GetFileCreationTimeMs(HANDLE file) {
    FILETIME creation{};
    if (!GetFileTime(file, &creation, nullptr, nullptr) || (!creation.dwLowDateTime && !creation.dwHighDateTime)) {
        BY_HANDLE_FILE_INFORMATION info{};
        if (!GetFileInformationByHandle(file, &info)) {
            return -1;
        }
        creation = info.ftCreationTime;
    }
    ULARGE_INTEGER ticks;
    ticks.LowPart = creation.dwLowDateTime;
    ticks.HighPart = creation.dwHighDateTime;
    // FILETIME counts 100 ns intervals since 1601-01-01.
    constexpr int64_t kUnixEpochMs = 11644473600000LL;
    const auto ms = static_cast<int64_t>(ticks.QuadPart / 10000);
    return ms > kUnixEpochMs ? ms - kUnixEpochMs : -1;
}
#elif defined(__APPLE__)
inline int64_t GetFileCreationTimeMs(int fd) {
    struct stat info {};
    if (fstat(fd, &info) != 0 || info.st_birthtimespec.tv_sec <= 0
        || info.st_birthtimespec.tv_sec >= INT64_MAX / 1000) {
        return -1;
    }
    return info.st_birthtimespec.tv_sec * 1000 + info.st_birthtimespec.tv_nsec / 1000000;
}
#endif

} // namespace logtail::fsutil
