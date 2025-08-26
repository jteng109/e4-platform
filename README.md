# Emerald Platform - Multi-App Docker Setup with Caddy and Authelia

A comprehensive setup for running multiple web applications behind Caddy reverse proxy with Authelia authentication, LLDAP user management, and various monitoring tools.

## Architecture

- **Caddy**: Modern reverse proxy with automatic HTTPS
- **Authelia**: Authentication and authorization server (branded as Emerald)
- **LLDAP**: Lightweight LDAP server for user and group management
- **TimescaleDB**: Time-series database for metrics
- **InfluxDB**: Time-series database platform for metrics and monitoring
- **Grafana**: Monitoring and visualization
- **JupyterLab**: Data science environment
- **pgAdmin**: Database management interface
- **Node-RED**: Low-code automation platform
- **Custom Webapp**: Go-based portal showing user-specific applications
- **Redis**: Session storage for Authelia

## Access Points

All applications are accessible via subdomain URLs:

- `https://auth.local.test` - Authelia login portal (Emerald branded)
- `https://home.local.test` - Main portal with user-specific apps
- `https://grafana.local.test` - Grafana monitoring
- `https://influxdb.local.test` - InfluxDB time series database
- `https://jupyter.local.test` - JupyterLab environment
- `https://ldap.local.test` - LLDAP user management
- `https://pgadmin.local.test` - pgAdmin database interface
- `https://nodered.local.test` - Node-RED automation
- `https://app1.local.test` - Demo Application 1
- `https://app3.local.test` - Demo Application 3

## Quick Start

1. **Configure hosts file:**
Add to `/etc/hosts` (Linux/Mac) or `C:\Windows\System32\drivers\etc\hosts` (Windows):
```
127.0.0.1    auth.local.test home.local.test grafana.local.test jupyter.local.test
127.0.0.1    ldap.local.test pgadmin.local.test nodered.local.test influxdb.local.test
127.0.0.1    app1.local.test app3.local.test
```

2. **Start the stack:**
```bash
docker-compose up -d
```

3. **Access the platform:**
   - Navigate to `https://home.local.test`
   - Login with credentials (see below)
   - Accept the self-signed certificate warning

## Default Credentials

### Admin User
- **Username:** `admin`
- **Password:** `admin123`
- **Access:** All applications and admin panels

### Test Users
- **Username:** `john` / **Password:** `password`
- **Username:** `test` / **Password:** `password`

### Service-Specific
- **Grafana:** Uses Authelia SSO (login as admin)
- **pgAdmin:** Uses OAuth2 with Authelia (click "Login with Authelia")
- **LLDAP:** admin / admin123
- **Node-RED:** admin / admin123
- **InfluxDB:** admin / admin123 (requires separate login after Authelia)

## User and Group Management

### LLDAP Groups
Users are assigned to groups that control application access:
- `lldap_admin` - LLDAP administration
- `grafana_admin`, `grafana_editor`, `grafana_viewer` - Grafana roles
- `jupyter_admin`, `jupyter_user` - JupyterLab access
- `database_admin` - pgAdmin access
- `influxdb_admin`, `influxdb_user` - InfluxDB access
- `nodered_admin`, `nodered_user` - Node-RED access
- `app_developers`, `app_viewers` - Application access
- `portal_admin` - Portal administration

### Adding Admin to All Groups
After container restart, run:
```bash
./add_admin_to_all_groups.sh
```

### Checking Admin Groups
```bash
./check_admin_groups.sh
```

## Configuration Files

### Core Configuration
- `docker-compose.yml` - Service definitions
- `.env` - Environment variables and secrets
- `config/configuration.yml` - Authelia configuration
- `config/groups.yml` - Group definitions for portal

### Branding and Customization
- `config/assets/logo.png` - Emerald logo
- `config/assets/favicon.ico` - Browser favicon
- `config/assets/css/custom.css` - Custom styling (white theme)
- `config/assets/locales/en/portal.json` - Custom text/translations

### Service Configurations
- `caddy/Caddyfile` - Reverse proxy routes
- `grafana/datasources/` - Grafana data sources
- `grafana/dashboards/` - Dashboard configurations
- `pgadmin_servers.json` - Pre-configured database connections

## Adding New Applications

To add a new application, update `docker-compose.yml`:

```yaml
  myapp:
    image: your-image
    container_name: myapp
    networks:
      - authelia-net
    labels:
      - "caddy=myapp.local.test"
      - "caddy.reverse_proxy={{upstreams 8080}}"
```

Then update `caddy/Caddyfile` to add routing and authentication.

## Security Features

- **Two-Factor Authentication**: TOTP support via Authelia
- **OAuth2/OIDC**: Integrated with pgAdmin and Grafana
- **Group-Based Access Control**: Fine-grained permissions
- **Session Management**: Redis-backed secure sessions
- **Forward Auth**: Caddy validates all requests through Authelia

## Monitoring and Observability

- **Grafana Dashboards**: Pre-configured for system metrics
- **TimescaleDB**: Stores time-series data from Node-RED
- **Health Checks**: All services include health monitoring
- **Logging**: Debug-level logging for troubleshooting

## Troubleshooting

### Certificate Issues
The setup uses Caddy's automatic self-signed certificates. To trust them:
1. Access each subdomain and accept the certificate warning
2. Or add Caddy's root certificate to your system's trust store

### Authentication Issues
1. Check Authelia logs: `docker logs authelia`
2. Ensure Redis is running: `docker ps | grep redis`
3. Clear browser cookies for *.local.test domains

### Service Access Problems
1. Verify user group membership in LLDAP
2. Check Authelia access rules in `config/configuration.yml`
3. Review Caddy logs: `docker logs caddy`

### Database Connections

#### TimescaleDB/pgAdmin Connection
If the TimescaleDB server doesn't appear automatically in pgAdmin, add it manually:
- **Host:** `timescaledb`
- **Port:** `5432`
- **Database:** `nodered_db`  
- **Username:** `nodered`
- **Password:** `nodered_password`

TimescaleDB is also accessible from the host on port 5432.

#### InfluxDB Connection
InfluxDB 2.x is accessible at `https://influxdb.local.test` with:
- **Organization:** `greenlight`
- **Initial Bucket:** `metrics`
- **Admin Token:** `supersecrettoken123` (for API access)

InfluxDB is also accessible from the host on port 8086.

## Maintenance

### Backup
Important data locations:
- `./data/` - Application data (gitignored)
- `./lldap_data/` - User database
- `./redis/` - Session data

### Updates
```bash
docker-compose pull
docker-compose up -d
```

### Reset Everything
```bash
docker-compose down -v
rm -rf data/ lldap_data/ redis/
docker-compose up -d
```

## Security Notes

⚠️ **This configuration includes default passwords and is for testing/development!**

For production:
1. Change all passwords in `.env`
2. Use proper SSL certificates (Let's Encrypt via Caddy)
3. Review and restrict access control policies
4. Enable rate limiting and fail2ban
5. Use Docker secrets for sensitive data
6. Regular security updates and monitoring

## Greenlight Innovation Branding

This platform is branded as "Emerald" by Greenlight Innovation:
- Custom logo and favicon
- White-themed login interface
- Branded text and messages
- Company color scheme (#7FBE41 green, #244957 blue)

## License

This configuration is for internal use by Greenlight Innovation.