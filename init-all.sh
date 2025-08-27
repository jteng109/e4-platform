#!/bin/bash

# Centralized initialization script for all services
# This script ensures all containers are properly configured and initialized

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Functions for colored output
log_info() { echo -e "${GREEN}[INFO]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error() { echo -e "${RED}[ERROR]${NC} $1"; }

# Check if docker-compose is running
check_services() {
    log_info "Checking docker services..."
    docker-compose ps
}

# Initialize TimescaleDB tables
init_timescaledb() {
    log_info "Initializing TimescaleDB..."
    
    # Wait for TimescaleDB to be healthy
    local max_attempts=30
    local attempt=0
    
    while [ $attempt -lt $max_attempts ]; do
        if docker exec timescaledb pg_isready -U nodered &>/dev/null; then
            log_info "TimescaleDB is ready"
            break
        fi
        attempt=$((attempt + 1))
        echo -n "."
        sleep 2
    done
    
    if [ $attempt -eq $max_attempts ]; then
        log_error "TimescaleDB failed to become ready"
        return 1
    fi
    
    # Create events table if not exists with all required columns
    log_info "Creating database tables..."
    docker exec timescaledb psql -U nodered -d nodered_db -c "
        CREATE TABLE IF NOT EXISTS events (
            time TIMESTAMPTZ NOT NULL,
            event_type TEXT,
            event_source TEXT,
            endpoint TEXT,
            method TEXT,
            query_params JSONB,
            payload JSONB,
            metadata JSONB,
            ip_address TEXT,
            cpu_usage DOUBLE PRECISION,
            memory_usage DOUBLE PRECISION,
            temperature DOUBLE PRECISION,
            status TEXT
        );
    " 2>/dev/null || log_warn "Events table might already exist"
    
    # Create hypertable
    docker exec timescaledb psql -U nodered -d nodered_db -c "
        SELECT create_hypertable('events', 'time', if_not_exists => TRUE);
    " 2>/dev/null || log_warn "Hypertable might already exist"
    
    # Create indexes
    docker exec timescaledb psql -U nodered -d nodered_db -c "
        CREATE INDEX IF NOT EXISTS idx_events_event_type ON events (event_type);
        CREATE INDEX IF NOT EXISTS idx_events_time_desc ON events (time DESC);
        CREATE INDEX IF NOT EXISTS idx_events_event_source ON events (event_source);
    " 2>/dev/null || log_warn "Indexes might already exist"
    
    
    log_info "TimescaleDB initialization complete"
}

# Initialize InfluxDB
init_influxdb() {
    log_info "Checking InfluxDB..."
    
    # Wait for InfluxDB to be healthy
    local max_attempts=30
    local attempt=0
    
    while [ $attempt -lt $max_attempts ]; do
        if docker exec influxdb influx ping &>/dev/null; then
            log_info "InfluxDB is ready"
            break
        fi
        attempt=$((attempt + 1))
        echo -n "."
        sleep 2
    done
    
    if [ $attempt -eq $max_attempts ]; then
        log_error "InfluxDB failed to become ready"
        return 1
    fi
    
    # InfluxDB 2.x is already initialized via environment variables
    log_info "InfluxDB initialization complete (configured via environment)"
}

# Initialize pgAdmin servers for all users
init_pgadmin() {
    log_info "Initializing pgAdmin..."
    
    # Wait for pgAdmin to be ready
    local max_attempts=30
    local attempt=0
    
    while [ $attempt -lt $max_attempts ]; do
        if docker exec pgadmin test -f /var/lib/pgadmin/pgadmin4.db &>/dev/null; then
            log_info "pgAdmin database is ready"
            break
        fi
        attempt=$((attempt + 1))
        echo -n "."
        sleep 2
    done
    
    if [ $attempt -eq $max_attempts ]; then
        log_error "pgAdmin failed to become ready"
        return 1
    fi
    
    # Import servers for all users
    log_info "Importing servers for pgAdmin users..."
    docker exec pgadmin python3 << 'EOF'
import json
import sqlite3
import sys

db_path = '/var/lib/pgadmin/pgadmin4.db'
servers_json_path = '/pgadmin4/servers.json'

# Read servers configuration
with open(servers_json_path, 'r') as f:
    servers_config = json.load(f)

# Connect to database
conn = sqlite3.connect(db_path)
cursor = conn.cursor()

# Get all users
cursor.execute("SELECT id, email FROM user")
users = cursor.fetchall()

for user_id, email in users:
    print(f"Checking user: {email}")
    
    # Check if user already has servers
    cursor.execute("SELECT COUNT(*) FROM server WHERE user_id = ?", (user_id,))
    if cursor.fetchone()[0] > 0:
        print(f"  User already has servers")
        continue
    
    # Ensure "Servers" group exists
    cursor.execute("SELECT id FROM servergroup WHERE user_id = ? AND name = ?", 
                  (user_id, 'Servers'))
    group = cursor.fetchone()
    
    if not group:
        cursor.execute("INSERT INTO servergroup (user_id, name) VALUES (?, ?)",
                     (user_id, 'Servers'))
        group_id = cursor.lastrowid
    else:
        group_id = group[0]
    
    # Add each server
    for server_key, server in servers_config.get('Servers', {}).items():
        connection_params = json.dumps({
            'sslmode': server.get('SSLMode', 'prefer'),
            'connect_timeout': 10
        })
        
        cursor.execute("""
            INSERT INTO server (
                user_id, servergroup_id, name, host, port,
                maintenance_db, username, save_password, connection_params
            ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
        """, (
            user_id, group_id,
            server['Name'],
            server['Host'],
            server['Port'],
            server['MaintenanceDB'],
            server['Username'],
            0,  # Don't save password
            connection_params
        ))
        print(f"  Added server: {server['Name']}")

conn.commit()
conn.close()
print("Server import completed")
EOF
    
    log_info "pgAdmin initialization complete"
}

# Initialize Node-RED
init_nodered() {
    log_info "Initializing Node-RED..."
    
    # Check if data directory exists
    if [ ! -d "nodered-data" ] || [ ! "$(ls -A nodered-data)" ]; then
        log_info "Creating Node-RED data directory..."
        mkdir -p nodered-data
        
        # Copy default configuration if available
        if [ -d "nodered-default" ]; then
            cp -r nodered-default/* nodered-data/ 2>/dev/null || true
            cp nodered-default/.* nodered-data/ 2>/dev/null || true
        fi
        
        # Extract cached packages if available
        if [ -f "nodered-default/node_modules.tar.gz" ]; then
            log_info "Extracting cached npm packages..."
            tar xzf nodered-default/node_modules.tar.gz -C nodered-data/
        fi
    fi
    
    # Check if Node-RED needs npm packages
    if ! docker exec nodered test -d /data/node_modules/node-red-contrib-influxdb 2>/dev/null; then
        log_info "Installing Node-RED packages..."
        docker exec nodered sh -c "cd /data && npm install --no-save node-red-contrib-influxdb node-red-contrib-postgresql" || true
        docker restart nodered
    fi
    
    log_info "Node-RED initialization complete"
}

# Initialize LLDAP with groups and users
init_lldap() {
    log_info "Checking LLDAP..."
    
    # Wait for LLDAP to be healthy
    local max_attempts=30
    local attempt=0
    
    while [ $attempt -lt $max_attempts ]; do
        if curl -s http://localhost:17170/health &>/dev/null; then
            log_info "LLDAP is ready"
            break
        fi
        attempt=$((attempt + 1))
        echo -n "."
        sleep 2
    done
    
    if [ $attempt -eq $max_attempts ]; then
        log_error "LLDAP failed to become ready"
        return 1
    fi
    
    # Groups are created via seed script if needed
    if [ -f "./seed_data.sh" ]; then
        log_info "Running LLDAP seed script..."
        ./seed_data.sh 2>/dev/null || log_warn "Seed data might already exist"
    fi
    
    # Add admin user to all groups
    if [ -f "./add_admin_to_all_groups.sh" ]; then
        log_info "Adding admin user to all groups..."
        ./add_admin_to_all_groups.sh 2>/dev/null || log_warn "Admin might already be in groups"
    fi
    
    log_info "LLDAP initialization complete"
}

# Main initialization flow
main() {
    echo "========================================="
    echo "    Centralized Service Initialization"
    echo "========================================="
    echo ""
    
    # Check if services are running
    if ! docker-compose ps | grep -q "Up"; then
        log_warn "Services are not running. Starting them..."
        docker-compose up -d
        sleep 10
    fi
    
    # Initialize each service
    log_info "Starting service initialization..."
    echo ""
    
    # Core infrastructure
    init_timescaledb
    echo ""
    
    init_influxdb
    echo ""
    
    init_lldap
    echo ""
    
    # Applications
    init_pgadmin
    echo ""
    
    init_nodered
    echo ""
    
    # Summary
    echo "========================================="
    log_info "Initialization Complete!"
    echo "========================================="
    echo ""
    echo "Services are available at:"
    echo "  - Home Portal: https://home.local.test"
    echo "  - Auth Portal: https://auth.local.test"
    echo "  - pgAdmin: https://pgadmin.local.test"
    echo "  - Node-RED: https://nodered.local.test"
    echo "  - Grafana: https://grafana.local.test"
    echo "  - LLDAP Admin: https://ldap.local.test"
    echo ""
    echo "Notes:"
    echo "  - pgAdmin: First connection requires entering password: nodered_password"
    echo "  - LLDAP: Requires separate login (admin/password)"
    echo "  - OAuth users: Use admin@greenlightinnovation.com / password"
    echo ""
}

# Handle script arguments
case "${1:-}" in
    timescaledb)
        init_timescaledb
        ;;
    influxdb)
        init_influxdb
        ;;
    pgadmin)
        init_pgadmin
        ;;
    nodered)
        init_nodered
        ;;
    lldap)
        init_lldap
        ;;
    check)
        check_services
        ;;
    *)
        main
        ;;
esac