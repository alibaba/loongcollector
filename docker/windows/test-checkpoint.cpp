// Copyright 2026 iLogtail Authors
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

// Windows x64 fixture from PipelineConfigUnittest.TestOnetimeConfig.
// Persisted config_hash must survive a change of Boost or MSVC.
#include <boost/functional/hash.hpp>

#include <cstddef>
#include <functional>
#include <iostream>
#include <string>

static std::size_t MemberHash(const std::string& key, std::size_t value) {
    std::size_t seed = 0;
    boost::hash_combine(seed, std::hash<std::string>{}(key));
    boost::hash_combine(seed, value);
    return seed;
}

static std::size_t ConfigHash(int timeout) {
    return MemberHash("global", MemberHash("ExcutionTimeout", std::hash<int>{}(timeout)));
}

int main() {
    static_assert(sizeof(std::size_t) == 8, "Expected x64");
    if (ConfigHash(600) != 11286657321592460016ULL || ConfigHash(1800) != 6918115327984169868ULL) {
        std::cerr << "Windows one-time checkpoint hash mismatch" << std::endl;
        return 1;
    }
    std::cout << "Windows one-time checkpoint hashes match" << std::endl;
    return 0;
}
