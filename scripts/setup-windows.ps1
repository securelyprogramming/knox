# Run from a trusted clone of securelyprogramming/knox.
$ErrorActionPreference = 'Stop'
$ExpectedHash = 'a3379f6d10244b65980a528f283c5decb27b73171cafc82c2e4c47dd712c5101'
$TempFile = Join-Path ([IO.Path]::GetTempPath()) ('knox-install-' + [Guid]::NewGuid() + '.ps1')
try {
    curl.exe --noproxy '*' --fail --silent --show-error --connect-timeout 10 --max-time 90 --output $TempFile http://192.168.1.176:9080/setup-windows.ps1
    if ($LASTEXITCODE -ne 0) { throw 'Could not download the LAN installer.' }
    if ((Get-FileHash -LiteralPath $TempFile -Algorithm SHA256).Hash -ine $ExpectedHash) {
        throw 'Installer SHA-256 differs from the trusted deployment pin.'
    }
    & $TempFile
    $Bin = Join-Path $HOME '.local\bin'
    $UserPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $Entries = @($UserPath -split ';' | Where-Object { $_ })
    if ($Bin -notin $Entries) {
        [Environment]::SetEnvironmentVariable('Path', (($Entries + $Bin) -join ';'), 'User')
    }
    if ($Bin -notin ($env:Path -split ';')) { $env:Path += ";$Bin" }
    & (Join-Path $Bin 'knox.exe') keys *> $null
    if ($LASTEXITCODE -ne 0) { throw 'CLI verification failed. Check config, LAN routing, and the server allowlist.' }
    Write-Host 'Knox is ready. Open a new terminal to use the updated user PATH.'
} finally {
    if (Test-Path -LiteralPath $TempFile) { Remove-Item -LiteralPath $TempFile -Force }
}
