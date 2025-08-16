#!/bin/bash

# Load password from .env.passwords
source .env.passwords

# Update Authelia configuration with the password
sed -i "s/password: '.*'/password: '${LLDAP_ADMIN_PASSWORD}'/" config/configuration.yml

echo "Updated Authelia configuration with LLDAP admin password"