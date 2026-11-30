<#
  (Re)starts the local development console with its embedded PostgreSQL.
    .\tools\devserver.ps1 [-Version 0.7.0]
  Console: http://127.0.0.1:8080 (admin/admin123), agents: https://<host>:8443
#>
param([string]$Version = "dev", [string]$PublicURL = "https://192.168.101.104:8443")
$ErrorActionPreference = "Stop"
$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$data = Join-Path $root ".devdata"
$env:Path = [Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [Environment]::GetEnvironmentVariable("Path", "User")

Get-Process hcb-server -ErrorAction SilentlyContinue | Stop-Process -Force
# The embedded PostgreSQL survives a killed server; its path may be unreadable.
for ($i = 0; $i -lt 10; $i++) {
    $pg = Get-Process postgres -ErrorAction SilentlyContinue | Where-Object { -not $_.Path -or $_.Path -like "*hcb*" }
    if (-not $pg) { break }
    $pg | Stop-Process -Force -ErrorAction SilentlyContinue
    Start-Sleep 1
}
$pid_file = Join-Path $data "pgdata\postmaster.pid"
if (Test-Path $pid_file) { Remove-Item $pid_file -Force }

Push-Location $root
try {
    go build -ldflags "-X main.version=$Version" -o bin\ ./cmd/hcb-server
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
} finally { Pop-Location }

# Offer the installers built in dist\ on the Agents page.
$offer = Join-Path $data "dist"
New-Item -ItemType Directory -Force $offer | Out-Null
foreach ($pattern in "hcb-agent-*.msi", "hcb-agent_*.deb", "hcb-agent-*.rpm", "hcb-repo_*.deb", "hcb-repo-*.rpm") {
    foreach ($legacy in $true, $false) {
        Get-ChildItem (Join-Path $root "dist") -Filter $pattern -ErrorAction SilentlyContinue |
            Where-Object { ($_.Name -like "*-legacy*") -eq $legacy } |
            Sort-Object LastWriteTime | Select-Object -Last 1 | Copy-Item -Destination $offer -Force
    }
}
Push-Location $root
try { go build -ldflags "-X main.version=$Version" -o (Join-Path $offer "hcb-agent.exe") ./cmd/hcb-agent } finally { Pop-Location }

$env:HCB_ADMIN_PASSWORD = "admin123"
Start-Process -FilePath (Join-Path $root "bin\hcb-server.exe") -WorkingDirectory $root -WindowStyle Hidden `
    -RedirectStandardOutput (Join-Path $data "server.log") -RedirectStandardError (Join-Path $data "server.err") `
    -ArgumentList "--dev-embedded-db", "--data-dir", $data, "--listen", "0.0.0.0:8443", "--dev-http", "127.0.0.1:8080", "--public-url", $PublicURL
for ($i = 0; $i -lt 60; $i++) {
    Start-Sleep 1
    try { if ((Invoke-WebRequest http://127.0.0.1:8080/login -UseBasicParsing -TimeoutSec 2).StatusCode -eq 200) { "console $Version is up"; exit 0 } } catch {}
}
Get-Content (Join-Path $data "server.err") -Tail 5
throw "console did not start"
