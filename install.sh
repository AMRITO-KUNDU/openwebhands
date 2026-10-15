#!/bin/bash
# agentbrowser One-Click Installer
# Works on: Linux, macOS, Windows (WSL/WSL2)
# This script automates the setup of agentbrowser

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Detect OS
OS=""
case "$(uname -s)" in
    Linux*)     OS=linux ;;
    Darwin*)    OS=mac ;;
    CYGWIN*|MINGW32*|MSYS*|MINGW*) OS=windows ;;
    *)          OS=unknown ;;
esac

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  agentbrowser One-Click Installer    ${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Check if running as root
if [ "$EUID" -eq 0 ]; then
    echo -e "${RED}❌ Please do not run as root. Use a regular user.${NC}"
    exit 1
fi

# Function to check if a command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Function to install a package
install_package() {
    local pkg=$1
    echo -e "${YELLOW}📦 Installing $pkg...${NC}"
    
    if command_exists brew && [ "$OS" = "mac" ]; then
        brew install "$pkg"
    elif command_exists apt-get; then
        sudo apt-get install -y "$pkg"
    elif command_exists yum; then
        sudo yum install -y "$pkg"
    elif command_exists dnf; then
        sudo dnf install -y "$pkg"
    elif command_exists zypper; then
        sudo zypper install -y "$pkg"
    elif command_exists apk; then
        sudo apk add "$pkg"
    elif command_exists pacman; then
        sudo pacman -Sy --noconfirm "$pkg"
    else
        echo -e "${RED}❌ Could not find package manager. Please install $pkg manually.${NC}"
        exit 1
    fi
}

# Function to check Go version
check_go_version() {
    local required="1.27.2"
    if ! command_exists go; then
        return 1
    fi
    
    local version
    version=$(go version | awk '{print $3}' | sed 's/go//')
    
    if [ "$OS" = "mac" ]; then
        version=$(go version | awk '{print $3}' | sed 's/go//' | sed 's/arm64//' | sed 's/amd64//')
    fi
    
    if [ "$OS" = "windows" ]; then
        version=$(go version | awk '{print $3}' | sed 's/go//' | tr -d '[:alpha:]')
    fi
    
    if [ "$(printf '%s\n' "$required" "$version" | sort -V | head -n1)" = "$required" ]; then
        echo "$version"
        return 0
    else
        return 1
    fi
}

# Check for Go
echo -e "${YELLOW}🔍 Checking Go installation...${NC}"
if ! check_go_version >/dev/null 2>&1; then
    echo -e "${RED}❌ Go is not installed or version < 1.27.2${NC}"
    echo -e "${YELLOW}📥 Downloading Go...${NC}"
    
    # Download and install Go
    if [ "$OS" = "windows" ]; then
        # Windows - use chocolatey or download directly
        if command_exists choco; then
            choco install golang -y --version=1.27.2
        else
            echo "Please install Go from https://go.dev/dl/"
            exit 1
        fi
    else
        # Linux/macOS
        ARCH=$(uname -m)
        if [ "$ARCH" = "x86_64" ]; then ARCH="amd64"; fi
        if [ "$ARCH" = "aarch64" ]; then ARCH="arm64"; fi
        
        OS_LOWER=$(uname | tr '[:upper:]' '[:lower:]')
        wget https://go.dev/dl/go1.27.2.${OS_LOWER}-${ARCH}.tar.gz -O /tmp/go.tar.gz
        sudo rm -rf /usr/local/go
        sudo tar -C /usr/local -xzf /tmp/go.tar.gz
        rm /tmp/go.tar.gz
        
        # Add Go to PATH
        echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
        echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.zshrc
        export PATH=$PATH:/usr/local/go/bin
    fi
    
    # Verify installation
    if ! check_go_version >/dev/null 2>&1; then
        echo -e "${RED}❌ Go installation failed. Please install manually from https://go.dev/dl/${NC}"
        exit 1
    fi
    
    echo -e "${GREEN}✅ Go installed successfully${NC}"
else
    version=$(check_go_version)
    echo -e "${GREEN}✅ Go $version is installed${NC}"
fi

# Check for Git
echo -e "${YELLOW}🔍 Checking Git installation...${NC}"
if ! command_exists git; then
    echo -e "${YELLOW}📥 Installing Git...${NC}"
    install_package git
    
    if ! command_exists git; then
        echo -e "${RED}❌ Git installation failed. Please install manually.${NC}"
        exit 1
    fi
    
    echo -e "${GREEN}✅ Git installed successfully${NC}"
else
    echo -e "${GREEN}✅ Git is already installed${NC}"
fi

# Check for Python (optional but recommended)
echo -e "${YELLOW}🔍 Checking Python installation...${NC}"
if ! command_exists python3; then
    echo -e "${YELLOW}📥 Installing Python...${NC}"
    install_package python3
    
    if ! command_exists python3; then
        echo -e "${YELLOW}⚠️  Python installation failed. Python SDK will not be available.${NC}"
    else
        echo -e "${GREEN}✅ Python installed successfully${NC}"
    fi
else
    python_version=$(python3 --version 2>&1 | awk '{print $2}')
    echo -e "${GREEN}✅ Python $python_version is installed${NC}"
    
    # Check pip
    if ! command_exists pip3; then
        echo -e "${YELLOW}📥 Installing pip...${NC}"
        python3 -m ensurepip --upgrade
        echo -e "${GREEN}✅ pip installed successfully${NC}"
    fi
fi

# Clone or update the repository
echo ""
echo -e "${YELLOW}📥 Setting up agentbrowser...${NC}"

REPO_DIR="$HOME/agentbrowser"

if [ -d "$REPO_DIR" ]; then
    echo -e "${YELLOW}⚠️  agentbrowser directory already exists. Pulling latest changes...${NC}"
    cd "$REPO_DIR"
    git pull origin master
else
    echo -e "${YELLOW}📤 Cloning repository...${NC}"
    git clone https://github.com/AMRITO-KUNDU/agentbrowser.git "$REPO_DIR"
    cd "$REPO_DIR"
fi

# Build the project
echo ""
echo -e "${YELLOW}🔨 Building agentbrowser...${NC}"

# Set GOPATH if not set
export GOPATH="$HOME/go"
export PATH="$PATH:$GOPATH/bin"

# Initialize Go workspace
if [ ! -f go.work ]; then
    go work init ./kernel ./contracts ./plugins/* ./apps/cli
fi

# Sync dependencies
go work sync

# Build the binary
echo -e "${YELLOW}   Compiling...${NC}"
go build -o agentbrowser ./apps/cli

if [ -f agentbrowser ]; then
    echo -e "${GREEN}✅ agentbrowser built successfully!${NC}"
else
    echo -e "${RED}❌ Build failed. Check the error messages above.${NC}"
    exit 1
fi

# Install Python SDK (if Python is available)
if command_exists python3; then
    echo ""
    echo -e "${YELLOW}🐍 Installing Python SDK...${NC}"
    
    cd sdk/python
    pip3 install -e .
    cd ../..
    
    if python3 -c "import sys; sys.path.insert(0, 'sdk/python'); from agentbrowser import BrowserClient; print('OK')" 2>/dev/null; then
        echo -e "${GREEN}✅ Python SDK installed successfully!${NC}"
    else
        echo -e "${YELLOW}⚠️  Python SDK installation may have failed. You can install it manually later.${NC}"
    fi
fi

# Create desktop shortcut (Linux/macOS)
if [ "$OS" != "windows" ]; then
    echo ""
    echo -e "${YELLOW}🖥️  Creating desktop shortcut...${NC}"
    
    DESKTOP_DIR="$HOME/Desktop"
    SHORTCUT="$DESKTOP_DIR/agentbrowser.desktop"
    
    cat > "$SHORTCUT" << 'EOF'
[Desktop Entry]
Version=1.0
Type=Application
Name=agentbrowser
Comment=Browser Automation Framework for AI Agents
Exec=/bin/bash -c "cd $REPO_DIR && ./agentbrowser"
Icon=$REPO_DIR/docs/logo.png
Terminal=true
Categories=Development;Utility;
EOF
    
    chmod +x "$SHORTCUT"
    echo -e "${GREEN}✅ Desktop shortcut created at $SHORTCUT${NC}"
fi

# Final instructions
echo ""
echo -e "${BLUE}========================================${NC}"
echo -e "${GREEN}✅ Installation Complete!${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""
echo -e "${YELLOW}To start agentbrowser:${NC}"
echo "  cd $REPO_DIR"
echo "  ./agentbrowser"
echo ""
echo -e "${YELLOW}To run the example:${NC}"
echo "  cd $REPO_DIR"
echo "  python examples/login.py"
echo ""
echo -e "${YELLOW}Documentation:${NC}"
echo "  Full documentation: file://$REPO_DIR/README.md"
echo "  Architecture: file://$REPO_DIR/docs/ARCHITECTURE.md"
echo "  Production Guide: file://$REPO_DIR/docs/PRODUCTION.md"
echo "  API Reference: file://$REPO_DIR/docs/API.md"
echo ""
echo -e "${YELLOW}Next Steps:${NC}"
echo "  1. Test MCP connection (see README)"
echo "  2. Try the Python SDK example"
echo "  3. Explore the architecture documentation"
echo "  4. Review production deployment guide"
echo ""
echo -e "${BLUE}========================================${NC}"
