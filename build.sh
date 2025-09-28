#!/bin/bash

# Build script para Dota 2 GSI Server
# Gera executáveis para múltiplas plataformas

set -e

PROJECT_NAME="dota-gsi-server"
BUILD_DIR="builds"
CMD_PATH="./cmd/server"

# Cores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🚀 Building ${PROJECT_NAME} for multiple platforms...${NC}"

# Criar diretório de builds
mkdir -p ${BUILD_DIR}

# Função para buildar
build_for_platform() {
    local goos=$1
    local goarch=$2
    local ext=$3
    local platform_name="${goos}-${goarch}"
    local output_name="${PROJECT_NAME}-${platform_name}${ext}"
    
    echo -e "${YELLOW}📦 Building for ${platform_name}...${NC}"
    
    GOOS=${goos} GOARCH=${goarch} go build \
        -ldflags="-s -w -X main.version=$(git describe --tags --always 2>/dev/null || echo 'dev')" \
        -o ${BUILD_DIR}/${output_name} \
        ${CMD_PATH}
    
    if [ $? -eq 0 ]; then
        local size=$(du -h ${BUILD_DIR}/${output_name} | cut -f1)
        echo -e "${GREEN}✅ ${output_name} (${size})${NC}"
    else
        echo -e "${RED}❌ Failed to build ${output_name}${NC}"
        return 1
    fi
}

# Builds para diferentes plataformas
echo -e "${BLUE}Building executables...${NC}"

# Linux
build_for_platform "linux" "amd64" ""
build_for_platform "linux" "arm64" ""

# Windows  
build_for_platform "windows" "amd64" ".exe"
build_for_platform "windows" "arm64" ".exe"

# macOS
build_for_platform "darwin" "amd64" ""
build_for_platform "darwin" "arm64" ""

# Build do simulador também
echo -e "${YELLOW}📦 Building simulator...${NC}"
go build -ldflags="-s -w" -o ${BUILD_DIR}/gsi-simulator ./test/simulator/gsi_simulator.go
echo -e "${GREEN}✅ gsi-simulator${NC}"

echo ""
echo -e "${GREEN}🎉 Build completed! Files in ${BUILD_DIR}/:${NC}"
ls -lah ${BUILD_DIR}/ | grep -v "^d"

echo ""
echo -e "${BLUE}📋 Platform details:${NC}"
echo "• Linux AMD64: Executável sem extensão (ELF)"
echo "• Windows AMD64: Executável .exe (PE32+)"  
echo "• macOS AMD64: Executável sem extensão (Mach-O Intel)"
echo "• macOS ARM64: Executável sem extensão (Mach-O Apple Silicon)"

echo ""
echo -e "${BLUE}🚀 Usage examples:${NC}"
echo "# Linux:"
echo "./builds/${PROJECT_NAME}-linux-amd64"
echo ""
echo "# Windows:"
echo "./builds/${PROJECT_NAME}-windows-amd64.exe"
echo ""
echo "# macOS:"
echo "./builds/${PROJECT_NAME}-darwin-amd64"

echo ""
echo -e "${GREEN}✅ All builds completed successfully!${NC}"
