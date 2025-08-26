#!/usr/bin/env python3
import json

# Read current flows
with open('nodered/current-flows.json', 'r') as f:
    flows = json.load(f)

# Add InfluxDB configuration node
influxdb_config = {
    "id": "influxdb-config",
    "type": "influxdb",
    "z": "",
    "hostname": "influxdb",
    "port": "8086",
    "protocol": "http",
    "database": "database",
    "name": "InfluxDB 2.0",
    "usetls": False,
    "tls": "",
    "influxdbVersion": "2.0",
    "url": "http://influxdb:8086",
    "timeout": "",
    "rejectUnauthorized": False
}

# Add InfluxDB nodes for each flow
new_nodes = []

# For API Endpoint flow (f1) - add InfluxDB write after prepare-data
influxdb_write_api = {
    "id": "influxdb-write-api",
    "type": "influxdb out",
    "z": "f1",
    "influxdb": "influxdb-config",
    "name": "Write to InfluxDB",
    "measurement": "api_events",
    "precision": "",
    "retentionPolicy": "",
    "database": "database",
    "retentionPolicyV18Flux": "",
    "org": "greenlight",
    "bucket": "metrics",
    "x": 570,
    "y": 140,
    "wires": []
}

# Prepare data for InfluxDB from API endpoint
influxdb_prep_api = {
    "id": "influxdb-prep-api",
    "type": "function",
    "z": "f1",
    "name": "Prepare for InfluxDB",
    "func": """// Prepare data for InfluxDB 2.0
msg.payload = [
    {
        measurement: "api_events",
        tags: {
            event_type: "http",
            endpoint: "/hello",
            method: "GET",
            source: "nodered"
        },
        fields: {
            response_time: 1,
            status_code: 200,
            user: msg.req.query.name || 'World'
        },
        timestamp: new Date()
    }
];
msg.bucket = "metrics";
msg.org = "greenlight";
msg.token = "supersecrettoken123";
return msg;""",
    "outputs": 1,
    "noerr": 0,
    "initialize": "",
    "finalize": "",
    "libs": [],
    "x": 350,
    "y": 140,
    "wires": [["influxdb-write-api", "debug-influx-api"]]
}

# Debug node for InfluxDB API
debug_influx_api = {
    "id": "debug-influx-api",
    "type": "debug",
    "z": "f1",
    "name": "InfluxDB API Debug",
    "active": False,
    "tosidebar": True,
    "console": False,
    "tostatus": False,
    "complete": "payload",
    "targetType": "msg",
    "statusVal": "",
    "statusType": "auto",
    "x": 580,
    "y": 200,
    "wires": []
}

# For System Metrics flow (f2) - add InfluxDB write
influxdb_write_metrics = {
    "id": "influxdb-write-metrics",
    "type": "influxdb out",
    "z": "f2",
    "influxdb": "influxdb-config",
    "name": "Write Metrics to InfluxDB",
    "measurement": "system_metrics",
    "precision": "",
    "retentionPolicy": "",
    "database": "database",
    "retentionPolicyV18Flux": "",
    "org": "greenlight",
    "bucket": "metrics",
    "x": 590,
    "y": 140,
    "wires": []
}

# Prepare metrics for InfluxDB
influxdb_prep_metrics = {
    "id": "influxdb-prep-metrics",
    "type": "function",
    "z": "f2",
    "name": "Prepare Metrics for InfluxDB",
    "func": """// Prepare metrics data for InfluxDB 2.0
const cpuUsage = msg.payload.cpu_usage || Math.random() * 100;
const memUsage = msg.payload.memory_usage || Math.random() * 100;
const temp = msg.payload.temperature || 20 + Math.random() * 30;

msg.payload = [
    {
        measurement: "system_metrics",
        tags: {
            host: "nodered",
            source: "monitoring"
        },
        fields: {
            cpu_usage: cpuUsage,
            memory_usage: memUsage,
            temperature: temp
        },
        timestamp: new Date()
    }
];
msg.bucket = "metrics";
msg.org = "greenlight";
msg.token = "supersecrettoken123";
return msg;""",
    "outputs": 1,
    "noerr": 0,
    "initialize": "",
    "finalize": "",
    "libs": [],
    "x": 350,
    "y": 140,
    "wires": [["influxdb-write-metrics", "debug-influx-metrics"]]
}

# Debug node for InfluxDB Metrics
debug_influx_metrics = {
    "id": "debug-influx-metrics",
    "type": "debug",
    "z": "f2",
    "name": "InfluxDB Metrics Debug",
    "active": False,
    "tosidebar": True,
    "console": False,
    "tostatus": False,
    "complete": "payload",
    "targetType": "msg",
    "statusVal": "",
    "statusType": "auto",
    "x": 590,
    "y": 200,
    "wires": []
}

# Add all new nodes to flows
flows.append(influxdb_config)
flows.append(influxdb_write_api)
flows.append(influxdb_prep_api)
flows.append(debug_influx_api)
flows.append(influxdb_write_metrics)
flows.append(influxdb_prep_metrics)
flows.append(debug_influx_metrics)

# Update existing nodes to connect to InfluxDB preparation nodes
for node in flows:
    # Connect prepare-data node in f1 to InfluxDB prep
    if node.get('id') == 'prepare-data':
        if 'wires' in node and len(node['wires']) > 0:
            node['wires'][0].append('influxdb-prep-api')
    
    # Connect prepare-metrics in f2 to InfluxDB prep
    if node.get('id') == 'prepare-metrics':
        if 'wires' in node and len(node['wires']) > 0:
            node['wires'][0].append('influxdb-prep-metrics')

# Save updated flows
with open('nodered/flows-with-influxdb.json', 'w') as f:
    json.dump(flows, f, indent=2)

print("Flows updated with InfluxDB integration")