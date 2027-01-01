<#
.SYNOPSIS
    openwebhands One-Command Installer for Windows (No toolchain required)
.DESCRIPTION
    Downloads and installs the official pre-built openwebhands binary for Windows
    from GitHub Releases. No Go compiler, Git, or package managers needed.
.EXAMPLE
    irm https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.ps1 | iex
#>

[CmdletBinding()]
param(
    [string]$Version = $env:OPENWEBHANDS_VERSION,
    [string]$InstallDir = $env:OPENWEBHANDS_BIN_DIR,
    [string]$GitHubToken = $env:GITHUB_TOKEN,
    [switch]$NoPath
)

$ErrorActionPreference = 'Stop'

# ANSI Colors (if supported)
$esc = [char]27
$Bold = "$esc[1m"
$Green = "$esc[32m"
$Cyan = "$esc[36m"
$Yellow = "$esc[33m"
$Red = "$esc[31m"
$Reset = "$esc[0m"

function Write-Info($msg)  { Write-Host "${Cyan}==>${Reset} ${Bold}${msg}${Reset}" }
function Write-Ok($msg)    { Write-Host "${Green}==>${Reset} ${msg}" }
function Write-Warn($msg)  { Write-Host "${Yellow}warning:${Reset} ${msg}" }
function Write-Err($msg)   { Write-Host "${Red}error:${Reset} ${msg}" }

Write-Host ""
Write-Host "${Bold}openwebhands${Reset} — the browser engine for AI agents"
Write-Host "--------------------------------------------------------"

# 1. Architecture Detection
$arch = if ([System.Environment]::Is64BitOperatingSystem) {
    if ($env:PROCESSOR_ARCHITECTURE -match "ARM64") { "arm64" } else { "amd64" }
} else {
    Write-Err "32-bit Windows is not supported. Please use 64-bit Windows."
    exit 1
}

if ($arch -eq "arm64") {
    Write-Err "Windows ARM64 release binary is not published; build from source instead."
    exit 1
}

$repo = "AMRITO-KUNDU/openwebhands"
$assetName = "openwebhands-windows-$arch.exe"
Write-Info "Target system: windows/$arch ($assetName)"

# 2. Determine Version and Release API
$headers = @{
    "User-Agent" = "openwebhands-installer-windows"
    "Accept" = "application/vnd.github.v3+json"
}
if ($GitHubToken) {
    $headers["Authorization"] = "Bearer $GitHubToken"
}

$apiUrl = if ($Version) {
    "https://api.github.com/repos/$repo/releases/tags/$Version"
} else {
    "https://api.github.com/repos/$repo/releases/latest"
}

Write-Info "Resolving release from GitHub ($repo)..."
try {
    $release = Invoke-RestMethod -Uri $apiUrl -Headers $headers -Method Get
} catch {
    Write-Warn "Could not query GitHub Releases API directly: $_"
    # Fallback tag if API rate limited
    $release = @{ tag_name = if ($Version) { $Version } else { "latest" } }
}

$tag = $release.tag_name
if (-not $tag) {
    $tag = "latest"
}
Write-Ok "Selected release: $tag"

# 3. Download URLs
$downloadUrl = if ($tag -eq "latest") {
    "https://github.com/$repo/releases/latest/download/$assetName"
} else {
    "https://github.com/$repo/releases/download/$tag/$assetName"
}
$checksumUrl = if ($tag -eq "latest") {
    "https://github.com/$repo/releases/latest/download/checksums-windows-$arch.txt"
} else {
    "https://github.com/$repo/releases/download/$tag/checksums-windows-$arch.txt"
}

# 4. Prepare Install Directory
if (-not $InstallDir) {
    $InstallDir = Join-Path $env:LOCALAPPDATA "Programs\openwebhands"
}
if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
}

$targetExe = Join-Path $InstallDir "openwebhands.exe"
$tempExe = Join-Path $InstallDir "openwebhands-temp.exe"

