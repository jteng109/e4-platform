# Setup Summary

## Quick Start
```bash
# Cache npm packages for offline use (first time only)
./cache-npm-packages.sh

# Initialize Node-RED
./init-nodered.sh

# Access services
https://grafana.local.test     # Grafana with both datasources
https://influxdb.local.test    # InfluxDB (admin/admin123)
https://nodered.local.test     # Node-RED (admin/admin123)
```

## Key Configurations

### InfluxDB
- Token: `supersecrettoken123`
- Organization: `greenlight`
- Bucket: `metrics`
- Note: InfluxDB OSS v2 doesn't support SSO/OAuth - use token authentication only

### Node-RED
- Flows: System metrics (1s intervals) + API endpoint
- Data flow: MQTT + TimescaleDB + InfluxDB
- Config: `nodered-default/` (git) → `nodered-data/` (runtime)
- NPM packages: Pre-cached in `nodered-default/node_modules/`

### Grafana
- Dashboard: Events Monitor with 2 panels
- Datasources: TimescaleDB + InfluxDB (auto-configured)
- Refresh: 5s with live mode

## Architecture
```
nodered-default/    # Git-tracked template
├── flows.json      # Pre-configured flows
├── package.json    # NPM dependencies
└── node_modules/   # Cached packages (optional)

nodered-data/       # Gitignored runtime copy
grafana/            # Dashboards & datasources
```

## Data Flow
Node-RED → TimescaleDB (PostgreSQL arrays via msg.params)
         → InfluxDB (Numeric fields with type conversion)
         → MQTT (JSON objects)

## Offline NPM Installation
The setup includes pre-cached npm packages for instant starts:
1. Run `./cache-npm-packages.sh` once while online
2. Packages saved to `nodered-default/node_modules/`
3. Future `./init-nodered.sh` runs use cached packages
4. No internet required after initial cache