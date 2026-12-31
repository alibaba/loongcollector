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

# Exercise the packaged worker, native file input and the Go processor in the container.
param([Parameter(Mandatory)][string]$Package)
$ErrorActionPreference = 'Stop'
$run = Join-Path $env:TEMP ("lc-smoke-" + [guid]::NewGuid().ToString('N'))
$proc = $null
try {
    foreach ($dir in 'conf/continuous_pipeline_config/local','conf/instance_config/local','conf/onetime_pipeline_config/local','log','input') {
        New-Item "$run/$dir" -ItemType Directory -Force | Out-Null
    }
    foreach ($name in 'loongcollector.exe','GoPluginAdapter.dll','GoPluginBase.dll') {
        Copy-Item -LiteralPath "$Package/$name" -Destination $run
    }
    Set-Content -Encoding ascii "$run/conf/instance_config/local/loongcollector_config.json" '{}'
    $pipeline = @{
        enable = $true
        inputs = @(@{ Type = 'input_file'; FilePaths = @("$run\input\*.log") })
        processors = @(@{ Type = 'processor_add_fields'; Fields = @{marker = 'LC_GO_COMPAT'} })
        flushers = @(@{ Type = 'flusher_stdout'; OnlyStdout = $true; KeyValuePairs = $true })
    }
    $pipeline | ConvertTo-Json -Depth 6 -Compress | Set-Content -Encoding ascii "$run/conf/continuous_pipeline_config/local/check.yaml"
    New-Item "$run/input/check.log" -ItemType File | Out-Null
    $proc = Start-Process -FilePath "$run/loongcollector.exe" -WorkingDirectory $run -PassThru -NoNewWindow -RedirectStandardOutput "$run/result.txt" -RedirectStandardError "$run/error.txt"
    Start-Sleep -Seconds 5
    1..1000 | ForEach-Object { "lc_test_$_" } | Set-Content -Encoding ascii "$run/input/batch.log"
    $deadline = [DateTime]::UtcNow.AddSeconds(60)
    do {
        Start-Sleep -Seconds 2
        if ($proc.HasExited) { throw "Worker exited: $($proc.ExitCode)" }
        $lines = @(Select-String -LiteralPath "$run/result.txt" -SimpleMatch 'LC_GO_COMPAT')
    } while ($lines.Count -lt 1000 -and [DateTime]::UtcNow -lt $deadline)
    if ($lines.Count -ne 1000) { throw "Expected 1000 records, found $($lines.Count)" }
    $i = 0
    foreach ($line in $lines) {
        $i++
        if ($line.Line -cnotmatch '"content":\[\]byte\{([^}]+)\}.*"marker":"LC_GO_COMPAT"') { throw "Invalid record $i" }
        $value = -join [char[]][byte[]]($Matches[1] -split ', ')
        if ($value.TrimEnd([char]13) -cne "lc_test_$i") { throw "Incorrect record $i" }
    }
    Write-Host 'Verified 1000 ordered records with the Go processor'
} catch {
    Get-Content "$run/error.txt" -Tail 12 -ErrorAction SilentlyContinue
    Get-Content "$run/result.txt" -Tail 2 -ErrorAction SilentlyContinue
    throw
} finally {
    if ($proc -and !$proc.HasExited) { $proc.Kill(); $proc.WaitForExit() }
    Remove-Item -LiteralPath $run -Recurse -Force -ErrorAction SilentlyContinue
}