# 5. Download Binary
Write-Info "Downloading $assetName..."
try {
    Invoke-WebRequest -Uri $downloadUrl -OutFile $tempExe -Headers $headers -UseBasicParsing
} catch {
    Write-Err "Failed to download openwebhands binary from $downloadUrl"
    Write-Err "If the repository is private, pass your GitHub token via: `$env:GITHUB_TOKEN = 'ghp_...'"
    if (Test-Path $tempExe) { Remove-Item $tempExe -Force }
    exit 1
}

# 6. Mandatory checksum verification; fail closed before replacing any binary.
$checksumTemp = Join-Path $InstallDir ("checksum-" + [Guid]::NewGuid().ToString("N") + ".txt")
try {
    Invoke-WebRequest -Uri $checksumUrl -OutFile $checksumTemp -Headers $headers -UseBasicParsing -ErrorAction Stop
    $assetPattern = "^\S+\s+\*?" + [regex]::Escape($assetName) + "$"
    $matchingLines = @(Get-Content -LiteralPath $checksumTemp | Where-Object { $_ -match $assetPattern })
    if ($matchingLines.Count -ne 1 -or $matchingLines[0] -notmatch "^[0-9a-fA-F]{64}\s+") { throw "Missing, malformed, or duplicate checksum for $assetName" }
    $expectedHash = ($matchingLines[0] -split '\s+')[0].ToLowerInvariant()
    $actualHash = (Get-FileHash -LiteralPath $tempExe -Algorithm SHA256 -ErrorAction Stop).Hash.ToLowerInvariant()
    if ($expectedHash -ne $actualHash) { throw "Checksum mismatch for $assetName" }
    Write-Ok "SHA-256 verification passed"
} catch {
    Write-Err "Required checksum verification failed: $_"
    if (Test-Path -LiteralPath $tempExe) { Remove-Item -LiteralPath $tempExe -Force }
    exit 1
} finally {
    if (Test-Path -LiteralPath $checksumTemp) { Remove-Item -LiteralPath $checksumTemp -Force }
}

# Move temp binary into place
Move-Item -Path $tempExe -Destination $targetExe -Force
Write-Ok "Installed binary to: $targetExe"

# 7. Ensure PATH
if (-not $NoPath) {
    $userPath = [System.Environment]::GetEnvironmentVariable("Path", "User")
    $pathParts = $userPath -split ";" | Where-Object { $_ -ne "" }
    if ($pathParts -notcontains $InstallDir) {
        Write-Info "Adding $InstallDir to User PATH..."
        $newPath = ($pathParts + $InstallDir) -join ";"
        [System.Environment]::SetEnvironmentVariable("Path", $newPath, "User")
        $env:Path = "$env:Path;$InstallDir"
        Write-Ok "PATH updated."
    } else {
        Write-Ok "$InstallDir is already in PATH."
    }
}

# 8. Success Banner & Instructions
Write-Host ""
Write-Host "${Green}${Bold}Installation Complete!${Reset}"
Write-Host "openwebhands is ready to drive browsers for your AI agents."
Write-Host ""
Write-Host "${Bold}Quick Start:${Reset}"
Write-Host "  1. Diagnose         : ${Cyan}openwebhands doctor${Reset}"
Write-Host "  2. Open & observe   : ${Cyan}openwebhands agent open https://example.com${Reset}"
Write-Host "  3. MCP server       : ${Cyan}openwebhands agent${Reset} (stdio)"
Write-Host ""
Write-Host "${Bold}Use the browser you are already signed into:${Reset}"
Write-Host "  Enable Remote Debugging in Chrome at chrome://inspect/#remote-debugging"
Write-Host "  ${Yellow}openwebhands agent connect auto https://example.com${Reset} (approve Chrome prompt)"
Write-Host ""
Write-Host "${Bold}Claude Desktop / Claude Code MCP Config:${Reset}"
Write-Host "  {`"mcpServers`": {`"openwebhands`": {`"command`": `"$($targetExe -replace '\\', '\\')`"}}}"
Write-Host ""
