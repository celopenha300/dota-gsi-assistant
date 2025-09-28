#!/bin/bash

# Build script simples para Dota 2 GSI Server
# Foca nas plataformas principais

set -e

PROJECT_NAME="dota-gsi-server"
BUILD_DIR="builds"
CMD_PATH="./cmd/server"

# Cores
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}🚀 Building ${PROJECT_NAME}...${NC}"

# Criar diretório
mkdir -p ${BUILD_DIR}

# Linux AMD64 (atual)
echo -e "${YELLOW}📦 Building for Linux AMD64...${NC}"
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ${BUILD_DIR}/${PROJECT_NAME}-linux-amd64 ${CMD_PATH}
echo -e "${GREEN}✅ Linux executável (sem extensão)${NC}"

# Windows AMD64  
echo -e "${YELLOW}📦 Building for Windows AMD64...${NC}"
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ${BUILD_DIR}/${PROJECT_NAME}-windows-amd64.exe ${CMD_PATH}
echo -e "${GREEN}✅ Windows executável (.exe)${NC}"

# macOS AMD64
echo -e "${YELLOW}📦 Building for macOS AMD64...${NC}"
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o ${BUILD_DIR}/${PROJECT_NAME}-macos-amd64 ${CMD_PATH}
echo -e "${GREEN}✅ macOS executável (sem extensão)${NC}"

# Simulador
echo -e "${YELLOW}📦 Building simulator...${NC}"
go build -ldflags="-s -w" -o ${BUILD_DIR}/gsi-simulator ./test/simulator/gsi_simulator.go
echo -e "${GREEN}✅ Simulator${NC}"

echo ""
echo -e "${GREEN}📁 Arquivos gerados:${NC}"
ls -lah ${BUILD_DIR}/ | grep -E "\.(exe)?$|simulator"

echo ""
echo -e "${BLUE}📋 Resumo das extensões:${NC}"
echo "• Linux: SEM extensão (ELF binary)"
echo "• Windows: .exe (PE32+ executable)"  
echo "• macOS: SEM extensão (Mach-O binary)"

echo ""
echo -e "${BLUE}🚀 Como executar:${NC}"
echo "# No Linux:"
echo "./builds/${PROJECT_NAME}-linux-amd64"
echo ""
echo "# No Windows:"
echo "./builds/${PROJECT_NAME}-windows-amd64.exe"
echo ""
echo "# No macOS:"
echo "./builds/${PROJECT_NAME}-macos-amd64"

echo ""
echo -e "${GREEN}✅ Build concluído!${NC}"
