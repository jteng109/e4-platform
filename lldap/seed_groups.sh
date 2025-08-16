#!/bin/bash

# Script to seed LLDAP with groups from groups.yml
# This runs automatically when LLDAP starts

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Load environment variables - they're provided by docker-compose env_file
# Check if LLDAP_ADMIN_PASSWORD is set
if [ -z "$LLDAP_ADMIN_PASSWORD" ]; then
    echo "Error: LLDAP_ADMIN_PASSWORD not set!"
    exit 1
fi

# LLDAP connection details
LLDAP_URL="${LLDAP_URL:-http://lldap:17170}"
ADMIN_USER="admin"
ADMIN_PASS="${LLDAP_ADMIN_PASSWORD}"

echo "Waiting for LLDAP to be ready..."
# Wait for LLDAP to be ready
max_attempts=30
attempt=1
while [ $attempt -le $max_attempts ]; do
    if curl -s "${LLDAP_URL}/health" > /dev/null 2>&1; then
        echo "LLDAP is ready!"
        break
    fi
    echo "Waiting for LLDAP... (attempt $attempt/$max_attempts)"
    sleep 2
    attempt=$((attempt + 1))
done

if [ $attempt -gt $max_attempts ]; then
    echo "Error: LLDAP failed to become ready"
    exit 1
fi

# Additional wait for LLDAP to fully initialize
sleep 3

# Function to get JWT token
get_token() {
    local response=$(curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -d "{\"query\": \"mutation { login(username: \\\"$ADMIN_USER\\\", password: \\\"$ADMIN_PASS\\\") { token } }\"}")
    
    # Debug: show response if no token found
    local token=$(echo "$response" | grep -o '"token":"[^"]*' | cut -d'"' -f4)
    if [ -z "$token" ]; then
        echo "Debug - Login response: $response" >&2
    fi
    echo "$token"
}

# Function to create a group
create_group() {
    local group_name="$1"
    local display_name="$2"
    local token="$3"
    
    echo "  Creating group: $group_name ($display_name)"
    
    local result=$(curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d "{\"query\": \"mutation { createGroup(name: \\\"$group_name\\\", displayName: \\\"$display_name\\\") { id displayName } }\"}")
    
    if echo "$result" | grep -q "error"; then
        if echo "$result" | grep -q "already exists"; then
            echo "    ✓ Group already exists: $group_name"
        else
            echo "    ⚠ Error creating group: $group_name"
            echo "    $result"
        fi
    else
        echo "    ✓ Created group: $group_name"
    fi
}

echo ""
echo "==========================================="
echo "Starting LLDAP Groups Seeding"
echo "==========================================="
echo ""

# Debug connection
echo "Testing connection to LLDAP at $LLDAP_URL..."
curl -s "$LLDAP_URL/health" && echo " - Health check OK" || echo " - Health check failed"

# Get authentication token
echo "Authenticating as $ADMIN_USER with password length: ${#ADMIN_PASS}"
echo "URL: $LLDAP_URL/api/graphql"
TOKEN=$(get_token)

if [ -z "$TOKEN" ]; then
    echo "Error: Failed to authenticate with LLDAP"
    echo "Please check that LLDAP is running and credentials are correct"
    exit 1
fi

echo "✓ Authentication successful"
echo ""

# Read groups from YAML and create them
echo "Creating groups from configuration..."

# Parse the YAML file and create groups
python3 -c "
import yaml
import sys

with open('$SCRIPT_DIR/groups.yml', 'r') as f:
    config = yaml.safe_load(f)
    
for group in config.get('groups', []):
    print(f\"{group['name']}|{group.get('display_name', group['name'])}\")
" | while IFS='|' read -r name display_name; do
    create_group "$name" "$display_name" "$TOKEN"
done

echo ""
echo "==========================================="
echo "Groups seeding complete!"
echo "==========================================="
echo ""

# List all groups to verify
echo "Current groups in LLDAP:"
curl -s -X POST "$LLDAP_URL/api/graphql" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer $TOKEN" \
    -d '{"query": "query { groups { id displayName } }"}' | \
    python3 -c "
import sys, json
data = json.load(sys.stdin)
if 'data' in data and 'groups' in data['data']:
    for group in data['data']['groups']:
        print(f\"  - {group['displayName']} (ID: {group['id']})\")
"

echo ""
echo "Groups are ready for use!"