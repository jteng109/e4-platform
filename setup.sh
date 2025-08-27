#!/bin/bash
# Initial setup script for remote deployment
# This prepares the environment - run docker-compose up -d after this

echo "=== Initial Setup for test-authelia ==="
echo ""

# Check for .env file
if [ ! -f .env ]; then
    echo "ERROR: .env file not found!"
    echo "Please ensure .env was synced from local system."
    exit 1
fi

# Load environment variables
source .env

# Check if user can access Docker
if ! docker info >/dev/null 2>&1; then
    echo "ERROR: Cannot connect to Docker daemon."
    echo ""
    echo "If you're not in the docker group, run:"
    echo "  sudo usermod -aG docker $USER"
    echo "  Then log out and log back in."
    echo ""
    echo "Or run this script with sudo:"
    echo "  sudo ./setup.sh"
    exit 1
fi

echo "1. Creating required volume directories..."
mkdir -p volumes/{grafana,jupyter,lldap,caddy,mosquitto,timescaledb,pgadmin,influxdb,nodered}/{data,config,log}
mkdir -p nodered-data

echo "2. Setting executable permissions on scripts..."
chmod +x *.sh 2>/dev/null

echo "3. Setting up Node-RED data directory..."
# Copy Node-RED flows configuration
if [ -f "nodered-default/flows.json" ]; then
    echo "   Copying Node-RED flows configuration..."
    cp nodered-default/flows.json nodered-data/
fi

# Extract cached Node-RED packages
if [ -f "nodered-default/node_modules.tar.gz" ]; then
    echo "   Extracting cached Node-RED npm packages..."
    tar xzf nodered-default/node_modules.tar.gz -C nodered-data/
    echo "   Node-RED packages extracted successfully"
else
    echo "   WARNING: nodered-default/node_modules.tar.gz not found"
    echo "   Node-RED will be missing required nodes (influxdb, postgresql)"
fi

echo "4. Creating docker network if needed..."
docker network create authelia-net 2>/dev/null || true

echo "5. Pulling docker images (this may take a while)..."
docker-compose pull

echo "6. Initializing database schemas..."
# Start only the databases temporarily for initialization
docker-compose up -d timescaledb
echo "   Waiting for TimescaleDB to be ready..."
sleep 15

# Initialize TimescaleDB tables for Node-RED
echo "   Creating TimescaleDB tables for Node-RED..."
docker-compose exec -T timescaledb psql -U ${POSTGRES_USER:-nodered} -d ${POSTGRES_DB:-nodered_db} <<EOF 2>/dev/null
CREATE TABLE IF NOT EXISTS events (
    time TIMESTAMPTZ NOT NULL,
    event_type VARCHAR(50),
    message TEXT,
    metadata JSONB
);

SELECT create_hypertable('events', 'time', if_not_exists => TRUE);

CREATE TABLE IF NOT EXISTS metrics (
    time TIMESTAMPTZ NOT NULL,
    metric_name VARCHAR(50),
    value DOUBLE PRECISION,
    tags JSONB
);

SELECT create_hypertable('metrics', 'time', if_not_exists => TRUE);

GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO ${POSTGRES_USER:-nodered};
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO ${POSTGRES_USER:-nodered};
EOF

if [ $? -eq 0 ]; then
    echo "   Database tables created successfully"
else
    echo "   Note: Database tables may already exist (this is normal)"
fi

# Stop the database after initialization
echo "7. Shutting down temporary services..."
docker-compose down

echo ""
echo "=== Setup Complete! ==="
echo ""
echo "Environment is ready. Now run:"
echo "  docker-compose up -d"
echo ""
echo "Services will be available at:"
echo "  - Authelia:  https://auth.${FULL_DOMAIN}"
echo "  - Node-RED:  https://nodered.${FULL_DOMAIN}"
echo "  - Grafana:   https://grafana.${FULL_DOMAIN}"
echo "  - InfluxDB:  https://influxdb.${FULL_DOMAIN}"
echo "  - PgAdmin:   https://pgadmin.${FULL_DOMAIN}"
echo "  - LLDAP:     https://lldap.${FULL_DOMAIN}"
echo ""
echo "Default credentials:"
echo "  - LLDAP: admin / ${LLDAP_ADMIN_PASSWORD}"
echo "  - Grafana: admin / admin (will prompt to change)"
echo "  - InfluxDB: ${DOCKER_INFLUXDB_INIT_USERNAME} / ${DOCKER_INFLUXDB_INIT_PASSWORD}"