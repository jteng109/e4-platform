# Password Management

## Single Source of Truth

The LLDAP admin password is now centralized in a single file: `.env.passwords`

This password is used by:
- **LLDAP**: Admin user authentication
- **Authelia**: LDAP bind user for authentication backend  
- **Webapp**: Avatar API authentication to fetch user photos

## Initial Setup

1. Copy the example file:
   ```bash
   cp .env.passwords.example .env.passwords
   ```

2. Edit `.env.passwords` and set your password:
   ```bash
   LLDAP_ADMIN_PASSWORD=your-secure-password-here
   ```

3. Update Authelia configuration:
   ```bash
   ./update-authelia-password.sh
   ```

4. Restart services:
   ```bash
   docker-compose down
   docker-compose up -d
   ```

## Changing the Password

To change the admin password:

1. Edit `.env.passwords` with the new password
2. Run `./update-authelia-password.sh` 
3. Restart services with `docker-compose down && docker-compose up -d`
4. Update the password in LLDAP by logging in with the old password and changing it

## Security Notes

- **Never commit `.env.passwords` to version control** (it's in .gitignore)
- Use a strong password in production
- The password is automatically injected into:
  - LLDAP container via environment variable
  - Webapp container via environment variable  
  - Authelia config via the update script

## Files That NO LONGER Contain Passwords

These files previously contained hardcoded passwords but now reference the environment variable:
- `docker-compose.yml` - Uses `${LLDAP_ADMIN_PASSWORD}`
- `webapp/main.go` - Reads from environment variable
- `config/configuration.yml` - Updated by script

## Development vs Production

For local development, the webapp has a fallback to "adminpassword123" if the environment variable is not set. In production, always set the password via `.env.passwords`.