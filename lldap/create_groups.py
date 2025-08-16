#!/usr/bin/env python3
"""
Simple script to create LLDAP groups
"""

import json
import requests
import os
import time

# Configuration
LLDAP_URL = "http://localhost:17170"
ADMIN_USER = "admin"
ADMIN_PASS = os.getenv("LLDAP_ADMIN_PASSWORD", "admin123")

# Groups to create
GROUPS = [
    ("grafana_admin", "Grafana Administrators"),
    ("grafana_editor", "Grafana Editors"),
    ("grafana_viewer", "Grafana Viewers"),
    ("jupyter_admin", "Jupyter Administrators"),
    ("jupyter_user", "Jupyter Users"),
    ("app_developers", "Application Developers"),
    ("app_viewers", "Application Viewers"),
    ("portal_admin", "Portal Administrators"),
]

def login():
    """Get JWT token"""
    query = """
    mutation {
      login(username: "%s", password: "%s") {
        token
      }
    }
    """ % (ADMIN_USER, ADMIN_PASS)
    
    response = requests.post(
        f"{LLDAP_URL}/api/graphql",
        json={"query": query}
    )
    
    if response.status_code == 200:
        data = response.json()
        if "data" in data and data["data"]["login"]:
            return data["data"]["login"]["token"]
    return None

def create_group(token, name, display_name):
    """Create a group"""
    query = """
    mutation {
      createGroup(name: "%s", displayName: "%s") {
        id
        displayName
      }
    }
    """ % (name, display_name)
    
    headers = {"Authorization": f"Bearer {token}"}
    response = requests.post(
        f"{LLDAP_URL}/api/graphql",
        json={"query": query},
        headers=headers
    )
    
    if response.status_code == 200:
        data = response.json()
        if "errors" in data:
            if "already exists" in str(data["errors"]):
                print(f"  ✓ Group already exists: {name}")
            else:
                print(f"  ✗ Error creating group {name}: {data['errors']}")
        else:
            print(f"  ✓ Created group: {name}")
    else:
        print(f"  ✗ Failed to create group {name}")

def main():
    print("Creating LLDAP groups...")
    print(f"Connecting to {LLDAP_URL}")
    
    # Wait for LLDAP to be ready
    for i in range(10):
        try:
            response = requests.get(f"{LLDAP_URL}/health", timeout=1)
            if response.status_code == 200:
                break
        except:
            pass
        time.sleep(1)
    
    # Login
    token = login()
    if not token:
        print("Failed to authenticate with LLDAP")
        print(f"Tried: username={ADMIN_USER}, password={ADMIN_PASS}")
        return 1
    
    print("✓ Authenticated successfully")
    
    # Create groups
    print("\nCreating groups:")
    for name, display_name in GROUPS:
        create_group(token, name, display_name)
    
    print("\n✓ Groups setup complete!")
    return 0

if __name__ == "__main__":
    exit(main())