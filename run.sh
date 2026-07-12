#!/usr/bin/env bash

# Run script for BrahmaAxis 4D Geospatial GIS Platform
set -euo pipefail

# Premium Terminal Colors
CYAN='\033[0;36m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

# Ensure logs directory exists
mkdir -p .logs

# Verify binaries exist
if [ ! -f GISSERVER/gisserver_bin ] || [ ! -f DOCUMENTS/documents_bin ] || [ ! -f MAPMANAGER/mapmanager_bin ]; then
    echo -e "${RED}ERROR: Compiled binaries not found. Please run ./setup.sh first.${NC}"
    exit 1
fi

echo -e "${CYAN}================================================================${NC}"
echo -e "${CYAN}      BRAHMAAXIS 4D GEOSPATIAL PLATFORM - RUN CONTROLLER        ${NC}"
echo -e "${CYAN}================================================================${NC}"

# PIDs list to kill on exit
declare -a PIDS=()

cleanup() {
    echo -e "\n${YELLOW}Terminating all microservices cleanly...${NC}"
    for pid in "${PIDS[@]}"; do
        if kill -0 "$pid" 2>/dev/null; then
            kill "$pid"
        fi
    done
    echo -e "${GREEN}[✔] Clean shutdown completed. Exiting.${NC}"
    exit 0
}

# Trap exit signals
trap cleanup SIGINT SIGTERM EXIT

# Start GISSERVER
echo -e "-> Starting ${CYAN}GISSERVER${NC} on port ${GREEN}7410${NC}..."
cd GISSERVER
./gisserver_bin > ../.logs/gisserver.log 2>&1 &
PIDS+=($!)
cd ..

# Start DOCUMENTS
echo -e "-> Starting ${CYAN}DOCUMENTS${NC} on port ${GREEN}7420${NC}..."
cd DOCUMENTS
./documents_bin > ../.logs/documents.log 2>&1 &
PIDS+=($!)
cd ..

# Start MAPMANAGER
echo -e "-> Starting ${CYAN}MAPMANAGER${NC} on port ${GREEN}7430${NC}..."
cd MAPMANAGER
./mapmanager_bin > ../.logs/mapmanager.log 2>&1 &
PIDS+=($!)
cd ..

# Start FRONTENDCLIENT
echo -e "-> Starting ${CYAN}FRONTENDCLIENT${NC} on port ${GREEN}7440${NC}..."
cd FRONTENDCLIENT
npm run dev > ../.logs/frontendclient.log 2>&1 &
PIDS+=($!)
cd ..

echo -e "${CYAN}================================================================${NC}"
echo -e "${GREEN}ALL SERVICES LAUNCHED SUCCESSFULLY!${NC}"
echo -e "  - GISSERVER:      ${CYAN}http://localhost:7410${NC}"
echo -e "  - DOCUMENTS RAG:  ${CYAN}http://localhost:7420${NC}"
echo -e "  - MAPMANAGER:     ${CYAN}http://localhost:7430${NC}"
echo -e "  - FRONTEND CLIENT: ${YELLOW}http://localhost:7440${NC}"
echo -e "${CYAN}================================================================${NC}"
echo -e "Press [Ctrl+C] to stop all services cleanly."
echo -e "Logs are streaming to: ${CYAN}.logs/${NC}"

# Block wait for children
wait
