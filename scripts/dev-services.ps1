# Jalankan auth-service dan user-service dengan air di jendela terminal terpisah.
# Pakai dari repo root: .\scripts\dev-services.ps1

$ErrorActionPreference = "Stop"
$repoRoot = if ($PSScriptRoot) {
    (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
} else {
    (Get-Location).Path
}

$goBin = Join-Path $env:USERPROFILE "go\bin"
$airExe = Join-Path $goBin "air.exe"
if (-not (Test-Path $airExe)) {
    Write-Host "Air tidak ditemukan di $goBin. Install dulu: go install github.com/air-verse/air@latest" -ForegroundColor Red
    exit 1
}

$authDir = Join-Path $repoRoot "services\auth-service"
$userDir = Join-Path $repoRoot "services\user-service"

foreach ($dir in @($authDir, $userDir)) {
    if (-not (Test-Path $dir)) {
        Write-Host "Folder tidak ada: $dir" -ForegroundColor Red
        exit 1
    }
}

$env:Path = "$goBin;$env:Path"

Write-Host "Membuka terminal untuk auth-service (port 8081) dan user-service (port 8082)..." -ForegroundColor Cyan
Write-Host "Tutup jendela terminal untuk menghentikan service." -ForegroundColor Gray

# Jendela 1: auth-service
Start-Process powershell -ArgumentList @(
    "-NoExit",
    "-Command",
    "cd '$authDir'; `$env:Path = '$goBin;' + `$env:Path; Write-Host 'auth-service (air)' -ForegroundColor Magenta; air"
)

# Jendela 2: user-service
Start-Process powershell -ArgumentList @(
    "-NoExit",
    "-Command",
    "cd '$userDir'; `$env:Path = '$goBin;' + `$env:Path; Write-Host 'user-service (air)' -ForegroundColor Magenta; air"
)

Write-Host "Selesai. Dua jendela PowerShell sudah dibuka." -ForegroundColor Green
