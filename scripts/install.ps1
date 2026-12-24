param([string]$Source=$PSScriptRoot,[string]$Destination=(Join-Path $HOME '.local\bin'))
$ErrorActionPreference='Stop'
$arch=$env:PROCESSOR_ARCHITECTURE.ToLowerInvariant()
if($arch -notin 'amd64','arm64'){throw 'Unsupported architecture'}
$file="runrelic_0.1.0_windows_$arch.exe"
$expected=@(Get-Content -LiteralPath (Join-Path $Source checksums.txt) | Where-Object {($_ -split '\s+')[1] -eq $file})
if($expected.Count -ne 1){throw 'Missing or duplicate checksum'}
$Destination=(New-Item -ItemType Directory -Force -Path $Destination).FullName
$tmp=Join-Path $Destination ("runrelic-"+[guid]::NewGuid()+".exe")
try {
 Copy-Item -LiteralPath (Join-Path $Source $file) -Destination $tmp
 if((Get-FileHash -LiteralPath $tmp -Algorithm SHA256).Hash -ne ($expected[0] -split '\s+')[0]){throw 'Checksum mismatch'}
 & $tmp --version
 if($LASTEXITCODE -ne 0){throw 'Unexpected version'}
 Move-Item -LiteralPath $tmp -Destination (Join-Path $Destination runrelic.exe) -Force
 Write-Output "Installed $Destination\runrelic.exe. Add $Destination to PATH if needed."
} finally {if(Test-Path -LiteralPath $tmp){Remove-Item -LiteralPath $tmp}}


