"""
Minimal JupyterHub configuration for use with Authelia OIDC authentication
"""
import os
import secrets
from oauthenticator.generic import GenericOAuthenticator

c = get_config()

# Network configuration
c.JupyterHub.ip = '0.0.0.0'
c.JupyterHub.port = 8000

# DockerSpawner configuration
c.JupyterHub.spawner_class = 'dockerspawner.DockerSpawner'
c.DockerSpawner.image = 'jupyter/base-notebook:latest'
c.DockerSpawner.use_internal_ip = True
c.DockerSpawner.network_name = 'test-authelia_net'
c.DockerSpawner.notebook_dir = '/home/jovyan/work'
c.DockerSpawner.volumes = {'jupyterhub-user-{username}': '/home/jovyan/work'}
c.DockerSpawner.remove = True

# OIDC Authenticator config
c.JupyterHub.authenticator_class = GenericOAuthenticator

c.GenericOAuthenticator.client_id = 'jupyterhub'
c.GenericOAuthenticator.client_secret = 'insecure_secret'
c.GenericOAuthenticator.authorize_url = 'https://auth.127.0.0.1.nip.io:7443/api/oidc/authorization'
c.GenericOAuthenticator.token_url = 'http://authelia:9091/api/oidc/token'
c.GenericOAuthenticator.userdata_url = 'http://authelia:9091/api/oidc/userinfo'
c.GenericOAuthenticator.oauth_callback_url = 'https://jupyter.127.0.0.1.nip.io:7443/hub/oauth_callback'
c.GenericOAuthenticator.username_claim = 'preferred_username'
c.GenericOAuthenticator.allow_all = True

# Cookie settings
c.JupyterHub.cookie_secret_file = '/srv/jupyterhub/jupyterhub_cookie_secret'

# Generate cookie secret if it doesn't exist
cookie_secret_file = '/srv/jupyterhub/jupyterhub_cookie_secret'
if not os.path.exists(cookie_secret_file):
    with open(cookie_secret_file, 'w') as f:
        f.write(secrets.token_hex(32))
    os.chmod(cookie_secret_file, 0o600)