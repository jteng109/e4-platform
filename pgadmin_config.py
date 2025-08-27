# pgAdmin configuration overrides
import os

# Auto-import servers on startup
PGADMIN_SETUP_EMAIL = os.environ.get('PGADMIN_DEFAULT_EMAIL', 'admin@example.com')
PGADMIN_SETUP_PASSWORD = os.environ.get('PGADMIN_DEFAULT_PASSWORD', 'pgadmin_password')

# Import servers.json automatically
SERVER_JSON_FILE = '/pgadmin4/servers.json'

# Authentication settings - OAuth2 only, no internal auth
AUTHENTICATION_SOURCES = ['oauth2']

# Auto-discover servers for all users
AUTO_DISCOVER_SERVERS = True

# Import servers for OAuth users on first login
IMPORT_SERVERS_ON_LOGIN = True