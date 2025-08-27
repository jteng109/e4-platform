# Node-RED Default Configuration

This directory contains the pre-configured "default" Node-RED setup, similar to a Docker image.

## What's Pre-Configured

1. **Flows** (`flows.json`):
   - System Metrics flow (1-second intervals)
   - API Endpoint flow (`/hello`)
   - Both writing to TimescaleDB and InfluxDB

2. **Credentials** (`flows_cred.json`):
   - InfluxDB token pre-configured: `supersecrettoken123`

3. **Package Dependencies** (`package.json`):
   - `node-red-contrib-influxdb`
   - `node-red-contrib-postgresql`

4. **Node Configuration** (`.config.nodes.json`):
   - All required nodes registered

## Usage

To start fresh with this default configuration:

```bash
# Run the initialization script
./init-nodered.sh
```

This will:
1. Copy all files from `nodered-default/` to `nodered-data/`
2. Start the Node-RED container
3. Install all npm packages
4. Restart Node-RED with everything configured

## Working Directory

- **Default** (`nodered-default/`): Committed to git, read-only template
- **Working** (`nodered-data/`): Gitignored, actual runtime data

This approach ensures:
- Clean, reproducible starts
- Pre-configured credentials (no manual UI setup needed)
- Version-controlled configuration
- Isolated working data