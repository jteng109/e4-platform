# working
- ✅ Node-RED loads properly with cached npm packages
- ✅ pgAdmin shows TimescaleDB pre-registered for all users under "Servers" group
- ✅ pgAdmin OAuth authentication via Authelia
- ✅ TimescaleDB tables properly structured for Node-RED data flow
- ✅ Node-RED successfully inserts system metrics and API events
- ✅ Grafana datasources configured for TimescaleDB and InfluxDB
- ✅ Centralized initialization system (`./init-all.sh`) handles all service setup
- ✅ Admin user is member of all 16 LDAP groups (including all admin groups)
- ✅ PostgreSQL events table auto-created on docker-compose up via init.sql
- ✅ pgAdmin background import runs every 30 seconds for new OAuth users

# known limitations
1. https://ldap.local.test requires separate login after Authelia authentication
   - This is expected behavior. LLDAP has its own authentication system and doesn't support SSO/OAuth
   
2. pgAdmin password must be entered once for TimescaleDB connection
   - Due to pgAdmin's password encryption, users need to enter the password once: `nodered_password`
   - After entering it once with "Save Password" checked, it will be saved encrypted


# fixed
1. ✅ Node-RED doesn't load properly - FIXED: mosquitto.conf was a directory instead of file
2. ✅ pgAdmin doesn't show TimescaleDB pre-registered - FIXED: Server auto-imported via custom entrypoint
   - Uses proper JSON import method as recommended by pgAdmin
   - Runs periodically to catch new OAuth users (every 30 seconds)
   - Servers appear under "Servers" group automatically
3. ✅ TimescaleDB table schema mismatch - FIXED: Aligned schema with Node-RED flows and Grafana queries
   - Added missing columns: event_source, endpoint, method, ip_address, query_params, payload, metadata
   - Created proper indexes for performance
   - All data flows working correctly
4. ✅ LDAP admin user not in all groups - FIXED: Added to init-all.sh
   - add_admin_to_all_groups.sh runs during LLDAP initialization
   - Admin user now automatically added to all 16 groups
5. ✅ PostgreSQL table initialization - FIXED: Clarified table requirements
   - nodered/init.sql correctly runs via docker-entrypoint-initdb.d on fresh start
   - Only creates the 'events' table that Node-RED actually uses
   - Removed unnecessary tables (metrics, sensor_data, system_logs) from init scripts