<#
.SYNOPSIS
    agentbrowser One-Click Installer for Windows
.DESCRIPTION
    This PowerShell script automates the setup of agentbrowser on Windows.
    It installs prerequisites, clones the repository, and builds the project.
.NOTES
    File Name      : install.ps1
    Prerequisite   : PowerShell 5.1 or later
    Run as Administrator: Not required, but recommended
#>

param (
    [switch]$SkipPrerequisites,
    [switch]$ForceReinstall
)

# Colors
$Reset = "`e[0m"
$Red = "`e[91m"
$Green = "`e[92m"
$Yellow = "`e[93m"
$Blue = "`e[94m"
$Cyan = "`e[96m"

# Check if running as administrator
if (([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole] "Administrator")) {
    Write-Host "$Red❌ Please do not run as Administrator. Use a regular user account.$Reset" -ForegroundColor Red
    exit 1
}

Write-Host "$Blue========================================$Reset" -ForegroundColor Blue
Write-Host "$Blue  agentbrowser One-Click Installer    $Reset" -ForegroundColor Blue
Write-Host "$Blue========================================$Reset" -ForegroundColor Blue
Write-Host "`n"

# Function to check if a command is available
function Test-CommandAvailable {
    param($Command)
    try {
        Get-Command $Command -ErrorAction Stop | Out-Null
        return $true
    } catch {
        return $false
    }
}

