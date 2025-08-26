#!/bin/bash

# Add admin user to all LLDAP groups

echo "Adding admin user to all existing groups..."

# LLDAP connection details
LLDAP_URL="http://localhost:17170"
ADMIN_PASSWORD="admin123"

# Get JWT token
echo "Authenticating with LLDAP..."
TOKEN=$(curl -s -X POST "${LLDAP_URL}/auth/simple/login" \
  -H "Content-Type: application/json" \
  -d "{\"username\": \"admin\", \"password\": \"${ADMIN_PASSWORD}\"}" | \
  grep -o '"token":"[^"]*' | cut -d'"' -f4)

if [ -z "$TOKEN" ]; then
    echo "Failed to authenticate with LLDAP"
    exit 1
fi

echo "Successfully authenticated"

# Get all groups from LLDAP with their IDs
echo "Fetching all groups from LLDAP..."
GROUPS_JSON=$(curl -s -X POST "${LLDAP_URL}/api/graphql" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${TOKEN}" \
  -d '{"query": "{ groups { id displayName } }"}')

echo "Groups JSON: $GROUPS_JSON"
echo ""

# Parse and add admin to each group using the numeric ID
echo "$GROUPS_JSON" | python3 -c "
import json
import sys
import subprocess

data = json.load(sys.stdin)
groups = data['data']['groups']

for group in groups:
    group_id = group['id']
    group_name = group['displayName']
    print(f'Adding admin to group: {group_name} (ID: {group_id})')
    
    mutation = f'mutation {{ addUserToGroup(userId: \"admin\", groupId: {group_id}) {{ ok }} }}'
    
    cmd = [
        'curl', '-s', '-X', 'POST', '${LLDAP_URL}/api/graphql',
        '-H', 'Content-Type: application/json',
        '-H', 'Authorization: Bearer ${TOKEN}',
        '-d', json.dumps({'query': mutation})
    ]
    
    result = subprocess.run(cmd, capture_output=True, text=True)
    response = result.stdout
    
    if '\"ok\":true' in response:
        print(f'  ✓ Added to {group_name}')
    elif 'already a member' in response.lower():
        print(f'  ✓ Already a member of {group_name}')
    else:
        print(f'  ✗ Failed to add to {group_name}')
        # print(f'    Response: {response}')
"

echo ""
echo "Done! Admin user has been processed for all available groups."