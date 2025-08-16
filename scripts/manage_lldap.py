#!/usr/bin/env python3
"""
LLDAP Management Script
Manage users and groups via LLDAP GraphQL API
"""

import json
import requests
import sys
import yaml
from typing import Optional, Dict, List
from pathlib import Path

class LLDAPClient:
    def __init__(self, url: str = "http://localhost:17170", username: str = "admin", password: str = None):
        self.url = url
        self.graphql_url = f"{url}/api/graphql"
        self.username = username
        
        # Load password from env file if not provided
        if password is None:
            import os
            from dotenv import load_dotenv
            
            # Try to load from .env.passwords
            env_path = Path(__file__).parent.parent / '.env.passwords'
            if env_path.exists():
                load_dotenv(env_path)
                password = os.getenv('LLDAP_ADMIN_PASSWORD', 'admin')
            else:
                password = 'admin'  # fallback
        
        self.password = password
        self.token: Optional[str] = None
    
    def login(self) -> bool:
        """Authenticate and get JWT token"""
        query = """
        mutation Login($username: String!, $password: String!) {
            login(username: $username, password: $password) {
                token
                refreshToken
            }
        }
        """
        
        variables = {
            "username": self.username,
            "password": self.password
        }
        
        response = requests.post(
            self.graphql_url,
            json={"query": query, "variables": variables}
        )
        
        if response.status_code == 200:
            data = response.json()
            if "data" in data and data["data"]["login"]:
                self.token = data["data"]["login"]["token"]
                return True
        return False
    
    def _graphql_request(self, query: str, variables: Optional[Dict] = None) -> Dict:
        """Make authenticated GraphQL request"""
        if not self.token:
            if not self.login():
                raise Exception("Failed to authenticate")
        
        headers = {
            "Authorization": f"Bearer {self.token}",
            "Content-Type": "application/json"
        }
        
        payload = {"query": query}
        if variables:
            payload["variables"] = variables
        
        response = requests.post(
            self.graphql_url,
            json=payload,
            headers=headers
        )
        
        return response.json()
    
    def create_group(self, name: str, display_name: Optional[str] = None) -> bool:
        """Create a new group"""
        query = """
        mutation CreateGroup($name: String!, $displayName: String) {
            createGroup(name: $name, displayName: $displayName) {
                id
                displayName
            }
        }
        """
        
        variables = {
            "name": name,
            "displayName": display_name or name
        }
        
        result = self._graphql_request(query, variables)
        if "errors" in result:
            print(f"Error creating group {name}: {result['errors']}")
            return False
        
        print(f"✓ Created group: {name}")
        return True
    
    def create_user(self, username: str, email: str, display_name: str, 
                   first_name: str = "", last_name: str = "") -> bool:
        """Create a new user"""
        query = """
        mutation CreateUser($user: CreateUserInput!) {
            createUser(user: $user) {
                id
                email
                displayName
            }
        }
        """
        
        variables = {
            "user": {
                "id": username,
                "email": email,
                "displayName": display_name,
                "firstName": first_name,
                "lastName": last_name
            }
        }
        
        result = self._graphql_request(query, variables)
        if "errors" in result:
            print(f"Error creating user {username}: {result['errors']}")
            return False
        
        print(f"✓ Created user: {username} ({email})")
        return True
    
    def set_user_password(self, username: str, password: str) -> bool:
        """Set user password"""
        query = """
        mutation UpdateUser($user: UpdateUserInput!) {
            updateUser(user: $user) {
                id
            }
        }
        """
        
        variables = {
            "user": {
                "id": username,
                "password": password
            }
        }
        
        result = self._graphql_request(query, variables)
        if "errors" in result:
            print(f"Error setting password for {username}: {result['errors']}")
            return False
        
        print(f"✓ Set password for user: {username}")
        return True
    
    def add_user_to_group(self, username: str, group_name: str) -> bool:
        """Add user to group"""
        query = """
        mutation AddUserToGroup($userId: String!, $groupId: Int!) {
            addUserToGroup(userId: $userId, groupId: $groupId) {
                ok
            }
        }
        """
        
        # First get group ID
        group_id = self.get_group_id(group_name)
        if not group_id:
            print(f"Group {group_name} not found")
            return False
        
        variables = {
            "userId": username,
            "groupId": group_id
        }
        
        result = self._graphql_request(query, variables)
        if "errors" in result:
            print(f"Error adding {username} to {group_name}: {result['errors']}")
            return False
        
        print(f"✓ Added {username} to group: {group_name}")
        return True
    
    def get_group_id(self, group_name: str) -> Optional[int]:
        """Get group ID by name"""
        query = """
        query GetGroups {
            groups {
                id
                displayName
            }
        }
        """
        
        result = self._graphql_request(query)
        if "data" in result and result["data"]["groups"]:
            for group in result["data"]["groups"]:
                if group["displayName"] == group_name:
                    return group["id"]
        return None
    
    def list_groups(self) -> List[Dict]:
        """List all groups"""
        query = """
        query GetGroups {
            groups {
                id
                displayName
                users {
                    id
                    displayName
                }
            }
        }
        """
        
        result = self._graphql_request(query)
        if "data" in result:
            return result["data"]["groups"]
        return []
    
    def list_users(self) -> List[Dict]:
        """List all users"""
        query = """
        query GetUsers {
            users {
                id
                email
                displayName
                groups {
                    id
                    displayName
                }
            }
        }
        """
        
        result = self._graphql_request(query)
        if "data" in result:
            return result["data"]["users"]
        return []

