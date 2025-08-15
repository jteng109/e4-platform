# LLDAP User Management

## Overview
This directory contains configuration and scripts for managing LLDAP users and groups through a YAML configuration file.

## Configuration File: `users_groups.yml`

The YAML configuration file makes it easy to define:
- **Groups** with display names and descriptions
- **Users** with full profiles and group memberships
- **Settings** for default passwords and update behavior

## Usage

### 1. Validate Configuration
Check that your YAML file is valid:
```bash
python3 scripts/manage_lldap.py validate lldap/users_groups.yml
```

### 2. Apply Configuration
Create all groups and users defined in the YAML:
```bash
python3 scripts/manage_lldap.py apply lldap/users_groups.yml
```

### 3. List Current State
View existing groups and users:
```bash
# List all groups with members
python3 scripts/manage_lldap.py groups

# List all users with group memberships
python3 scripts/manage_lldap.py users
```

## User/Group Structure

### Groups
- **grafana_admin** - Full Grafana administration
- **grafana_editor** - Create/edit dashboards
- **grafana_viewer** - View dashboards only
- **jupyter_admin** - Full Jupyter access with terminal
- **jupyter_user** - Basic notebook access
- **app_developers** - Access to development tools
- **app_viewers** - Read-only application access

### Sample Users
| User | Password | Groups | Access Level |
|------|----------|--------|--------------|
| alice | alice123 | lldap_admin, grafana_admin, jupyter_admin | Full Admin |
| bob | bob123 | grafana_editor, jupyter_user, app_developers | Developer |
| charlie | charlie123 | grafana_viewer, app_viewers | Viewer |
| diana | diana123 | grafana_editor, jupyter_user | Analyst |
| evan | evan123 | grafana_admin, app_viewers | Operations |

## Modifying Users/Groups

1. Edit `users_groups.yml`
2. Validate changes: `python3 scripts/manage_lldap.py validate lldap/users_groups.yml`
3. Apply changes: `python3 scripts/manage_lldap.py apply lldap/users_groups.yml`

## Integration with Applications

### Grafana Role Mapping
Configured in `docker-compose.yml`:
- `lldap_admin` → Grafana Admin
- `grafana` → Grafana Editor
- Others → Grafana Viewer

### Application Access Control
Configured in `config/configuration.yml`:
- Each application checks group membership
- Users only see apps they have access to on the homepage

## Security Notes

⚠️ **Change default passwords in production!**

The YAML file contains passwords in plain text for development convenience. In production:
1. Use strong, unique passwords
2. Consider using environment variables
3. Never commit production passwords to version control

## Troubleshooting

### Groups/users already exist
The script will report if groups or users already exist. This is normal if you run it multiple times.

### Connection errors
Ensure LLDAP container is running:
```bash
docker ps | grep lldap
```

### Authentication failures
Check LLDAP admin credentials match those in docker-compose.yml:
- Username: `admin`
- Password: `adminpassword123`