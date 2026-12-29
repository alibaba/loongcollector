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

# Build the redistributable part of the x64 MSVC SDK. Run in a developer shell.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Output,
    [ValidateSet('protobuf','boost','common','transport','all')][string]$Part = 'all',
    [int]$Jobs = [Environment]::ProcessorCount
)
$ErrorActionPreference = 'Stop'
$Output = [IO.Path]::GetFullPath($Output)
$prefix = "$Output/deps".Replace('\','/')
$work = Join-Path ([IO.Path]::GetTempPath()) ('lc-' + [guid]::NewGuid().ToString('N').Substring(0,8))
$lock = Get-Content "$PSScriptRoot/sources.json" -Raw | ConvertFrom-Json
New-Item $work -ItemType Directory | Out-Null
New-Item "$prefix/include", "$prefix/lib", "$prefix/licenses" -ItemType Directory -Force | Out-Null

function Invoke-Checked {
    param([string]$Exe)
    & $Exe @args
    if ($LASTEXITCODE -ne 0) { throw "$Exe failed ($LASTEXITCODE)" }
}

function Get-Source([string]$Name) {
    $src = $lock.$Name
    $archive = Join-Path $work "$Name.archive"
    Invoke-Checked curl.exe -fsSL --retry 4 --connect-timeout 25 --max-time 600 $src.url -o $archive
    if ((Get-FileHash $archive).Hash -ne $src.sha256) { throw "Invalid SHA256 for $Name" }
    New-Item $Name -ItemType Directory | Out-Null
    Invoke-Checked tar.exe -xf $archive -C $Name --strip-components 1
    $license = "$prefix/licenses/$Name"
    New-Item $license -ItemType Directory -Force | Out-Null
    Get-ChildItem $Name -File | Where-Object Name -Match '^(LICENSE|LICENCE|NOTICE|COPYING|COPYRIGHT)' | Copy-Item -Destination $license
}

function Install-Library([string]$Name, [string[]]$Options, [string]$Source = $Name) {
    Get-Source $Name
    $opts = @('-G','Ninja','-DCMAKE_BUILD_TYPE=Release','-DCMAKE_CXX_STANDARD=17',
        "-DCMAKE_INSTALL_PREFIX=$prefix","-DCMAKE_PREFIX_PATH=$prefix",'-DCMAKE_INSTALL_LIBDIR=lib',
        '-DCMAKE_POLICY_VERSION_MINIMUM=3.5','-DCMAKE_POLICY_DEFAULT_CMP0091=NEW',
        '-DCMAKE_MSVC_RUNTIME_LIBRARY=MultiThreaded','-DBUILD_SHARED_LIBS=OFF','-DBUILD_TESTING=OFF')
    Invoke-Checked cmake -S $Source -B "b-$Name" @opts @Options
    Invoke-Checked cmake --build "b-$Name" --target install --parallel $Jobs
}

Push-Location $work
try {
    if ($Part -in 'all','protobuf') {
        Install-Library absl @('-DABSL_ENABLE_INSTALL=ON','-DABSL_MSVC_STATIC_RUNTIME=ON','-DABSL_PROPAGATE_CXX_STD=ON')
        Install-Library protobuf @('-Dprotobuf_BUILD_TESTS=OFF','-Dprotobuf_MSVC_STATIC_RUNTIME=ON',
            '-Dprotobuf_WITH_ZLIB=OFF','-Dprotobuf_LOCAL_DEPENDENCIES_ONLY=ON','-Dprotobuf_BUILD_LIBUPB=OFF')
        Invoke-Checked "$prefix/bin/protoc.exe" --version
    }
    if ($Part -in 'all','boost') {
        Get-Source boost
        # Boost 1.81 changed hash_combine. Keep Windows one-time checkpoints readable.
        # Install the complete header-only component before building any Boost libraries.
        Get-Source container_hash
        Remove-Item -LiteralPath boost/boost/container_hash -Recurse -Force
        Copy-Item container_hash/include/boost/container_hash boost/boost -Recurse
        Invoke-Checked cl.exe /nologo /MT /O2 /EHsc /std:c++17 /Iboost "$PSScriptRoot/test-checkpoint.cpp" /Fe:checkpoint.exe
        Invoke-Checked .\checkpoint.exe
        Push-Location boost
        try {
            $file = 'boost/regex/user.hpp'
            (Get-Content $file -Raw).Replace('// #define BOOST_REGEX_MAX_CACHE_BLOCKS 16','#define BOOST_REGEX_MAX_CACHE_BLOCKS 0') |
                Set-Content -Encoding ascii $file
            Invoke-Checked cmd.exe /c bootstrap.bat vc143
            Set-Content -Encoding ascii lcenv.bat '@exit /b 0'
            Set-Content -Encoding ascii project-config.jam 'using msvc : 14.3 : cl.exe : <setup>lcenv.bat ;'
            Invoke-Checked .\b2.exe "-j$Jobs" --reconfigure cxxstd=17 toolset=msvc-14.3 address-model=64 variant=release threading=multi link=static runtime-link=static --with-regex --with-thread --with-system --with-filesystem --with-chrono --with-date_time --with-atomic --layout=system stage
            Copy-Item boost "$prefix/include" -Recurse
            Copy-Item stage/lib/libboost_*.lib "$prefix/lib"
        } finally { Pop-Location }
    }
    if ($Part -in 'all','common') {
        Install-Library gflags @('-DBUILD_STATIC_LIBS=ON','-DBUILD_gflags_LIB=ON','-DGFLAGS_USE_TARGET_NAMESPACE=ON')
        Install-Library re2 @('-DRE2_BUILD_TESTING=OFF')
        Install-Library leveldb @('-DLEVELDB_BUILD_TESTS=OFF','-DLEVELDB_BUILD_BENCHMARKS=OFF')
        Install-Library jsoncpp @('-DJSONCPP_WITH_TESTS=OFF','-DJSONCPP_WITH_POST_BUILD_UNITTEST=OFF','-DBUILD_OBJECT_LIBS=OFF')
        Install-Library yaml @('-DYAML_CPP_BUILD_TESTS=OFF','-DYAML_CPP_BUILD_TOOLS=OFF','-DYAML_MSVC_SHARED_RT=OFF')
        Install-Library gtest @('-Dgtest_force_shared_crt=OFF','-DBUILD_GMOCK=ON','-DINSTALL_GTEST=ON')
        Get-Source rapidjson
        Copy-Item rapidjson/include/rapidjson "$prefix/include" -Recurse
    }
    if ($Part -in 'all','transport') {
        # Only retain platform-specific files and libraries already matching Linux.
        Get-Source legacy
        foreach ($name in 'breakpad','cityhash','openssl','lz4','zlib','zstd','spdlog','win_uuid') {
            Copy-Item "legacy/include/$name" "$prefix/include" -Recurse
        }
        foreach ($lib in 'breakpad_common','breakpad_crash_generation_client','breakpad_exception_handler',
                           'cityhash','libeay32','ssleay32','liblz4_static','zlibstatic','zstdstatic') {
            Copy-Item "legacy/lib/$lib.lib" "$prefix/lib"
        }
        Install-Library curl @('-DCURL_STATIC_CRT=ON','-DBUILD_STATIC_LIBS=ON','-DBUILD_CURL_EXE=OFF',
            '-DCURL_USE_OPENSSL=ON','-DCURL_USE_SCHANNEL=OFF','-DOPENSSL_USE_STATIC_LIBS=TRUE',
            "-DOPENSSL_INCLUDE_DIR=$prefix/include","-DOPENSSL_SSL_LIBRARY=$prefix/lib/ssleay32.lib",
            "-DOPENSSL_CRYPTO_LIBRARY=$prefix/lib/libeay32.lib","-DZLIB_INCLUDE_DIR=$prefix/include/zlib",
            "-DZLIB_LIBRARY=$prefix/lib/zlibstatic.lib",'-DCURL_DISABLE_LDAP=ON','-DCURL_DISABLE_LDAPS=ON',
            '-DCURL_USE_LIBPSL=OFF','-DCURL_USE_LIBSSH2=OFF','-DHTTP_ONLY=ON')
        Get-Source gperftools
        # Backport the UCRT entry points from gperftools src/windows/override_functions.cc.
        # Keep these in the allocator object. Importing them from libucrt.lib also
        # imports a second _recalloc and _msize and mixes incompatible heaps.
        Add-Content -Encoding ascii -Path gperftools/src/windows/override_functions.cc -Value @'

extern "C" {
void* _realloc_base(void* block, size_t bytes) { return realloc(block, bytes); }
void* _recalloc_base(void* block, size_t count, size_t width) { return _recalloc(block, count, width); }
size_t _msize_base(void* block) noexcept { return _msize(block); }
// In-place growth is unsupported. Never pass a tcmalloc pointer to the Windows heap.
void* _expand_base(void*, size_t) { return nullptr; }
}
'@
        $toolset = if ([int]($env:VisualStudioVersion.Split('.')[0]) -ge 18) { 'v145' } else { 'v143' }
        # /GL objects require the exact compiler build that produced the SDK.
        Invoke-Checked msbuild.exe gperftools/vsprojects/libtcmalloc_minimal/libtcmalloc_minimal.vcxproj /m /nologo /p:Platform=x64 /p:Configuration=Release-Override /p:WholeProgramOptimization=false "/p:PlatformToolset=$toolset" /p:WindowsTargetPlatformVersion=10.0 "/p:OutDir=$prefix/lib/"
        Invoke-Checked cl.exe /nologo /MT /O2 /EHsc /std:c++17 "$PSScriptRoot/test-tcmalloc.cpp" "$prefix/lib/libtcmalloc_minimal.lib" /Fe:allocator.exe
        Invoke-Checked .\allocator.exe
        Copy-Item gperftools/src/gperftools "$prefix/include" -Recurse
        Copy-Item gperftools/src/windows/gperftools/tcmalloc.h "$prefix/include/gperftools"
    }
    Get-ChildItem "$prefix/lib" -Filter *.lib | Select-Object Name,Length
} finally {
    Pop-Location
    Remove-Item -Recurse -Force $work
}
