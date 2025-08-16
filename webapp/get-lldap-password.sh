#!/bin/sh
# Read password from environment or use default
echo "${LLDAP_ADMIN_PASSWORD:-adminpassword123}"