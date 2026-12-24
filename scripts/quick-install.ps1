param([string]$Destination = (Join-Path $HOME '.local\bin'))
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$arch = $env:PROCESSOR_ARCHITECTURE.ToLowerInvariant()
$sha = switch ($arch) {
    'amd64' { '7ea07a8f3c0b68cd1598b41af8d2b04a8d6659c7e730ac3858624a644f7b3515' }
    'arm64' { 'f0f9cff7831330f00e754b0875a5e74eb2ff79f99c7a467dc94c2193e785ed75' }
    default { throw 'Supported Windows architectures: AMD64 and ARM64' }
}
$dir = (New-Item -ItemType Directory -Force -Path $Destination).FullName
$file = Join-Path $dir 'runrelic.exe'
if (Test-Path -LiteralPath $file -PathType Container) { throw 'Destination is a directory' }
$tmp = Join-Path $dir ("runrelic-" + [guid]::NewGuid() + ".exe")
try {
    $url = "https://github.com/professorshubhx/runrelic/releases/download/v0.1.0/runrelic_0.1.0_windows_$arch.exe"
    Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $tmp
    if ((Get-FileHash -LiteralPath $tmp -Algorithm SHA256).Hash -ne $sha) { throw 'Checksum mismatch. Installation stopped.' }
    & $tmp --version
    if ($LASTEXITCODE -ne 0) { throw 'Could not start RunRelic' }
    Move-Item -LiteralPath $tmp -Destination $file -Force
    Write-Output "Installed RunRelic v0.1.0 in $dir"
} finally {
    if (Test-Path -LiteralPath $tmp) { Remove-Item -LiteralPath $tmp }
}
