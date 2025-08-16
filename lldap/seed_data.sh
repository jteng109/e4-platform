#!/bin/bash

# Script to seed LLDAP with initial groups and users
# Run this after LLDAP container is up

echo "Waiting for LLDAP to be ready..."
sleep 5

# Load password from .env.passwords
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
if [ -f "$SCRIPT_DIR/../.env.passwords" ]; then
    source "$SCRIPT_DIR/../.env.passwords"
else
    echo "Error: .env.passwords file not found!"
    exit 1
fi

# Source the API functions
LLDAP_URL="http://localhost:17170"
ADMIN_USER="admin"
ADMIN_PASS="${LLDAP_ADMIN_PASSWORD:-admin}"

# Get authentication token
get_token() {
    curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -d "{\"query\": \"mutation { login(username: \\\"$ADMIN_USER\\\", password: \\\"$ADMIN_PASS\\\") { token } }\"}" \
        | grep -o '"token":"[^"]*' | cut -d'"' -f4
}

# Create group function
create_group() {
    local group_name="$1"
    local token=$(get_token)
    
    echo "Creating group: $group_name"
    
    result=$(curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d "{\"query\": \"mutation { createGroup(name: \\\"$group_name\\\") { id displayName } }\"}")
    
    if echo "$result" | grep -q "error"; then
        echo "  Group $group_name may already exist or error occurred"
    else
        echo "  ✓ Group $group_name created"
    fi
}

# Create user function
create_user() {
    local username="$1"
    local email="$2"
    local display_name="$3"
    local first_name="$4"
    local last_name="$5"
    local token=$(get_token)
    
    echo "Creating user: $username"
    
    # Create user with GraphQL mutation
    result=$(curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d "{
            \"query\": \"mutation {
                createUser(user: {
                    id: \\\"$username\\\",
                    email: \\\"$email\\\",
                    displayName: \\\"$display_name\\\",
                    firstName: \\\"$first_name\\\",
                    lastName: \\\"$last_name\\\"
                }) {
                    id
                    email
                    displayName
                }
            }\"
        }")
    
    if echo "$result" | grep -q "error"; then
        echo "  User $username may already exist or error occurred"
    else
        echo "  ✓ User $username created"
    fi
}

# Add user to group function
add_user_to_group() {
    local username="$1"
    local group_name="$2"
    local token=$(get_token)
    
    echo "Adding $username to group $group_name"
    
    result=$(curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d "{\"query\": \"mutation { addUserToGroup(userId: \\\"$username\\\", groupId: \\\"$group_name\\\") { ok } }\"}")
    
    if echo "$result" | grep -q "true"; then
        echo "  ✓ Added $username to $group_name"
    else
        echo "  Could not add $username to $group_name (may already be member)"
    fi
}

echo "==========================================="
echo "Starting LLDAP Data Seeding"
echo "==========================================="

# Create application access groups
echo ""
echo "Creating application access groups..."
create_group "grafana_admin"
create_group "grafana_editor"
create_group "grafana_viewer"
create_group "jupyter_admin"
create_group "jupyter_user"
create_group "app_developers"
create_group "app_viewers"

# Create sample users
echo ""
echo "Creating sample users..."
create_user "alice" "alice@example.com" "Alice Admin" "Alice" "Admin"
create_user "bob" "bob@example.com" "Bob Developer" "Bob" "Developer"
create_user "charlie" "charlie@example.com" "Charlie Viewer" "Charlie" "Viewer"

# Assign users to groups
echo ""
echo "Assigning users to groups..."

# Alice - Full admin
add_user_to_group "alice" "lldap_admin"
add_user_to_group "alice" "grafana_admin"
add_user_to_group "alice" "jupyter_admin"

# Bob - Developer
add_user_to_group "bob" "grafana_editor"
add_user_to_group "bob" "jupyter_user"
add_user_to_group "bob" "app_developers"

# Charlie - Viewer only
add_user_to_group "charlie" "grafana_viewer"
add_user_to_group "charlie" "app_viewers"

echo ""
echo "==========================================="
echo "Seeding complete!"
echo "==========================================="
echo ""
echo "Default passwords need to be set manually in LLDAP UI"
echo "Users created:"
echo "  - alice (Admin): grafana_admin, jupyter_admin, lldap_admin"
echo "  - bob (Developer): grafana_editor, jupyter_user, app_developers"
echo "  - charlie (Viewer): grafana_viewer, app_viewers"