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

# By default use the pinned MSVC SDK. Rebuild in a VS x64 shell with -FromSource.
[CmdletBinding(DefaultParameterSetName='Prebuilt')]
param(
    [Parameter(Mandatory)][string]$Image,
    [Parameter(ParameterSetName='Local',Mandatory)][string]$Sdk,
    [Parameter(ParameterSetName='Source',Mandatory)][switch]$FromSource,
    [ValidateSet('ltsc2022','ltsc2019')][string]$ServerCore = 'ltsc2022',
    [string]$GoArchive,
    [string]$Work = $env:TEMP
)
$ErrorActionPreference = 'Stop'
function Get-VerifiedArchive([string]$Url, [string]$Archive, [string]$Hash, [string]$Dest) {
    if ($Url) {
        curl.exe -fsSL --retry 4 --connect-timeout 30 --max-time 600 $Url -o $Archive
        if ($LASTEXITCODE) { throw "Download failed: $Url" }
    }
    if ((Get-FileHash -LiteralPath $Archive -Algorithm SHA256).Hash -ne $Hash) { throw "Invalid SHA256 for $Archive" }
    tar.exe -xf $Archive -C $Dest
    if ($LASTEXITCODE) { throw "Failed to unpack $Archive" }
    if ($Url) { Remove-Item -LiteralPath $Archive }
}

$stage = Join-Path $Work ('lc-image-' + [guid]::NewGuid().ToString('N'))
New-Item $stage -ItemType Directory | Out-Null
try {
    if ($Sdk) {
        if (!(Test-Path "$Sdk/deps/bin/protoc.exe")) { throw "Missing SDK in $Sdk" }
        Copy-Item "$Sdk/deps" $stage -Recurse
    } elseif ($FromSource) {
        & "$PSScriptRoot/build-sdk.ps1" -Output $stage
    } else {
        Get-VerifiedArchive 'https://loongcollector-community-edition.oss-cn-shanghai.aliyuncs.com/prebuilt-dependencies/loongcollector-deps.windows-amd64-2.1.21-r3.tar.gz' "$stage/sdk.tar.gz" 'e2d138548ed4e5613009c75d6f99a4b2615460f9258e260943e354e20e436a2a' $stage
    }
    $url = ''
    if (!$GoArchive) {
        $url = 'https://dl.google.com/go/go1.26.12.windows-amd64.zip'
        $GoArchive = "$stage/go.zip"
    }
    Get-VerifiedArchive $url $GoArchive '9c7ccefaccc9865cc5493fb02f6eddc053d45acbc6e86f30ab6c400613d7fcf4' $stage
    Copy-Item "$PSScriptRoot/Dockerfile" $stage
    $options = @()
    if ($ServerCore -eq 'ltsc2019') {
        $options += @('--build-arg','SERVERCORE=mcr.microsoft.com/windows/servercore@sha256:f9bfffcbb62e35ef3b985605d13bdc1cbf6e4df8abf90a5511bfe723baef0b05')
    }
    docker build @options -t $Image $stage
    if ($LASTEXITCODE) { throw 'Windows image build failed' }
} finally {
    Remove-Item $stage -Recurse -Force
}
