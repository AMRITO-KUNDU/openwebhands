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
    [string]$GitHubToken = $env:GITHUB_TOKEN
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

# 6. Checksum Verification (Optional / Best Effort)
try {
    $checksumTemp = Join-Path $InstallDir "checksum.txt"
    Invoke-WebRequest -Uri $checksumUrl -OutFile $checksumTemp -Headers $headers -UseBasicParsing -ErrorAction SilentlyContinue
    if (Test-Path $checksumTemp) {
        $expectedHash = (Get-Content $checksumTemp | Select-String $assetName).Line.Split(" ")[0].Trim().ToLower()
        if ($expectedHash) {
            $actualHash = (Get-FileHash -Path $tempExe -Algorithm SHA256).Hash.ToLower()
            if ($expectedHash -ne $actualHash) {
                Remove-Item $tempExe -Force
                Remove-Item $checksumTemp -Force
                Write-Err "Checksum mismatch! Expected: $expectedHash, Got: $actualHash"
                exit 1
            }
            Write-Ok "SHA-256 verification passed ($actualHash)"
        }
        Remove-Item $checksumTemp -Force
    }
} catch {
    # Checksum file optional if release omitted it
}

# Move temp binary into place
Move-Item -Path $tempExe -Destination $targetExe -Force
Write-Ok "Installed binary to: $targetExe"

# 7. Ensure PATH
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

# 8. Success Banner & Instructions
Write-Host ""
Write-Host "${Green}${Bold}Installation Complete!${Reset}"
Write-Host "openwebhands is ready to drive browsers for your AI agents."
Write-Host ""
Write-Host "${Bold}Quick Start:${Reset}"
Write-Host "  1. Test installation : ${Cyan}openwebhands ping${Reset}"
Write-Host "  2. Start local daemon: ${Cyan}openwebhands serve${Reset}"
Write-Host "  3. Stdio MCP server  : ${Cyan}openwebhands${Reset} (run with no args inside Claude Code / Cursor)"
Write-Host ""
Write-Host "${Bold}Connect to Your Everyday Browser (like OpenCode Browse):${Reset}"
Write-Host "  Launch Chrome with remote debugging to share your real logins & sessions:"
Write-Host "  ${Yellow}& 'chrome.exe' --remote-debugging-port=9222${Reset}"
Write-Host ""
Write-Host "${Bold}Claude Desktop / Claude Code MCP Config:${Reset}"
Write-Host "  {`"mcpServers`": {`"openwebhands`": {`"command`": `"$($targetExe -replace '\\', '\\')`"}}}"
Write-Host ""
