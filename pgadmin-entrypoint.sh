#!/bin/sh
# Custom entrypoint for pgAdmin to auto-import servers

echo "Starting pgAdmin with auto-import..."

# Function to import servers for users
import_servers_for_users() {
    /venv/bin/python3 << 'EOF'
import json
import sqlite3
import time
import os

# Wait for database to be ready
db_path = '/var/lib/pgadmin/pgadmin4.db'
max_attempts = 30
for i in range(max_attempts):
    if os.path.exists(db_path):
        break
    print(f"Waiting for database... ({i+1}/{max_attempts})")
    time.sleep(1)

if not os.path.exists(db_path):
    print("Database not found after waiting")
    exit(1)

# Read the servers configuration
servers_json = '/pgadmin4/servers.json'
with open(servers_json, 'r') as f:
    config = json.load(f)

# Connect to database
conn = sqlite3.connect(db_path)
cursor = conn.cursor()

# Import servers for each user
cursor.execute("SELECT id, email FROM user")
users = cursor.fetchall()

for user_id, email in users:
    print(f"Processing user: {email}")
    
    # Check if user already has servers
    cursor.execute("SELECT COUNT(*) FROM server WHERE user_id = ?", (user_id,))
    if cursor.fetchone()[0] > 0:
        print(f"  User already has servers configured")
        continue
    
    # Create/get server group
    cursor.execute("SELECT id FROM servergroup WHERE user_id = ? AND name = ?", 
                  (user_id, 'Servers'))
    group = cursor.fetchone()
    
    if not group:
        cursor.execute("INSERT INTO servergroup (user_id, name) VALUES (?, ?)",
                     (user_id, 'Servers'))
        group_id = cursor.lastrowid
        print(f"  Created 'Servers' group")
    else:
        group_id = group[0]
    
    # Add each server
    for server_key, server in config.get('Servers', {}).items():
        # Connection params
        conn_params = json.dumps({
            'sslmode': server.get('SSLMode', 'prefer'),
            'connect_timeout': 10
        })
        
        # Insert server (without password to avoid encryption issues)
        cursor.execute("""
            INSERT INTO server (
                user_id, servergroup_id, name, host, port,
                maintenance_db, username, save_password, connection_params
            ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
        """, (
            user_id, group_id,
            server.get('Name', 'Server'),
            server.get('Host', 'localhost'),
            server.get('Port', 5432),
            server.get('MaintenanceDB', 'postgres'),
            server.get('Username', 'postgres'),
            0,  # Don't save password initially
            conn_params
        ))
        print(f"  Added server: {server.get('Name')}")
    
conn.commit()
conn.close()
print("Server import completed")
EOF
}

# Run periodic check in background
(
    # Initial delay to let pgAdmin start
    sleep 20
    
    # Then check every 30 seconds
    while true; do
        import_servers_for_users 2>/dev/null || true
        sleep 30
    done
) &

# Call the original entrypoint
exec /entrypoint.sh "$@"