def apply_yaml_config(client: LLDAPClient, config_file: str):
    """Apply configuration from YAML file"""
    # Load YAML configuration
    config_path = Path(config_file)
    if not config_path.exists():
        print(f"Error: Configuration file {config_file} not found")
        return False
    
    with open(config_path, 'r') as f:
        config = yaml.safe_load(f)
    
    print(f"Applying configuration from {config_file}")
    print("=" * 50)
    
    # Get settings
    settings = config.get('settings', {})
    update_existing = settings.get('update_existing', False)
    default_password = settings.get('default_password', 'ChangeMe123!')
    
    # Create groups
    if 'groups' in config:
        print("\n📁 Creating groups...")
        for group in config['groups']:
            group_name = group['name']
            display_name = group.get('display_name', group_name)
            description = group.get('description', '')
            
            print(f"  Creating group: {group_name}")
            if description:
                print(f"    Description: {description}")
            
            client.create_group(group_name, display_name)
    
    # Create users
    if 'users' in config:
        print("\n👤 Creating users...")
        for user in config['users']:
            username = user['username']
            email = user['email']
            display_name = user.get('display_name', username)
            first_name = user.get('first_name', '')
            last_name = user.get('last_name', '')
            password = user.get('password', default_password)
            groups = user.get('groups', [])
            
            print(f"\n  Creating user: {username}")
            print(f"    Email: {email}")
            print(f"    Display Name: {display_name}")
            print(f"    Groups: {', '.join(groups)}")
            
            # Create user
            if client.create_user(username, email, display_name, first_name, last_name):
                # Set password
                client.set_user_password(username, password)
                
                # Add to groups
                for group_name in groups:
                    client.add_user_to_group(username, group_name)
    
    print("\n" + "=" * 50)
    print("✅ Configuration applied successfully!")
    
    # Print summary
    print("\n📊 Summary:")
    print(f"  - Groups created: {len(config.get('groups', []))}")
    print(f"  - Users created: {len(config.get('users', []))}")
    
    if 'users' in config:
        print("\n🔐 User Credentials:")
        for user in config['users']:
            username = user['username']
            password = user.get('password', default_password)
            groups = user.get('groups', [])
            print(f"  - {username}/{password} - Groups: {', '.join(groups)}")
    
    return True

def validate_yaml_config(config_file: str):
    """Validate YAML configuration file"""
    config_path = Path(config_file)
    if not config_path.exists():
        print(f"Error: Configuration file {config_file} not found")
        return False
    
    try:
        with open(config_path, 'r') as f:
            config = yaml.safe_load(f)
        
        print(f"✅ Configuration file is valid")
        print(f"\nConfiguration summary:")
        print(f"  - Groups defined: {len(config.get('groups', []))}")
        print(f"  - Users defined: {len(config.get('users', []))}")
        
        if 'groups' in config:
            print(f"\nGroups:")
            for group in config['groups']:
                print(f"  - {group['name']}: {group.get('display_name', group['name'])}")
        
        if 'users' in config:
            print(f"\nUsers:")
            for user in config['users']:
                groups = ', '.join(user.get('groups', []))
                print(f"  - {user['username']} ({user['email']}) - Groups: {groups}")
        
        return True
    
    except yaml.YAMLError as e:
        print(f"Error parsing YAML file: {e}")
        return False
    except Exception as e:
        print(f"Error validating configuration: {e}")
        return False

def main():
    if len(sys.argv) < 2:
        print("Usage: python manage_lldap.py [command] [options]")
        print("\nCommands:")
        print("  apply <config.yml>  - Apply configuration from YAML file")
        print("  validate <config.yml> - Validate YAML configuration file")
        print("  groups             - List all groups")
        print("  users              - List all users")
        print("\nExamples:")
        print("  python manage_lldap.py apply lldap/users_groups.yml")
        print("  python manage_lldap.py validate lldap/users_groups.yml")
        print("  python manage_lldap.py groups")
        print("  python manage_lldap.py users")
        return
    
    command = sys.argv[1]
    client = LLDAPClient()
    
    if command == "apply":
        if len(sys.argv) < 3:
            print("Error: Please specify a configuration file")
            print("Usage: python manage_lldap.py apply <config.yml>")
            return
        config_file = sys.argv[2]
        apply_yaml_config(client, config_file)
    
    elif command == "validate":
        if len(sys.argv) < 3:
            print("Error: Please specify a configuration file")
            print("Usage: python manage_lldap.py validate <config.yml>")
            return
        config_file = sys.argv[2]
        validate_yaml_config(config_file)
    
    elif command == "groups":
        groups = client.list_groups()
        print("\n📁 Groups in LLDAP:")
        print("=" * 50)
        for group in groups:
            print(f"\n{group['displayName']} (ID: {group['id']})")
            if group['users']:
                print(f"  Members: {len(group['users'])}")
                for user in group['users']:
                    print(f"    - {user['displayName']} ({user['id']})")
            else:
                print("  Members: None")
    
    elif command == "users":
        users = client.list_users()
        print("\n👤 Users in LLDAP:")
        print("=" * 50)
        for user in users:
            print(f"\n{user['displayName']} ({user['id']})")
            print(f"  Email: {user['email']}")
            if user['groups']:
                print(f"  Groups: {', '.join([g['displayName'] for g in user['groups']])}")
            else:
                print("  Groups: None")
    
    else:
        print(f"Unknown command: {command}")
        print("Run 'python manage_lldap.py' for usage information")

if __name__ == "__main__":
    main()