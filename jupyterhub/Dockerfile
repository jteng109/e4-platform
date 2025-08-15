FROM jupyterhub/jupyterhub:latest

# Install DockerSpawner and OAuthenticator
RUN pip install --no-cache-dir \
    dockerspawner \
    oauthenticator

# Create directories
RUN mkdir -p /srv/jupyterhub

# Copy configuration
COPY jupyterhub_config.py /srv/jupyterhub/

# Set working directory
WORKDIR /srv/jupyterhub

# Expose ports
EXPOSE 8000

# Start JupyterHub
CMD ["jupyterhub", "-f", "/srv/jupyterhub/jupyterhub_config.py"]