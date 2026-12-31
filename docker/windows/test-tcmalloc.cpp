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

// Exercise the release allocator together with the UCRT entry points that
// otherwise pull a second allocator from libucrt.lib when linking /MT.
#include <cstdlib>
#include <cstring>
#include <malloc.h>

extern "C" size_t _msize_base(void*) noexcept;
extern "C" void* _recalloc_base(void*, size_t, size_t);

int main() {
    auto* original = static_cast<unsigned char*>(std::malloc(40));
    if (!original || _msize_base(original) < 40 || _msize(original) != _msize_base(original)) {
        return 1;
    }
    const auto capacity = _msize(original);
    std::memset(original, 42, 40);
    auto* grown = static_cast<unsigned char*>(_recalloc_base(original, 2, capacity));
    if (!grown || grown[0] != 42 || grown[39] != 42 || grown[capacity] != 0 || _msize(grown) < 2 * capacity) {
        return 2;
    }
    std::free(grown);
    return 0;
}
