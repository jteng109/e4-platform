#!/bin/bash
# Alternative: Cache npm packages as a tarball to avoid git pollution

echo "Caching npm packages as tarball..."

# Check if Node-RED is running
if ! docker ps | grep -q nodered; then
    echo "Node-RED container is not running. Starting it..."
    docker-compose up -d nodered
    sleep 5
fi

# Install packages in the container
echo "Installing packages in container..."
docker exec nodered sh -c "cd /data && npm install --no-save node-red-contrib-influxdb node-red-contrib-postgresql"

# Create tarball of node_modules
echo "Creating tarball of node_modules..."
docker exec nodered sh -c "cd /data && tar czf node_modules.tar.gz node_modules package-lock.json"
docker cp nodered:/data/node_modules.tar.gz ./nodered-default/

echo ""
echo "✅ NPM packages cached as tarball!"
echo "File created: nodered-default/node_modules.tar.gz"
echo ""
echo "This tarball will be extracted automatically during init-nodered.sh"
echo "The tarball is much smaller and can be committed to git if desired."

# Show file size
ls -lh nodered-default/node_modules.tar.gz | awk '{print "Tarball size: " $5}'