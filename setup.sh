#!/usr/bin/env bash

# Setup script for BrahmaAxis 4D Geospatial GIS Platform
set -euo pipefail

# Premium Terminal Colors
CYAN='\033[0;36m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${CYAN}================================================================${NC}"
echo -e "${CYAN}      BRAHMAAXIS 4D GEOSPATIAL PLATFORM - BOOTSTRAP SETUP       ${NC}"
echo -e "${CYAN}================================================================${NC}"

# Check Go and prepend candidate paths if needed
if ! command -v go &> /dev/null; then
    for candidate in "/home/aman/go/bin" "/usr/local/go/bin"; do
        if [ -x "$candidate/go" ]; then
            export PATH="$candidate:$PATH"
            break
        fi
    done
fi

if ! command -v go &> /dev/null; then
    echo -e "${RED}ERROR: Go is not installed. Please install Go (1.21+) to build backends.${NC}"
    exit 1
fi
GO_VERSION=$(go version | awk '{print $3}')
echo -e "${GREEN}[✔] Go Detected: ${GO_VERSION}${NC}"

# Check Node & NPM
if ! command -v node &> /dev/null || ! command -v npm &> /dev/null; then
    echo -e "${RED}ERROR: Node.js/NPM is not installed. Please install Node.js (18+) to run frontend.${NC}"
    exit 1
fi
NODE_VERSION=$(node -v)
echo -e "${GREEN}[✔] Node.js Detected: ${NODE_VERSION}${NC}"

# Check Docker status
if command -v docker &> /dev/null; then
    if docker ps &> /dev/null; then
        echo -e "${GREEN}[✔] Docker daemon is running and accessible.${NC}"
    else
        echo -e "${YELLOW}[!] Docker command exists, but daemon permission denied or offline.${NC}"
        echo -e "${YELLOW}    Microservices will run in secure local SQLite/in-memory fallback modes.${NC}"
    fi
else
    echo -e "${YELLOW}[!] Docker not found. Services will start in SQLite/in-memory fallback modes.${NC}"
fi

echo -e "\n${CYAN}Step 1: Compiling Go Microservices...${NC}"

# Compile GISSERVER
echo -e "-> Building ${CYAN}GISSERVER${NC}..."
cd GISSERVER
go build -o gisserver_bin main.go
echo -e "   ${GREEN}[✔] GISSERVER Compiled Successfully.${NC}"
cd ..

# Compile DOCUMENTS
echo -e "-> Building ${CYAN}DOCUMENTS${NC}..."
cd DOCUMENTS
go build -o documents_bin main.go
echo -e "   ${GREEN}[✔] DOCUMENTS Compiled Successfully.${NC}"
cd ..

# Compile MAPMANAGER
echo -e "-> Building ${CYAN}MAPMANAGER${NC}..."
cd MAPMANAGER
go build -o mapmanager_bin main.go
echo -e "   ${GREEN}[✔] MAPMANAGER Compiled Successfully.${NC}"
cd ..

echo -e "\n${CYAN}Step 2: Installing Frontend Dependencies...${NC}"
cd FRONTENDCLIENT
echo -e "-> Installing ${CYAN}FRONTENDCLIENT${NC} node packages..."
npm install
echo -e "   ${GREEN}[✔] Frontend packages installed.${NC}"
cd ..

echo -e "${CYAN}================================================================${NC}"
echo -e "${GREEN}SUCCESS: Setup completed successfully!${NC}"
echo -e "To launch the entire platform, run: ${YELLOW}./run.sh${NC}"
echo -e "${CYAN}================================================================${NC}"
