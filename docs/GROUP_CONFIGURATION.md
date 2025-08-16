# Group Configuration Documentation

## Overview
The group configuration has been consolidated into a single YAML file located at `/config/groups.yml`. This file serves as the single source of truth for:
- LLDAP group definitions (created on startup)
- Authelia access control rules (already referenced in configuration.yml)
- Webapp application visibility (dynamically loaded)

## Configuration File Structure

### Location
- **Primary:** `/config/groups.yml`
- **Mounted in containers:** 
  - Webapp container at `/config/groups.yml`
  - Already accessible to Authelia via the config volume

### Schema

```yaml
groups:
  - name: <group_name>           # LDAP group name (used in authentication)
    display_name: <display>       # Human-readable name
    description: <description>    # Group purpose/description
    access: [<app_keys>]          # List of applications this group can access

applications:
  <app_key>:
    name: <app_name>             # Display name
    subdomain: <subdomain>       # Subdomain only (e.g., grafana)
    description: <description>   # Application description
```

## How It Works

### 1. LLDAP Group Creation
- On startup, the webapp reads `groups.yml`
- Authenticates with LLDAP using admin credentials
- Creates any missing groups via GraphQL API
- Groups are persistent in LLDAP database

### 2. Authelia Access Control
- Authelia's `configuration.yml` references group names directly
- Access control rules match against LDAP group membership
- Groups are passed to downstream apps via `Remote-Groups` header

### 3. Dynamic App Visibility
- Webapp reads `groups.yml` on each request
- Checks user's groups from `Remote-Groups` header
- Shows only applications the user has access to based on group membership
- URLs are constructed dynamically using subdomain + HOST_BASE environment variable

## Adding New Groups

1. Edit `/config/groups.yml` to add the new group
2. Add corresponding access control rules in `/config/configuration.yml`
3. Restart the webapp container to create the group in LLDAP:
   ```bash
   docker-compose restart webapp
   ```

## Adding New Applications

1. Edit `/config/groups.yml` to add the application definition
2. Update relevant groups' `access` lists to grant permissions
3. Add Authelia access control rules in `/config/configuration.yml`
4. Add the container configuration in `docker-compose.yml`

## Default Groups

| Group Name | Purpose | Default Access |
|------------|---------|----------------|
| `grafana_admin` | Full Grafana admin access | grafana |
| `grafana_editor` | Create/edit Grafana dashboards | grafana |
| `grafana_viewer` | View-only Grafana access | grafana |
| `jupyter_admin` | Full Jupyter admin access | jupyter |
| `jupyter_user` | Standard Jupyter access | jupyter |
| `app_developers` | Developer access to sample apps | app1, app3 |
| `app_viewers` | View-only access to sample apps | app1, app3 |
| `portal_admin` | Portal administration | traefik, lldap |
| `lldap_admin` | Full system access (built-in) | all applications |

## Benefits of Consolidation

1. **Single Source of Truth:** All group definitions in one place
2. **Easier Maintenance:** No need to update multiple files
3. **Consistency:** Ensures group names match across all services
4. **Dynamic Updates:** Webapp reads config on each request (no restart needed for visibility changes)
5. **Version Control:** Single file to track changes in group structure

## Troubleshooting

### Groups Not Created in LLDAP
- Check webapp logs: `docker logs webapp`
- Verify LLDAP admin password in `.env` file
- Ensure LLDAP is healthy: `docker ps | grep lldap`

### Apps Not Showing for User
- Verify user's group membership in LLDAP admin interface
- Check webapp logs for group parsing: `docker logs webapp | grep Groups`
- Ensure group has correct `access` list in `groups.yml`

### Access Denied (403 Forbidden)
- Check Authelia access control rules in `configuration.yml`
- Verify group names match exactly between `groups.yml` and `configuration.yml`
- Review Authelia logs: `docker logs authelia`

## Files Reference

| File | Purpose |
|------|---------|
| `/config/groups.yml` | Central group configuration |
| `/config/configuration.yml` | Authelia config (references groups) |
| `/webapp/main.go` | Reads groups.yml for LLDAP seeding and app visibility |
| `/docker-compose.yml` | Mounts groups.yml in webapp container |