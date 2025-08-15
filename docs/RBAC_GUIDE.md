# Role-Based Access Control (RBAC) Guide

## Current Group Structure

### Application Access Groups
These groups control who can access which applications:
- `jupyter` - Access to JupyterLab
- `grafana` - Access to Grafana dashboards
- `lldap_admin` - Full admin access to all tools

### Suggested Additional Groups for Granular Control

Create these groups in LLDAP for finer-grained permissions:

#### Grafana Roles
- `grafana_admin` - Full Grafana admin (create datasources, manage users)
- `grafana_editor` - Create/edit dashboards
- `grafana_viewer` - View-only access

#### Jupyter Roles  
- `jupyter_power` - Can install packages, access terminals
- `jupyter_basic` - Can only run notebooks, no terminal access

## How Granular Permissions Work

### 1. **Grafana Integration**
Currently configured in `docker-compose.yml:138`:
```yaml
GF_AUTH_GENERIC_OAUTH_ROLE_ATTRIBUTE_PATH=contains(groups, 'lldap_admin') && 'Admin' || contains(groups, 'grafana') && 'Editor' || 'Viewer'
```

This maps:
- `lldap_admin` group → Grafana Admin role
- `grafana` group → Grafana Editor role  
- Everyone else → Grafana Viewer role

### 2. **Multi-Level Access Control**

#### Level 1: Authelia (Can you access the app?)
Configured in `config/configuration.yml` - determines who can reach the application.

#### Level 2: Application (What can you do inside?)
Each app reads the `Remote-Groups` header from Authelia and applies its own permissions.

### 3. **Headers Passed by Authelia**
Every proxied request includes:
- `Remote-User` - Username
- `Remote-Groups` - Comma-separated group list
- `Remote-Name` - Display name
- `Remote-Email` - Email address

## Implementing Granular Control

### For Grafana (Native Support)
Update `docker-compose.yml` with more complex role mapping:
```yaml
- GF_AUTH_GENERIC_OAUTH_ROLE_ATTRIBUTE_PATH=contains(groups, 'grafana_admin') && 'Admin' || contains(groups, 'grafana_editor') && 'Editor' || 'Viewer'
```

### For JupyterLab (Custom Implementation Needed)
JupyterLab doesn't natively support group-based permissions, but you could:
1. Create a custom spawner that reads groups
2. Mount different volumes based on group membership
3. Use different Docker images per group

### For Custom Apps
Read the `Remote-Groups` header and implement your own logic:

```python
# Python example
groups = request.headers.get('Remote-Groups', '').split(',')
if 'power_users' in groups:
    # Allow advanced features
    enable_admin_panel()
```

```go
// Go example
groups := strings.Split(r.Header.Get("Remote-Groups"), ",")
for _, group := range groups {
    if group == "editors" {
        // Allow edit operations
        allowEdit = true
    }
}
```

## Example User Setup

### Developer User
- Groups: `jupyter`, `grafana_editor`
- Can: Access Jupyter, create/edit Grafana dashboards
- Cannot: Access LLDAP admin, change Grafana datasources

### Analyst User  
- Groups: `grafana_viewer`
- Can: View Grafana dashboards only
- Cannot: Access Jupyter, edit anything

### Admin User
- Groups: `lldap_admin`, `grafana_admin`, `jupyter`
- Can: Everything

## Testing Permissions

1. Create test users with different group combinations
2. Check application access at `https://home.127.0.0.1.nip.io:7443`
3. Verify in-app permissions match expected roles
4. Use browser developer tools to inspect `Remote-Groups` header