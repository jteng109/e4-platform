#!/bin/bash

# LLDAP API Script for managing users and groups
# Usage: ./lldap_api.sh [command] [arguments]

LLDAP_URL="http://localhost:17170"
ADMIN_USER="admin"
# Load password from .env.passwords
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
if [ -f "$SCRIPT_DIR/../.env.passwords" ]; then
    source "$SCRIPT_DIR/../.env.passwords"
    ADMIN_PASS="${LLDAP_ADMIN_PASSWORD}"
else
    ADMIN_PASS="admin"
fi

# Function to get JWT token
get_token() {
    curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -d "{\"query\": \"mutation { login(username: \\\"$ADMIN_USER\\\", password: \\\"$ADMIN_PASS\\\") { token refreshToken } }\"}" \
        | grep -o '"token":"[^"]*' | cut -d'"' -f4
}

# Function to create a group
create_group() {
    local group_name="$1"
    local token=$(get_token)
    
    echo "Creating group: $group_name"
    
    curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d "{\"query\": \"mutation { createGroup(name: \\\"$group_name\\\") { id displayName } }\"}"
}

# Function to create a user
create_user() {
    local username="$1"
    local email="$2"
    local display_name="$3"
    local password="$4"
    local token=$(get_token)
    
    echo "Creating user: $username"
    
    curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d "{\"query\": \"mutation { createUser(user: {id: \\\"$username\\\", email: \\\"$email\\\", displayName: \\\"$display_name\\\"}) { id email displayName } }\"}"
    
    # Set password separately
    curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d "{\"query\": \"mutation { updateUser(user: {id: \\\"$username\\\", password: \\\"$password\\\"}) { id } }\"}"
}

# Function to add user to group
add_user_to_group() {
    local username="$1"
    local group_name="$2"
    local token=$(get_token)
    
    echo "Adding $username to group $group_name"
    
    curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d "{\"query\": \"mutation { addUserToGroup(userId: \\\"$username\\\", groupId: \\\"$group_name\\\") { ok } }\"}"
}

# Function to list all groups
list_groups() {
    local token=$(get_token)
    
    echo "Listing all groups:"
    
    curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d '{"query": "query { groups { id displayName users { id } } }"}' \
        | python3 -m json.tool
}

# Function to list all users
list_users() {
    local token=$(get_token)
    
    echo "Listing all users:"
    
    curl -s -X POST "$LLDAP_URL/api/graphql" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d '{"query": "query { users { id email displayName groups { id displayName } } }"}' \
        | python3 -m json.tool
}

# Main command handler
case "$1" in
    create-group)
        create_group "$2"
        ;;
    create-user)
        create_user "$2" "$3" "$4" "$5"
        ;;
    add-to-group)
        add_user_to_group "$2" "$3"
        ;;
    list-groups)
        list_groups
        ;;
    list-users)
        list_users
        ;;
    *)
        echo "Usage: $0 {create-group|create-user|add-to-group|list-groups|list-users}"
        echo ""
        echo "Examples:"
        echo "  $0 create-group grafana_admin"
        echo "  $0 create-user john john@example.com 'John Doe' password123"
        echo "  $0 add-to-group john grafana_admin"
        echo "  $0 list-groups"
        echo "  $0 list-users"
        exit 1
        ;;
esac