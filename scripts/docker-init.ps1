param(
  [string]$Password = ""
)

$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot
$dataDir = Join-Path $repo "data"
$secretsDir = Join-Path $repo "secrets"
$secretFile = Join-Path $secretsDir "m365_admin_password"
$envFile = Join-Path $repo ".env"
$envExample = Join-Path $repo ".env.docker.example"

New-Item -ItemType Directory -Force -Path $dataDir, $secretsDir | Out-Null

if (-not (Test-Path $envFile) -and (Test-Path $envExample)) {
  Copy-Item $envExample $envFile
}

if ($Password -eq "") {
  $Password = Read-Host "Enter initial admin password"
}

if ($Password -eq "" -or $Password -eq "admin123") {
  throw "Admin password must be non-empty and must not be admin123."
}

[System.IO.File]::WriteAllText($secretFile, $Password, [System.Text.UTF8Encoding]::new($false))
Write-Host "Docker files initialized. Run: docker compose up -d --build"
