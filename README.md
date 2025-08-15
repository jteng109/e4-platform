# Multi-App Docker Setup with Traefik and Authelia

A comprehensive setup for running multiple web applications behind Traefik reverse proxy with Authelia authentication, all in Docker containers.

## Architecture

- **Traefik**: Reverse proxy handling HTTPS and routing
- **Authelia**: Authentication and authorization server
- **Multiple Apps**: Various containerized applications accessible via paths
- **Redis**: Session storage for Authelia

## Access Points

All applications are accessible via subdomain URLs (using nip.io for automatic DNS):

- `https://auth.127.0.0.1.nip.io:7443` - Authelia login portal
- `https://app1.127.0.0.1.nip.io:7443` - Application 1 (Whoami)
- `https://app3.127.0.0.1.nip.io:7443` - Application 3 (Custom HTML)
- `https://grafana.127.0.0.1.nip.io:7443` - Grafana (with SSO via Authelia OIDC)
- `https://traefik.127.0.0.1.nip.io:7443` - Traefik dashboard

**Note:** nip.io is a free wildcard DNS service that automatically resolves *.127.0.0.1.nip.io to 127.0.0.1

**Note:** 
- HTTP traffic on port 7080 will automatically redirect to HTTPS on port 7443
- Traefik internal dashboard is available on port 7090

## Windows Host Configuration

Since you're running this in WSL, you need to configure Windows to recognize the localhost certificate.

### Option 1: Accept Browser Warning
Simply proceed through the browser's security warning when accessing https://localhost

### Option 2: Add Certificate to Windows (Recommended)
1. From WSL, copy the certificate to Windows:
```bash
cp traefik/certs/localhost.crt /mnt/c/Users/YOUR_USERNAME/Desktop/
```

2. In Windows:
   - Double-click the `localhost.crt` file
   - Click "Install Certificate"
   - Select "Local Machine"
   - Choose "Place all certificates in the following store"
   - Browse and select "Trusted Root Certification Authorities"
   - Complete the wizard

### Option 3: Use hosts file (if needed)
Edit `C:\Windows\System32\drivers\etc\hosts` as Administrator:
```
127.0.0.1    localhost
127.0.0.1    auth.localhost
```

## Quick Start

1. **Start the stack:**
```bash
docker-compose up -d
```

2. **Access Authelia:**
   - Navigate to `https://localhost/auth`
   - Register a new account or use test credentials

3. **Test Credentials:**
   - Username: `test`
   - Password: `password`

4. **Access Applications:**
   After logging in, you can access any of the protected applications

## Configuration

### User Management

Users are defined in `authelia/configuration/users_database.yml`:
- Default users: test, john
- Default password for all users: `password`

To generate new password hashes:
```bash
docker run authelia/authelia:latest authelia crypto hash generate argon2 --password "yourpassword"
```

### Access Control

Access policies are configured in `config/configuration.yml`:
- `auth.127.0.0.1.nip.io` - Bypass (no authentication required)
- All other domains - One-factor authentication

### Grafana SSO Integration

Grafana is configured to use Authelia as an OIDC provider for Single Sign-On:
- Users authenticated through Authelia are automatically logged into Grafana
- Admin role is assigned to users in the 'admins' group
- No separate Grafana login required

### Adding New Applications

To add a new application, add it to `docker-compose.yml`:

```yaml
  myapp:
    image: your-image
    container_name: myapp
    networks:
      - net
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.myapp.rule=Host(`localhost`) && PathPrefix(`/myapp`)"
      - "traefik.http.routers.myapp.entrypoints=https"
      - "traefik.http.routers.myapp.tls=true"
      - "traefik.http.routers.myapp.middlewares=authelia@docker,myapp-stripprefix@docker"
      - "traefik.http.middlewares.myapp-stripprefix.stripprefix.prefixes=/myapp"
```

## Troubleshooting

### Certificate Issues
If you get certificate warnings:
1. Ensure the certificate is properly generated
2. Try regenerating: `cd traefik && openssl req -x509 -nodes -days 365 -newkey rsa:2048 -keyout certs/localhost.key -out certs/localhost.crt -subj "/CN=localhost"`

### Port Conflicts
If ports 80, 443, or 8080 are already in use:
1. Stop conflicting services
2. Or modify ports in `docker-compose.yml`

### Authentication Issues
1. Check Authelia logs: `docker logs authelia`
2. Ensure Redis is running: `docker ps | grep redis`
3. Clear browser cookies for localhost

### WSL Specific Issues
1. Ensure Docker Desktop is running and WSL integration is enabled
2. Check WSL has proper network access: `ping 8.8.8.8`
3. Restart Docker service if needed: `sudo service docker restart`

## Security Notes

⚠️ **This configuration uses default secrets and is for testing only!**

For production, you must:
1. Change all secret keys in `authelia/configuration/configuration.yml`
2. Use proper certificates (Let's Encrypt recommended)
3. Store secrets securely (Docker secrets or environment variables)
4. Enable proper logging and monitoring
5. Review and adjust access control policies

## Stop the Stack

```bash
docker-compose down
```

To also remove volumes:
```bash
docker-compose down -v
```