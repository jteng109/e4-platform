#!/bin/bash
# Sync test-authelia to remote host

rsync -avz -e "ssh -p 2022" --filter=". .rsync-filter" --max-size=5M ~/work-gl/test-authelia/ usr@100.85.171.17:~/test-authelia/

echo "Sync completed!"
echo ""
echo "For first-time setup on remote host:"
echo "  ssh -p 2022 usr@100.85.171.17"
echo "  cd ~/test-authelia"
echo "  ./setup.sh              # Initialize environment"
echo "  docker-compose up -d    # Start all services"
echo ""
echo "For updates after sync:"
echo "  docker-compose down"
echo "  docker-compose up -d"