# Function to install Chocolatey (if not installed)
function Install-Chocolatey {
    if (-not (Test-CommandAvailable choco)) {
        Write-Host "$Yellow📥 Installing Chocolatey...$Reset" -ForegroundColor Yellow
        Set-ExecutionPolicy Bypass -Scope Process -Force
        [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor 3072
        Invoke-Expression ((New-Object System.Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1'))
        
        # Refresh environment
        $env:Path = [System.Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path", "User")
        
        if (-not (Test-CommandAvailable choco)) {
            Write-Host "$Red❌ Chocolatey installation failed. Please install manually from https://chocolatey.org/$Reset" -ForegroundColor Red
            exit 1
        }
        
        Write-Host "$Green✅ Chocolatey installed successfully$Reset" -ForegroundColor Green
    }
}

# Function to install a package using Chocolatey
function Install-Package {
    param($PackageName)
    Write-Host "$Yellow📦 Installing $PackageName...$Reset" -ForegroundColor Yellow
    choco install $PackageName -y --no-progress
    if (-not (Test-CommandAvailable $PackageName.Split(' ')[0])) {
        Write-Host "$Red❌ $PackageName installation failed. Please install manually.$Reset" -ForegroundColor Red
        exit 1
    }
    Write-Host "$Green✅ $PackageName installed successfully$Reset" -ForegroundColor Green
}

# Function to check Go version
function Test-GoVersion {
    param($RequiredVersion = "1.27.2")
    try {
        $goVersion = go version 2>$null
        if ($goVersion -match "go(\d+\.\d+\.\d+)") {
            $version = $matches[1]
            if ([version]$version -ge [version]$RequiredVersion) {
                return $true
            }
        }
        return $false
    } catch {
        return $false
    }
}

# Main installation
Write-Host "$Yellow🔍 Checking prerequisites...$Reset" -ForegroundColor Yellow

# Install Chocolatey first
Install-Chocolatey

# Check and install Go
if (-not (Test-CommandAvailable go) -or -not (Test-GoVersion)) {
    Write-Host "$Red❌ Go is not installed or version < 1.27.2$Reset" -ForegroundColor Red
    Write-Host "$Yellow📥 Installing Go...$Reset" -ForegroundColor Yellow
    Install-Package golang --version=1.27.2
    
    # Refresh PATH
    $env:Path = [System.Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path", "User")
    
    if (-not (Test-CommandAvailable go) -or -not (Test-GoVersion)) {
        Write-Host "$Red❌ Go installation failed. Please install manually from https://go.dev/dl/$Reset" -ForegroundColor Red
        exit 1
    }
    
    Write-Host "$Green✅ Go installed successfully$Reset" -ForegroundColor Green
} else {
    $goVersion = (go version 2>$null) -replace "go", ""
    Write-Host "$Green✅ Go $goVersion is installed$Reset" -ForegroundColor Green
}

# Check and install Git
if (-not (Test-CommandAvailable git)) {
    Write-Host "$Yellow📥 Installing Git...$Reset" -ForegroundColor Yellow
    Install-Package git
    Write-Host "$Green✅ Git installed successfully$Reset" -ForegroundColor Green
} else {
    Write-Host "$Green✅ Git is already installed$Reset" -ForegroundColor Green
}

# Check and install Python (optional)
$pythonInstalled = $false
if (Test-CommandAvailable python) {
    $pythonVersion = python --version 2>$null
    Write-Host "$Green✅ Python $pythonVersion is installed$Reset" -ForegroundColor Green
    $pythonInstalled = $true
} elseif (Test-CommandAvailable python3) {
    $pythonVersion = python3 --version 2>$null
    Write-Host "$Green✅ Python $pythonVersion is installed$Reset" -ForegroundColor Green
    $pythonInstalled = $true
} else {
    Write-Host "$Yellow📥 Installing Python...$Reset" -ForegroundColor Yellow
    Install-Package python --version=3.11
    if (Test-CommandAvailable python -or Test-CommandAvailable python3) {
        Write-Host "$Green✅ Python installed successfully$Reset" -ForegroundColor Green
        $pythonInstalled = $true
    } else {
        Write-Host "$Yellow⚠️  Python installation may have failed. Python SDK will not be available.$Reset" -ForegroundColor Yellow
    }
}

# Clone or update repository
Write-Host "`n$Yellow📥 Setting up agentbrowser...$Reset" -ForegroundColor Yellow

$repoDir = "$env:USERPROFILE\agentbrowser"

if (Test-Path $repoDir) {
    Write-Host "$Yellow⚠️  agentbrowser directory already exists. Pulling latest changes...$Reset" -ForegroundColor Yellow
    Set-Location $repoDir
    git pull origin master
} else {
    Write-Host "$Yellow📤 Cloning repository...$Reset" -ForegroundColor Yellow
    git clone https://github.com/AMRITO-KUNDU/agentbrowser.git $repoDir
    Set-Location $repoDir
}

# Build the project
Write-Host "`n$Yellow🔨 Building agentbrowser...$Reset" -ForegroundColor Yellow

# Set GOPATH
$env:GOPATH = "$env:USERPROFILE\go"
$env:Path += ";$env:USERPROFILE\go\bin"

# Initialize Go workspace
if (-not (Test-Path go.work)) {
    go work init ./kernel ./contracts ./plugins/* ./apps/cli
}

# Sync dependencies
go work sync

# Build the binary
Write-Host "$Yellow   Compiling...$Reset" -ForegroundColor Yellow
try {
    go build -o agentbrowser ./apps/cli
    if (Test-Path .\agentbrowser) {
        Write-Host "$Green✅ agentbrowser built successfully!$Reset" -ForegroundColor Green
    } else {
        Write-Host "$Red❌ Build failed. Check the error messages above.$Reset" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "$Red❌ Build failed: $_$Reset" -ForegroundColor Red
    exit 1
}

# Install Python SDK
if ($pythonInstalled) {
    Write-Host "`n$Yellow🐍 Installing Python SDK...$Reset" -ForegroundColor Yellow
    Set-Location sdk\python
    try {
        python -m pip install -e .
        Write-Host "$Green✅ Python SDK installed successfully!$Reset" -ForegroundColor Green
    } catch {
        Write-Host "$Yellow⚠️  Python SDK installation may have failed. You can install it manually later.$Reset" -ForegroundColor Yellow
    }
    Set-Location ..\..
}

# Create desktop shortcut
Write-Host "`n$Yellow🖥️  Creating desktop shortcut...$Reset" -ForegroundColor Yellow
$desktopPath = [Environment]::GetFolderPath("Desktop")
$shortcutPath = Join-Path $desktopPath "agentbrowser.lnk"

try {
    $WshShell = New-Object -ComObject WScript.Shell
    $Shortcut = $WshShell.CreateShortcut($shortcutPath)
    $Shortcut.TargetPath = "powershell.exe"
    $Shortcut.Arguments = "-NoExit -Command `"cd '$repoDir'; .\agentbrowser`""
    $Shortcut.WorkingDirectory = $repoDir
    $Shortcut.Description = "Browser Automation Framework for AI Agents"
    $Shortcut.Save()
    Write-Host "$Green✅ Desktop shortcut created at $shortcutPath$Reset" -ForegroundColor Green
} catch {
    Write-Host "$Yellow⚠️  Could not create desktop shortcut. Manual shortcut may be needed.$Reset" -ForegroundColor Yellow
}

# Final instructions
Write-Host "`n$Blue========================================$Reset" -ForegroundColor Blue
Write-Host "$Green✅ Installation Complete!$Reset" -ForegroundColor Green
Write-Host "$Blue========================================$Reset" -ForegroundColor Blue
Write-Host "`n"
Write-Host "$Yellow To start agentbrowser:$Reset" -ForegroundColor Yellow
Write-Host "  cd $repoDir"
Write-Host "  .\agentbrowser"
Write-Host "`n"
Write-Host "$Yellow To run the example:$Reset" -ForegroundColor Yellow
Write-Host "  cd $repoDir"
Write-Host "  python examples\login.py"
Write-Host "`n"
Write-Host "$Yellow Documentation:$Reset" -ForegroundColor Yellow
Write-Host "  Full documentation: $repoDir\README.md"
Write-Host "  Architecture: $repoDir\docs\ARCHITECTURE.md"
Write-Host "  Production Guide: $repoDir\docs\PRODUCTION.md"
Write-Host "  API Reference: $repoDir\docs\API.md"
Write-Host "`n"
Write-Host "$Yellow Next Steps:$Reset" -ForegroundColor Yellow
Write-Host "  1. Test MCP connection (see README)"
Write-Host "  2. Try the Python SDK example"
Write-Host "  3. Explore the architecture documentation"
Write-Host "  4. Review production deployment guide"
Write-Host "`n"
Write-Host "$Blue========================================$Reset" -ForegroundColor Blue
