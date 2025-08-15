FROM jupyter/base-notebook:latest

USER root

# Install additional packages if needed
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    git \
    && apt-get clean && rm -rf /var/lib/apt/lists/*

USER $NB_UID

# Install Python packages
RUN pip install --no-cache-dir \
    pandas \
    numpy \
    matplotlib \
    seaborn \
    scikit-learn

# Set the working directory
WORKDIR /home/jovyan/work

# Disable token authentication since Authelia handles auth
CMD ["start-notebook.sh", \
     "--NotebookApp.token=''", \
     "--NotebookApp.password=''", \
     "--NotebookApp.allow_origin='*'", \
     "--NotebookApp.base_url='/'", \
     "--NotebookApp.trust_xheaders=True"]