# Setting up InfluxDB in Node-RED

The InfluxDB nodes have been installed in Node-RED, but need to be configured through the UI.

## Steps to Complete Setup:

1. **Access Node-RED:**
   - Go to `https://nodered.local.test`
   - Login with username: `admin`, password: `admin123`

2. **Configure InfluxDB Connection:**
   - Look for the purple InfluxDB nodes in the flows
   - Double-click on any InfluxDB node
   - Click the pencil icon next to "Server"
   - Configure with these settings:
     ```
     Version: 2.0
     URL: http://influxdb:8086
     Token: supersecrettoken123
     Organization: greenlight
     Default Bucket: metrics
     ```
   - Click "Add" or "Update"

3. **Update the Function Nodes:**
   The function nodes that prepare data for InfluxDB are already added but may need adjustment:
   
   - **API Events Flow:** Prepares HTTP request data
   - **System Metrics Flow:** Prepares system metrics data

4. **Deploy Changes:**
   - Click the red "Deploy" button in the top-right corner

5. **Verify Data Flow:**
   - Generate some test events:
     ```bash
     for i in {1..10}; do 
       curl https://nodered.local.test/hello?name=Test$i
       sleep 1
     done
     ```

   - Check InfluxDB at `https://influxdb.local.test`:
     - Navigate to "Explore" 
     - Select the "metrics" bucket
     - You should see:
       - `api_events` measurement with HTTP request data
       - `system_metrics` measurement with CPU, memory, and temperature data

## Data Being Collected:

### To TimescaleDB (existing):
- Event timestamps
- Event types (http, mqtt, system)
- Source information
- Request details

### To InfluxDB (new):
- **api_events**: HTTP endpoint calls with tags and response metrics
- **system_metrics**: CPU usage, memory usage, temperature readings
- Both include proper timestamps and tags for filtering

## Troubleshooting:

If data isn't appearing in InfluxDB:
1. Check Node-RED debug panel for error messages
2. Verify the InfluxDB token is correct
3. Ensure the "metrics" bucket exists in InfluxDB
4. Check Node-RED logs: `docker logs nodered`

Both databases are now receiving data in parallel, giving you:
- TimescaleDB for SQL-based time series queries
- InfluxDB for Flux-based queries and built-in dashboards