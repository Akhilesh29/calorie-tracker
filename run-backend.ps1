# Run API from backend/ (SQLite if DATABASE_URL unset)
$goBin = "C:\Program Files\Go\bin"
if (Test-Path "$goBin\go.exe") {
    $env:Path = "$goBin;" + $env:Path
} else {
    Write-Error "Go not found at $goBin. Install from https://go.dev/dl/ or fix this path."
    exit 1
}
Set-Location $PSScriptRoot\backend
Write-Host "Starting API (cwd: $(Get-Location))..." -ForegroundColor Green
& go run .
