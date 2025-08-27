#!/bin/bash
# Initialize Node-RED working directory from default configuration

echo "Initializing Node-RED data directory..."

# Check if nodered-data exists and has content
if [ -d "nodered-data" ] && [ "$(ls -A nodered-data)" ]; then
    echo "Node-RED data directory already exists and contains data."
    read -p "Do you want to reset it from default? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "Keeping existing data."
        exit 0
    fi
    echo "Resetting Node-RED data..."
    rm -rf nodered-data
fi

# Create working directory
mkdir -p nodered-data

# Copy default configuration
echo "Copying default configuration..."
cp -r nodered-default/* nodered-data/
cp nodered-default/.* nodered-data/ 2>/dev/null || true

# Extract cached npm packages if available
if [ -f "nodered-default/node_modules.tar.gz" ]; then
    echo "Extracting cached npm packages..."
    tar xzf nodered-default/node_modules.tar.gz -C nodered-data/ 2>/dev/null || true
fi

# Start Node-RED container
echo "Starting Node-RED container..."
docker-compose up -d nodered

# Wait for container to be ready
echo "Waiting for container to start..."
sleep 5

# Check if packages need to be installed
if [ -f "nodered-default/node_modules.tar.gz" ] && [ -d "nodered-data/node_modules" ]; then
    echo "✅ Using pre-cached npm packages from tarball (instant start)"
elif [ -d "nodered-default/node_modules" ]; then
    echo "✅ Using pre-cached npm packages from directory (instant start)"
elif ! docker exec nodered test -d /data/node_modules/node-red-contrib-influxdb 2>/dev/null; then
    echo "⚠️  No cached packages found. Installing (this takes ~2 minutes)..."
    echo "💡 TIP: Run './cache-npm-packages.sh' to pre-cache packages for instant starts"
    docker exec nodered sh -c "cd /data && npm install --no-save node-red-contrib-influxdb node-red-contrib-postgresql" || true
    echo "Restarting Node-RED to load packages..."
    docker restart nodered
else
    echo "Packages already installed, skipping..."
fi

echo ""
echo "✅ Node-RED is ready!"
echo "📊 InfluxDB token is pre-configured: supersecrettoken123"
echo "🌐 Access at: https://nodered.local.test"
echo ""
if [ ! -d "nodered-default/node_modules" ]; then
    echo "💡 For instant starts next time, run: ./cache-npm-packages.sh"
fi