package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

type PageData struct {
	Title    string
	User     string
	Apps     []App
	HostBase string
	Protocol string
}

// GrafanaEmbed represents a Grafana dashboard embed
type GrafanaEmbed struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Width       string `json:"width"`
	Height      string `json:"height"`
	Description string `json:"description"`
}

// GrafanaDashboardsData holds the data for the Grafana dashboards page
type GrafanaDashboardsData struct {
	Title    string
	User     string
	HostBase string
	Protocol string
	Embeds   []GrafanaEmbed
}

type App struct {
	Name        string
	Description string
	URL         string
	Icon        string
}

// LLDAP types
type LoginResponse struct {
	Data struct {
		Login struct {
			Token string `json:"token"`
		} `json:"login"`
	} `json:"data"`
	Errors []map[string]interface{} `json:"errors,omitempty"`
}

type CreateGroupResponse struct {
	Data struct {
		CreateGroup struct {
			ID          int    `json:"id"`
			DisplayName string `json:"displayName"`
		} `json:"createGroup"`
	} `json:"data"`
	Errors []map[string]interface{} `json:"errors,omitempty"`
}

type LLDAPGroup struct {
	Name        string
	DisplayName string
}

// GroupConfig represents the structure of groups.yml
type GroupConfig struct {
	Groups []Group `yaml:"groups"`
	Applications map[string]Application `yaml:"applications"`
}

type Group struct {
	Name        string   `yaml:"name"`
	DisplayName string   `yaml:"display_name"`
	Description string   `yaml:"description"`
	Access      []string `yaml:"access"`
}

type Application struct {
	Name        string `yaml:"name"`
	Subdomain   string `yaml:"subdomain"`
	Description string `yaml:"description"`
}

// In-memory storage for Grafana embeds (in production, use a database)
var grafanaEmbeds = []GrafanaEmbed{}
var embedsLock sync.RWMutex

const htmlTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Emerald v4 - Greenlight Innovation</title>
    <link rel="icon" type="image/jpeg" href="/favicon.ico">
    <link rel="stylesheet" href="/static/css/emerald.css">
</head>
<body>
    <header>
        <div class="header-content">
            <div class="logo-container">
                <img src="/logo.svg" alt="Greenlight Innovation" class="logo">
                <h1>Emerald</h1>
            </div>
            {{if .User}}
            <nav class="nav-links">
                <a href="/" class="nav-link active">Home</a>
                <a href="/grafana-dashboards" class="nav-link">Dashboards</a>
                <a href="/about" class="nav-link">About</a>
            </nav>
            <div class="user-info">
                <img src="/api/avatar/{{.User}}" alt="Avatar" class="user-avatar">
                <span class="username">{{.User}}</span>
                <a href="https://auth.{{.HostBase}}/logout" class="logout-btn">Logout</a>
            </div>
            {{end}}
        </div>
    </header>
    
    <main>
        <div class="container">
            <div class="welcome">
                <h2>Welcome to Emerald V4</h2>
                <p>Greenlight Innovation Application Platform</p>
            </div>
            
            <div class="apps-grid">
                {{range .Apps}}
                <a href="{{.URL}}" class="app-card">
                    <div class="app-icon">{{.Icon}}</div>
                    <h3 class="app-name">{{.Name}}</h3>
                    <p class="app-description">{{.Description}}</p>
                </a>
                {{end}}
            </div>
        </div>
    </main>
    
    <footer>
        <p>Greenlight Innovation</p>
    </footer>
</body>
</html>
`

func loadGroupConfig() (*GroupConfig, error) {
	// Read the groups.yml file
	data, err := os.ReadFile("/config/groups.yml")
	if err != nil {
		// Fallback to local path for development
		data, err = os.ReadFile("./config/groups.yml")
		if err != nil {
			return nil, fmt.Errorf("failed to read groups.yml: %v", err)
		}
	}

	var config GroupConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse groups.yml: %v", err)
	}

	return &config, nil
}

func seedLLDAPGroups() {
	// Load groups from configuration file
	config, err := loadGroupConfig()
	if err != nil {
		log.Printf("CRITICAL: Failed to load group configuration: %v", err)
		log.Println("LLDAP group seeding cannot proceed without groups.yml")
		return
	}

	log.Printf("Loaded %d groups from configuration", len(config.Groups))

	lldapURL := "http://lldap:17170"
	adminUser := "admin"
	adminPass := os.Getenv("LLDAP_ADMIN_PASSWORD")
	if adminPass == "" {
		adminPass = "admin123"
	}

	// Wait for LLDAP to be ready
	log.Println("Waiting for LLDAP to be ready...")
	for i := 0; i < 30; i++ {
		resp, err := http.Get(lldapURL + "/health")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			log.Println("LLDAP is ready")
			break
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(2 * time.Second)
	}

	// Additional wait for LLDAP to fully initialize and create admin user
	time.Sleep(10 * time.Second)

	// Login to get token with retries using simple auth endpoint
	type SimpleLoginRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	
	type SimpleLoginResponse struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refreshToken"`
	}
	
	var token string
	loginReq := SimpleLoginRequest{
		Username: adminUser,
		Password: adminPass,
	}
	reqBody, _ := json.Marshal(loginReq)
	
	// Try login with retries
	for retry := 0; retry < 5; retry++ {
		log.Printf("Attempting login with user: %s (attempt %d/5)", adminUser, retry+1)
		
		resp, err := http.Post(lldapURL+"/auth/simple/login", "application/json", bytes.NewReader(reqBody))
		if err != nil {
			log.Printf("Failed to connect to LLDAP: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}
		
		// Read the response body
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			log.Printf("Failed to read response body: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		// Check if response is empty
		if len(body) == 0 {
			log.Printf("Empty response from LLDAP login - status: %d, retrying...", resp.StatusCode)
			time.Sleep(5 * time.Second)
			continue
		}

		var loginResp SimpleLoginResponse
		if err := json.Unmarshal(body, &loginResp); err != nil {
			log.Printf("Failed to decode login response: %v, Body: %s", err, string(body))
			time.Sleep(5 * time.Second)
			continue
		}

		token = loginResp.Token
		if token != "" {
			log.Println("Successfully authenticated with LLDAP")
			break
		}
		
		log.Println("No token received, retrying...")
		time.Sleep(5 * time.Second)
	}
	
	if token == "" {
		log.Println("Failed to authenticate with LLDAP after 5 attempts")
		return
	}

	// Create each group
	for _, group := range config.Groups {
		createGroupQuery := fmt.Sprintf(`{"query": "mutation { createGroup(name: \"%s\") { id displayName } }"}`, 
			group.Name)
		
		req, err := http.NewRequest("POST", lldapURL+"/api/graphql", strings.NewReader(createGroupQuery))
		if err != nil {
			log.Printf("Failed to create request for group %s: %v", group.Name, err)
			continue
		}
		
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		
		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Failed to create group %s: %v", group.Name, err)
			continue
		}
		defer resp.Body.Close()

		var createResp CreateGroupResponse
		if err := json.NewDecoder(resp.Body).Decode(&createResp); err != nil {
			log.Printf("Failed to decode response for group %s: %v", group.Name, err)
			continue
		}

		if len(createResp.Errors) > 0 {
			// Check if it's an "already exists" error
			errorStr := fmt.Sprintf("%v", createResp.Errors)
			if strings.Contains(errorStr, "already exists") {
				log.Printf("Group already exists: %s", group.Name)
			} else {
				log.Printf("Error creating group %s: %v", group.Name, createResp.Errors)
			}
		} else {
			log.Printf("Created group: %s (%s)", group.Name, group.DisplayName)
		}
	}

	log.Println("LLDAP group seeding complete")
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	hostBase := os.Getenv("HOST_BASE")
	if hostBase == "" {
		hostBase = "local.test"
	}
	
	protocol := os.Getenv("PROTOCOL")
	if protocol == "" {
		protocol = "https"
	}

	// Seed LLDAP groups on startup
	go seedLLDAPGroups()

	// Serve static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Specific route handlers (must be registered before catch-all)
	http.HandleFunc("/about", aboutHandler)
	http.HandleFunc("/grafana-dashboards", grafanaDashboardsHandler)
	http.HandleFunc("/api/grafana-embeds", grafanaEmbedsAPIHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/logo.svg", logoHandler)
	http.HandleFunc("/favicon.ico", faviconHandler)
	http.HandleFunc("/api/avatar/", avatarHandler)
	
	// Home handler must be last as it's the catch-all for "/"
	http.HandleFunc("/", homeHandler)

	log.Printf("Starting webapp on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Home handler called for path: %s", r.URL.Path)
	
	// Only handle exact "/" path, let other handlers take precedence
	if r.URL.Path != "/" {
		log.Printf("Path not '/', returning 404")
		http.NotFound(w, r)
		return
	}
	
	user := r.Header.Get("Remote-User")
	if user == "" {
		user = "Guest"
	}
	
	// Load group configuration
	config, err := loadGroupConfig()
	if err != nil {
		log.Printf("Failed to load group configuration: %v", err)
		// Continue with basic hardcoded setup as fallback
	}

	// Get user groups from header (Authelia provides this)
	groupsHeader := r.Header.Get("Remote-Groups")
	groups := strings.Split(groupsHeader, ",")

	// Log user and groups for debugging
	log.Printf("User: %s, Groups header: %s", user, groupsHeader)

	// Create a map for easier group checking
	userGroups := make(map[string]bool)
	for _, group := range groups {
		trimmedGroup := strings.TrimSpace(group)
		if trimmedGroup != "" {
			userGroups[trimmedGroup] = true
			log.Printf("  - Group: %s", trimmedGroup)
		}
	}

	hostBase := os.Getenv("HOST_BASE")
	if hostBase == "" {
		hostBase = "local.test"
	}
	
	protocol := os.Getenv("PROTOCOL")
	if protocol == "" {
		protocol = "https"
	}

	// Start with empty apps list
	apps := []App{}

	// Always show Authelia Portal to all authenticated users
	apps = append(apps, App{
		Name:        "Authelia Portal",
		Description: "Authentication portal for managing your session and security settings",
		URL:         fmt.Sprintf("%s://auth.%s", protocol, hostBase),
		Icon:        "🔐",
	})

	// If config is loaded, use it to determine app access
	if config != nil {
		// Create a map of which apps the user can access
		userApps := make(map[string]bool)
		
		// Check each group the user belongs to
		for _, group := range config.Groups {
			if userGroups[group.Name] {
				// User has this group, add all apps this group can access
				for _, appName := range group.Access {
					userApps[appName] = true
				}
			}
		}
		
		// Define the app icons (could be moved to config later)
		appIcons := map[string]string{
			"grafana": "📊",
			"jupyter": "📓",
			"traefik": "🚦",
			"lldap": "👥",
			"app1": "🔍",
			"app3": "📄",
		}
		
		// Add apps the user has access to
		for appKey, app := range config.Applications {
			if userApps[appKey] {
				icon := appIcons[appKey]
				if icon == "" {
					icon = "📱" // default icon
				}
				apps = append(apps, App{
					Name:        app.Name,
					Description: app.Description,
					URL:         fmt.Sprintf("%s://%s.%s", protocol, app.Subdomain, hostBase),
					Icon:        icon,
				})
			}
		}
	} else {
		// Config loading failed - show error message to admin
		log.Printf("ERROR: Could not load groups configuration - no apps will be shown")
	}

	// Sort apps alphabetically by name (but keep Authelia Portal first)
	var autheliaApp App
	var otherApps []App
	
	for _, app := range apps {
		if app.Name == "Authelia Portal" {
			autheliaApp = app
		} else {
			otherApps = append(otherApps, app)
		}
	}
	
	// Sort other apps alphabetically
	sort.Slice(otherApps, func(i, j int) bool {
		return otherApps[i].Name < otherApps[j].Name
	})
	
	// Rebuild apps list with Authelia first, then sorted apps
	sortedApps := []App{}
	if autheliaApp.Name != "" {
		sortedApps = append(sortedApps, autheliaApp)
	}
	sortedApps = append(sortedApps, otherApps...)

	data := PageData{
		Title:    "Emerald v4",
		User:     user,
		Apps:     sortedApps,
		HostBase: hostBase,
		Protocol: protocol,
	}

	tmpl, err := template.New("home").Parse(htmlTemplate)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Render error", http.StatusInternalServerError)
		return
	}
}

func grafanaDashboardsHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Grafana dashboards handler called for path: %s", r.URL.Path)
	
	user := r.Header.Get("Remote-User")
	if user == "" {
		user = "Guest"
	}

	hostBase := os.Getenv("HOST_BASE")
	if hostBase == "" {
		hostBase = "local.test"
	}
	
	protocol := os.Getenv("PROTOCOL")
	if protocol == "" {
		protocol = "https"
	}

	embedsLock.RLock()
	embeds := append([]GrafanaEmbed{}, grafanaEmbeds...)
	embedsLock.RUnlock()

	dashboardsHTML := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Grafana Dashboards - Greenlight Innovation</title>
    <link rel="icon" type="image/jpeg" href="/favicon.ico">
    <link rel="stylesheet" href="/static/css/emerald.css">
    <style>
        .dashboards-container {
            width: 100%;
            max-width: 100%;
            padding: 2rem;
            box-sizing: border-box;
        }
        .dashboard-controls {
            background: #1a1a1a;
            border-radius: 10px;
            padding: 1.5rem;
            margin-bottom: 2rem;
            width: 100%;
            box-sizing: border-box;
        }
        .dashboard-form {
            display: grid;
            gap: 1rem;
            margin-bottom: 1rem;
            width: 100%;
        }
        .form-row {
            display: grid;
            grid-template-columns: minmax(120px, 200px) 1fr;
            gap: 1rem;
            align-items: center;
        }
        @media (max-width: 768px) {
            .form-row {
                grid-template-columns: 1fr;
                gap: 0.5rem;
            }
            .form-label {
                margin-bottom: 0.25rem;
            }
            .dashboards-container {
                padding: 1rem;
            }
        }
        .form-label {
            color: #80bc00;
            font-weight: 500;
            white-space: nowrap;
        }
        .form-input, .form-select {
            background: #2a2a2a;
            border: 1px solid #444;
            color: white;
            padding: 0.5rem;
            border-radius: 5px;
            width: 100%;
            box-sizing: border-box;
        }
        .form-textarea {
            background: #2a2a2a;
            border: 1px solid #444;
            color: white;
            padding: 0.5rem;
            border-radius: 5px;
            width: 100%;
            min-height: 80px;
            font-family: monospace;
            resize: vertical;
            box-sizing: border-box;
        }
        .form-actions {
            display: flex;
            gap: 1rem;
            margin-top: 1rem;
        }
        .btn {
            padding: 0.6rem 1.5rem;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-weight: 500;
            transition: all 0.3s ease;
        }
        .btn-primary {
            background: #80bc00;
            color: black;
        }
        .btn-primary:hover {
            background: #6fa000;
        }
        .btn-secondary {
            background: #444;
            color: white;
        }
        .btn-secondary:hover {
            background: #555;
        }
        .btn-danger {
            background: #dc3545;
            color: white;
        }
        .btn-danger:hover {
            background: #c82333;
        }
        .dashboard-grid {
            display: flex;
            flex-direction: column;
            gap: 2rem;
            margin-top: 2rem;
            width: 100%;
        }
        .dashboard-item {
            background: #1a1a1a;
            border-radius: 10px;
            padding: 1.5rem;
            position: relative;
            width: 100%;
            box-sizing: border-box;
        }
        .dashboard-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 1rem;
            flex-wrap: wrap;
            gap: 1rem;
        }
        .dashboard-title {
            color: #80bc00;
            font-size: 1.2rem;
            font-weight: 600;
        }
        .dashboard-actions {
            display: flex;
            gap: 0.5rem;
        }
        .btn-small {
            padding: 0.3rem 0.8rem;
            font-size: 0.9rem;
        }
        .dashboard-description {
            color: #aaa;
            margin-bottom: 1rem;
            font-size: 0.95rem;
        }
        .dashboard-iframe-container {
            width: 100%;
            background: #0a0a0a;
            border-radius: 5px;
            padding: 1rem;
            box-sizing: border-box;
            overflow-x: auto;
        }
        .dashboard-iframe {
            border: none;
            border-radius: 5px;
            width: 100%;
            display: block;
        }
        .edit-form {
            display: none;
            background: #2a2a2a;
            padding: 1rem;
            border-radius: 5px;
            margin-top: 1rem;
        }
        .edit-form.active {
            display: block;
        }
        .empty-state {
            text-align: center;
            padding: 3rem;
            color: #888;
        }
        .empty-state h3 {
            color: #80bc00;
            margin-bottom: 1rem;
        }
    </style>
</head>
<body>
    <header>
        <div class="header-content">
            <div class="logo-container">
                <img src="/logo.svg" alt="Greenlight Innovation" class="logo">
                <h1>Emerald</h1>
            </div>
            {{if .User}}
            <nav class="nav-links">
                <a href="/" class="nav-link">Home</a>
                <a href="/grafana-dashboards" class="nav-link active">Dashboards</a>
                <a href="/about" class="nav-link">About</a>
            </nav>
            <div class="user-info">
                <img src="/api/avatar/{{.User}}" alt="Avatar" class="user-avatar">
                <span class="username">{{.User}}</span>
                <a href="https://auth.{{.HostBase}}/logout" class="logout-btn">Logout</a>
            </div>
            {{end}}
        </div>
    </header>
    
    <main style="width: 100%; max-width: 100%;">
        <div class="dashboards-container">
            <h2>Grafana Dashboard Manager</h2>
            <p style="color: #aaa; margin-bottom: 2rem;">Add and manage Grafana dashboard embeds. Copy the embed URL from Grafana's share panel.</p>
            
            <div class="dashboard-controls">
                <h3 style="color: #80bc00; margin-bottom: 1rem;">Add New Dashboard</h3>
                <div class="dashboard-form">
                    <div class="form-row">
                        <label class="form-label">Name:</label>
                        <input type="text" id="embedName" class="form-input" placeholder="Dashboard Name">
                    </div>
                    <div class="form-row">
                        <label class="form-label">Description:</label>
                        <input type="text" id="embedDescription" class="form-input" placeholder="Brief description">
                    </div>
                    <div class="form-row">
                        <label class="form-label">Embed URL:</label>
                        <textarea id="embedUrl" class="form-textarea" placeholder="Paste the iframe src URL from Grafana here&#10;Example: https://grafana.local.test/d-solo/events-monitor/..."></textarea>
                    </div>
                    <div class="form-row">
                        <label class="form-label">Width:</label>
                        <input type="text" id="embedWidth" class="form-input" value="100%" placeholder="e.g., 100%, 800px">
                    </div>
                    <div class="form-row">
                        <label class="form-label">Height:</label>
                        <input type="text" id="embedHeight" class="form-input" value="400" placeholder="e.g., 400px, 50vh">
                    </div>
                    <div class="form-actions">
                        <button onclick="addEmbed()" class="btn btn-primary">Add Dashboard</button>
                        <button onclick="clearForm()" class="btn btn-secondary">Clear</button>
                    </div>
                </div>
            </div>

            <div id="dashboardGrid" class="dashboard-grid">
                {{if .Embeds}}
                    {{range .Embeds}}
                    <div class="dashboard-item" data-id="{{.ID}}">
                        <div class="dashboard-header">
                            <h3 class="dashboard-title">{{.Name}}</h3>
                            <div class="dashboard-actions">
                                <button onclick="editEmbed('{{.ID}}')" class="btn btn-secondary btn-small">Edit</button>
                                <button onclick="deleteEmbed('{{.ID}}')" class="btn btn-danger btn-small">Delete</button>
                            </div>
                        </div>
                        {{if .Description}}
                        <p class="dashboard-description">{{.Description}}</p>
                        {{end}}
                        <div class="dashboard-iframe-container">
                            <iframe 
                                src="{{.URL}}" 
                                style="width: {{.Width}}; height: {{.Height}};" 
                                frameborder="0"
                                class="dashboard-iframe">
                            </iframe>
                        </div>
                        <div id="edit-{{.ID}}" class="edit-form">
                            <div class="form-row">
                                <label class="form-label">Name:</label>
                                <input type="text" id="edit-name-{{.ID}}" class="form-input" value="{{.Name}}">
                            </div>
                            <div class="form-row">
                                <label class="form-label">Description:</label>
                                <input type="text" id="edit-desc-{{.ID}}" class="form-input" value="{{.Description}}">
                            </div>
                            <div class="form-row">
                                <label class="form-label">URL:</label>
                                <textarea id="edit-url-{{.ID}}" class="form-textarea">{{.URL}}</textarea>
                            </div>
                            <div class="form-row">
                                <label class="form-label">Width:</label>
                                <input type="text" id="edit-width-{{.ID}}" class="form-input" value="{{.Width}}">
                            </div>
                            <div class="form-row">
                                <label class="form-label">Height:</label>
                                <input type="text" id="edit-height-{{.ID}}" class="form-input" value="{{.Height}}">
                            </div>
                            <div class="form-actions">
                                <button onclick="saveEdit('{{.ID}}')" class="btn btn-primary btn-small">Save</button>
                                <button onclick="cancelEdit('{{.ID}}')" class="btn btn-secondary btn-small">Cancel</button>
                            </div>
                        </div>
                    </div>
                    {{end}}
                {{else}}
                    <div class="empty-state">
                        <h3>No Dashboards Yet</h3>
                        <p>Add your first Grafana dashboard embed using the form above.</p>
                    </div>
                {{end}}
            </div>
        </div>
    </main>
    
    <footer>
        <p>Greenlight Innovation</p>
    </footer>

    <script>
        function generateId() {
            return Date.now().toString(36) + Math.random().toString(36).substr(2);
        }

        function extractSrcFromIframe(input) {
            // Check if input is an iframe tag
            const iframeMatch = input.match(/src=["']([^"']+)["']/);
            if (iframeMatch) {
                return iframeMatch[1];
            }
            // Otherwise assume it's just the URL
            return input.trim();
        }

        async function addEmbed() {
            const name = document.getElementById('embedName').value.trim();
            const description = document.getElementById('embedDescription').value.trim();
            const urlInput = document.getElementById('embedUrl').value.trim();
            let width = document.getElementById('embedWidth').value.trim();
            let height = document.getElementById('embedHeight').value.trim();
            
            if (!name || !urlInput) {
                alert('Please provide at least a name and URL');
                return;
            }

            const url = extractSrcFromIframe(urlInput);
            
            // If user didn't change width/height, use responsive defaults
            if (!width || width === '100%') {
                width = '100%';
            } else if (!width.includes('px') && !width.includes('%') && !width.includes('vh') && !width.includes('vw')) {
                width = width + 'px';
            }
            
            if (!height || height === '400') {
                height = '400px';
            } else if (!height.includes('px') && !height.includes('%') && !height.includes('vh') && !height.includes('vw')) {
                height = height + 'px';
            }
            
            const embed = {
                id: generateId(),
                name: name,
                description: description,
                url: url,
                width: width,
                height: height
            };

            try {
                const response = await fetch('/api/grafana-embeds', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(embed)
                });
                
                if (response.ok) {
                    location.reload();
                } else {
                    alert('Failed to add dashboard');
                }
            } catch (error) {
                alert('Error: ' + error.message);
            }
        }

        function clearForm() {
            document.getElementById('embedName').value = '';
            document.getElementById('embedDescription').value = '';
            document.getElementById('embedUrl').value = '';
            document.getElementById('embedWidth').value = '100%';
            document.getElementById('embedHeight').value = '400';
        }

        function editEmbed(id) {
            const editForm = document.getElementById('edit-' + id);
            editForm.classList.toggle('active');
        }

        function cancelEdit(id) {
            const editForm = document.getElementById('edit-' + id);
            editForm.classList.remove('active');
        }

        async function saveEdit(id) {
            const name = document.getElementById('edit-name-' + id).value.trim();
            const description = document.getElementById('edit-desc-' + id).value.trim();
            const url = extractSrcFromIframe(document.getElementById('edit-url-' + id).value.trim());
            const width = document.getElementById('edit-width-' + id).value.trim();
            const height = document.getElementById('edit-height-' + id).value.trim();

            const embed = {
                id: id,
                name: name,
                description: description,
                url: url,
                width: width,
                height: height
            };

            try {
                const response = await fetch('/api/grafana-embeds', {
                    method: 'PUT',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(embed)
                });
                
                if (response.ok) {
                    location.reload();
                } else {
                    alert('Failed to update dashboard');
                }
            } catch (error) {
                alert('Error: ' + error.message);
            }
        }

        async function deleteEmbed(id) {
            if (!confirm('Are you sure you want to delete this dashboard?')) {
                return;
            }

            try {
                const response = await fetch('/api/grafana-embeds?id=' + id, {
                    method: 'DELETE'
                });
                
                if (response.ok) {
                    location.reload();
                } else {
                    alert('Failed to delete dashboard');
                }
            } catch (error) {
                alert('Error: ' + error.message);
            }
        }
    </script>
</body>
</html>
`

	data := GrafanaDashboardsData{
		Title:    "Grafana Dashboards",
		User:     user,
		HostBase: hostBase,
		Protocol: protocol,
		Embeds:   embeds,
	}

	tmpl, err := template.New("dashboards").Parse(dashboardsHTML)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Render error", http.StatusInternalServerError)
		return
	}
}

func grafanaEmbedsAPIHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Get all embeds
		embedsLock.RLock()
		defer embedsLock.RUnlock()
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(grafanaEmbeds)
		
	case http.MethodPost:
		// Add new embed
		var embed GrafanaEmbed
		if err := json.NewDecoder(r.Body).Decode(&embed); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		
		embedsLock.Lock()
		grafanaEmbeds = append(grafanaEmbeds, embed)
		embedsLock.Unlock()
		
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(embed)
		
	case http.MethodPut:
		// Update existing embed
		var embed GrafanaEmbed
		if err := json.NewDecoder(r.Body).Decode(&embed); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		
		embedsLock.Lock()
		for i, e := range grafanaEmbeds {
			if e.ID == embed.ID {
				grafanaEmbeds[i] = embed
				embedsLock.Unlock()
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(embed)
				return
			}
		}
		embedsLock.Unlock()
		
		http.Error(w, "Embed not found", http.StatusNotFound)
		
	case http.MethodDelete:
		// Delete embed
		id := r.URL.Query().Get("id")
		if id == "" {
			http.Error(w, "ID required", http.StatusBadRequest)
			return
		}
		
		embedsLock.Lock()
		for i, e := range grafanaEmbeds {
			if e.ID == id {
				grafanaEmbeds = append(grafanaEmbeds[:i], grafanaEmbeds[i+1:]...)
				embedsLock.Unlock()
				w.WriteHeader(http.StatusOK)
				return
			}
		}
		embedsLock.Unlock()
		
		http.Error(w, "Embed not found", http.StatusNotFound)
		
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Header.Get("Remote-User")
	if user == "" {
		user = "Guest"
	}

	hostBase := os.Getenv("HOST_BASE")
	if hostBase == "" {
		hostBase = "local.test"
	}
	
	protocol := os.Getenv("PROTOCOL")
	if protocol == "" {
		protocol = "https"
	}

	aboutHTML := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>About - Emerald v4</title>
    <link rel="icon" type="image/jpeg" href="/favicon.ico">
    <link rel="stylesheet" href="/static/css/emerald.css">
    <style>
        .about-container {
            max-width: 1400px;
            margin: 0 auto;
            padding: 2rem;
        }
        .about-content {
            background: white;
            border-radius: 16px;
            padding: 2rem;
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.1);
            margin-bottom: 2rem;
        }
        .architecture-diagram {
            background: white;
            border-radius: 16px;
            padding: 2rem;
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.1);
            text-align: center;
        }
        .architecture-diagram img {
            max-width: 100%;
            height: auto;
            cursor: zoom-in;
            transition: transform 0.3s ease;
        }
        .architecture-diagram img:hover {
            transform: scale(1.02);
        }
        .diagram-note {
            margin-top: 1rem;
            padding: 1rem;
            background: #f0f8ff;
            border-left: 3px solid #007997;
            border-radius: 4px;
            text-align: left;
        }
        .diagram-note strong {
            color: #007997;
        }
        .about-content h2 {
            color: #244957;
            margin-bottom: 1rem;
        }
        .about-content h3 {
            color: #007997;
            margin-top: 1.5rem;
            margin-bottom: 0.5rem;
        }
        .about-content p, .about-content li {
            color: #5f6062;
            line-height: 1.6;
        }
        .back-link {
            display: inline-block;
            margin-bottom: 2rem;
            color: #007997;
            text-decoration: none;
            font-weight: 500;
        }
        .back-link:hover {
            color: #244957;
        }
        .tech-list {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 1rem;
            margin-top: 1rem;
        }
        .tech-item {
            padding: 0.5rem;
            background: #f5f5f5;
            border-left: 3px solid #7FBE41;
            border-radius: 4px;
        }
    </style>
</head>
<body>
    <header>
        <div class="header-content">
            <div class="logo-container">
                <img src="/logo.svg" alt="Greenlight Innovation" class="logo">
                <h1>Emerald</h1>
            </div>
            <nav class="nav-links">
                <a href="/" class="nav-link">Home</a>
                <a href="/grafana-dashboards" class="nav-link">Dashboards</a>
                <a href="/about" class="nav-link active">About</a>
            </nav>
            <div class="user-info">
                <img src="/api/avatar/{{.User}}" alt="Avatar" class="user-avatar">
                <span class="username">{{.User}}</span>
                <a href="https://auth.{{.HostBase}}/logout" class="logout-btn">Logout</a>
            </div>
        </div>
    </header>
    
    <main>
        <div class="about-container">
            <a href="/" class="back-link">← Back to Home</a>
            
            <div class="about-content">
                <h2>About Emerald v4 Platform</h2>
                <p>
                    <strong>Emerald v4</strong> is GreenLight Innovation's integrated application platform, providing secure, 
                    single sign-on access to various internal tools and services. Built with modern DevOps practices and 
                    security-first principles, this platform ensures seamless authentication and authorization across all 
                    integrated applications.
                </p>

                <h3>Key Features</h3>
                <ul>
                    <li><strong>Single Sign-On (SSO):</strong> Authenticate once to access all authorized applications</li>
                    <li><strong>Role-Based Access Control:</strong> Applications are displayed based on your group memberships</li>
                    <li><strong>User Avatar Support:</strong> Personalized avatars from LLDAP user profiles</li>
                    <li><strong>Secure Architecture:</strong> All traffic is encrypted and authenticated through Authelia</li>
                    <li><strong>Container-Based Deployment:</strong> Fully containerized with Docker for easy scaling</li>
                </ul>

                <h3>Technology Stack</h3>
                <div class="tech-list">
                    <div class="tech-item"><strong>Traefik:</strong> Reverse proxy and load balancer</div>
                    <div class="tech-item"><strong>Authelia:</strong> Authentication and authorization server</div>
                    <div class="tech-item"><strong>LLDAP:</strong> Lightweight LDAP directory service</div>
                    <div class="tech-item"><strong>Redis:</strong> Session storage and caching</div>
                    <div class="tech-item"><strong>Grafana:</strong> Monitoring and observability</div>
                    <div class="tech-item"><strong>JupyterLab:</strong> Data science environment</div>
                    <div class="tech-item"><strong>Go:</strong> Custom webapp backend</div>
                    <div class="tech-item"><strong>Docker:</strong> Container orchestration</div>
                </div>

                <h3>Security Features</h3>
                <ul>
                    <li>HTTPS/TLS encryption for all connections</li>
                    <li>Forward authentication middleware on all protected routes</li>
                    <li>LDAP-based user authentication with secure password policies</li>
                    <li>OAuth2/OIDC support for modern authentication flows</li>
                    <li>Session management with Redis for secure token storage</li>
                    <li>No direct exposure of backend services (LLDAP, Redis)</li>
                </ul>

                <h3>Access Control</h3>
                <p>Your access to applications is determined by your LDAP group memberships:</p>
                <ul>
                    <li><strong>lldap_admin:</strong> Full administrative access to all applications</li>
                    <li><strong>grafana:</strong> Access to Grafana monitoring dashboards</li>
                    <li><strong>jupyter:</strong> Access to JupyterLab data science environment</li>
                </ul>
            </div>

            <div class="architecture-diagram">
                <h2>System Architecture</h2>
                <p>The following diagram illustrates the complete system architecture and data flow:</p>
                <a href="/static/diagrams/architecture.svg" target="_blank" title="Click to view full size">
                    <img src="/static/diagrams/architecture.svg" alt="System Architecture Diagram">
                </a>
                <div class="diagram-note">
                    <strong>📊 Architecture Overview:</strong>
                    <ul style="margin-top: 0.5rem; margin-bottom: 0;">
                        <li><strong>Entry Point:</strong> All traffic enters through Traefik reverse proxy on port 7443</li>
                        <li><strong>Authentication:</strong> Authelia validates all requests using LLDAP user directory</li>
                        <li><strong>Session Management:</strong> Redis stores user sessions for fast access</li>
                        <li><strong>Applications:</strong> Protected behind authentication middleware</li>
                        <li><strong>Avatar System:</strong> Portal fetches user photos directly from LLDAP via GraphQL</li>
                    </ul>
                </div>
            </div>
        </div>
    </main>
    
    <footer>
        <p>Greenlight Innovation - Emerald v4 Platform</p>
    </footer>
</body>
</html>
`

	data := struct {
		User     string
		HostBase string
		Protocol string
	}{
		User:     user,
		HostBase: hostBase,
		Protocol: protocol,
	}

	tmpl, err := template.New("about").Parse(aboutHTML)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Render error", http.StatusInternalServerError)
		return
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK")
}

func logoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=31536000")
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 139.67 36.81"><defs><style>.a{fill:#5f6062;}.b{fill:#80bc00;}</style></defs><title>logo</title><path class="a" d="M50.2,9.14a6.285,6.285,0,0,0-2.5-.51A3.3,3.3,0,0,0,44.181,11.7a3.147,3.147,0,0,0,0,.445A3.211,3.211,0,0,0,47.118,15.6a3.12,3.12,0,0,0,.362.009,5.459,5.459,0,0,0,1.28-.14V12.94H46.7V11.39h3.92v5.23a12.649,12.649,0,0,1-3.14.5c-3.14,0-5.33-1.57-5.33-4.86s2-5.18,5.33-5.18a9.545,9.545,0,0,1,2.85.4Z"/><path class="a" d="M54.7,7.26h2.14c2.09,0,4.57-.07,4.57,2.63a2.211,2.211,0,0,1-2,2.25h0c.53,0,.84.57,1,1l1.56,3.8H59.84l-1.17-3c-.28-.72-.53-1-1.35-1H56.7v4h-2Zm2,4.15h.64c1,0,2-.14,2-1.35s-1.08-1.27-2-1.27H56.7Z"/><path class="a" d="M65.41,7.26h5.73V8.79H67.36v2.4h3.48v1.53H67.36v2.72h3.81v1.53H65.41Z"/><path class="a" d="M75.15,7.26h5.69V8.79H77.1v2.4h3.46v1.53H77.1v2.72h3.81v1.53H75.15Z"/><path class="a" d="M84.84,7.26h2.4l3.7,7.26h0V7.26h1.9v9.71H90.45L86.74,9.71h0v7.26h-1.9Z"/><path class="a" d="M97.1,7.26h1v8.88h3.89v.83H97.14Z"/><path class="a" d="M105.38,7.26h1v9.71h-1Z"/><path class="a" d="M117.3,12.55h-2.25v-.84h3.21v4.83a7.232,7.232,0,0,1-3,.6c-3.06,0-4.9-2-4.9-5a4.683,4.683,0,0,1,4.9-5,6.758,6.758,0,0,1,2.6.46l-.11.89a5.132,5.132,0,0,0-2.49-.52c-2.52,0-3.94,1.78-3.94,4.19s1.38,4.18,3.94,4.18a4.987,4.987,0,0,0,2-.34Z"/><path class="a" d="M122.69,7.26h1v4.3h4.91V7.26h1v9.71h-1V12.39h-4.91v4.58h-1Z"/><path class="a" d="M135.84,8.1h-2.86V7.26h6.69V8.1h-2.83v8.87h-1Z"/><path class="a" d="M43.13,24.97h.86v6.57h-.86Z"/><path class="a" d="M49.12,24.97h1.09l4.45,5.78h0V24.97h.86v6.57H54.39l-4.38-5.66h0v5.66h-.87Z"/><path class="a" d="M60.72,24.97h1.12l4.45,5.78h0V24.97h.87v6.57H65.98l-4.37-5.66h0v5.66h-.86Z"/><path class="a" d="M75.84,24.86c2.63,0,3.87,1.62,3.85,3.4,0,2-1.33,3.39-3.85,3.39s-3.82-1.38-3.85-3.39C71.92,26.48,73.17,24.86,75.84,24.86Zm-3,3.4a3,3,0,1,0,3.127-2.867c-.042,0-.085,0-.127,0a2.77,2.77,0,0,0-2.992,2.528A2.6,2.6,0,0,0,72.84,28.26Z"/><path class="a" d="M87.39,31.54h-.93l-3.25-6.57h.91l2.82,5.92,2.9-5.92h.85Z"/><path class="a" d="M96.91,24.97h1l3.47,6.57h-.9l-.94-1.76H95.13l-.94,1.76h-.84Zm.43.62-1.91,3.62h3.8Z"/><path class="a" d="M106.52,25.54h-2.58v-.57h6v.57h-2.58v6h-.87Z"/><path class="a" d="M114.24,24.97h.87v6.57h-.87Z"/><path class="a" d="M123.75,24.86c2.63,0,3.88,1.62,3.85,3.4,0,2-1.33,3.39-3.85,3.39s-3.82-1.38-3.85-3.39C119.84,26.48,121.12,24.86,123.75,24.86Zm-3,3.4a3,3,0,1,0,3.156-2.836c-.052,0-.1,0-.156,0a2.771,2.771,0,0,0-2.98,2.84Z"/><path class="a" d="M132.4,24.97h1.09l4.45,5.78h0V24.97h.9v6.57h-1.16l-4.38-5.66h0v5.66h-.87Z"/><rect class="a" x="43.01" y="20.97" width="95.84" height="0.35"/><path class="b" d="M0,18.39a18.42,18.42,0,0,0,36.84,0,18.809,18.809,0,0,0-.15-2.25l-5.25,3.67-.1-.15-1.7-2.58L11.77,29.59a11.8,11.8,0,0,1-1.19-.79L28.95,15.93l-2-2.62L8.21,26.47a11.983,11.983,0,0,1-.78-1.08L26.24,12.22,24.36,9.54,6.01,22.39a12.66,12.66,0,0,1-.36-1.38l18-12.56L21.77,5.77l5.17-3.65A18.172,18.172,0,0,0,18.41,0,18.421,18.421,0,0,0,0,18.39ZM15.39,31.05,31.31,19.9a2.2,2.2,0,0,1-.09.76A13,13,0,0,1,16.175,31.226l-.035-.006A6.005,6.005,0,0,1,15.39,31.05ZM5.46,17.16a5.469,5.469,0,0,1,.12-1A13,13,0,0,1,20.609,5.571l.051.009c.34.06.67.15,1,.23Z"/><path class="b" d="M30.84,14.61l4.65-3.4c.19.42.35.85.5,1.28L31.18,16A11.268,11.268,0,0,0,30.84,14.61Z"/><path class="b" d="M25.24,7.32l4.77-3.49a11.051,11.051,0,0,1,1,.91L26.37,8.13A13.594,13.594,0,0,0,25.24,7.32Z"/><path class="b" d="M28.74,10.49,33.2,7.22c.27.35.52.72.76,1.09L29.5,11.59A10.241,10.241,0,0,0,28.74,10.49Z"/></svg>`
	fmt.Fprintf(w, svg)
}

func faviconHandler(w http.ResponseWriter, r *http.Request) {
	// For now, return empty favicon. In production, you'd serve the actual icon file
	w.Header().Set("Content-Type", "image/x-icon")
	w.Header().Set("Cache-Control", "public, max-age=31536000")
	w.WriteHeader(http.StatusOK)
}

func avatarHandler(w http.ResponseWriter, r *http.Request) {
	// Extract username from URL path: /api/avatar/{username}
	username := strings.TrimPrefix(r.URL.Path, "/api/avatar/")
	if username == "" {
		http.Error(w, "Username required", http.StatusBadRequest)
		return
	}
	
	log.Printf("Avatar request for user: %s", username)

	// First, let's try to login to LLDAP and get a JWT token using admin credentials
	// Get password from environment variable
	adminPassword := os.Getenv("LLDAP_ADMIN_PASSWORD")
	if adminPassword == "" {
		adminPassword = "adminpassword123" // fallback for local dev
	}
	
	loginPayload := fmt.Sprintf(`{
		"username": "admin",
		"password": "%s"
	}`, adminPassword)

	loginReq, err := http.NewRequest("POST", "http://lldap:17170/auth/simple/login", bytes.NewBuffer([]byte(loginPayload)))
	if err != nil {
		log.Printf("Error creating login request: %v", err)
		w.Header().Set("Location", fmt.Sprintf("https://ui-avatars.com/api/?name=%s&background=7FBE41&color=fff", username))
		w.WriteHeader(http.StatusFound)
		return
	}
	loginReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	loginResp, err := client.Do(loginReq)
	if err != nil {
		log.Printf("Error logging in to LLDAP: %v", err)
		w.Header().Set("Location", fmt.Sprintf("https://ui-avatars.com/api/?name=%s&background=7FBE41&color=fff", username))
		w.WriteHeader(http.StatusFound)
		return
	}
	defer loginResp.Body.Close()

	// Extract JWT token from response
	var loginResult struct {
		Token string `json:"token"`
	}
	
	loginBody, _ := io.ReadAll(loginResp.Body)
	if err := json.Unmarshal(loginBody, &loginResult); err != nil {
		log.Printf("Error parsing login response: %v", err)
		w.Header().Set("Location", fmt.Sprintf("https://ui-avatars.com/api/?name=%s&background=7FBE41&color=fff", username))
		w.WriteHeader(http.StatusFound)
		return
	}

	// Now query for the user's avatar using the JWT token
	// Try to get more information about the user including avatar
	query := fmt.Sprintf(`{
		"query": "query { user(userId: \"%s\") { id displayName email avatar } }"
	}`, username)

	req, err := http.NewRequest("POST", "http://lldap:17170/api/graphql", bytes.NewBuffer([]byte(query)))
	if err != nil {
		log.Printf("Error creating GraphQL request: %v", err)
		w.Header().Set("Location", fmt.Sprintf("https://ui-avatars.com/api/?name=%s&background=7FBE41&color=fff", username))
		w.WriteHeader(http.StatusFound)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+loginResult.Token)
	
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error querying GraphQL: %v", err)
		w.Header().Set("Location", fmt.Sprintf("https://ui-avatars.com/api/?name=%s&background=7FBE41&color=fff", username))
		w.WriteHeader(http.StatusFound)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("GraphQL response for user %s: %s", username, string(body))
	
	var result struct {
		Data struct {
			User struct {
				ID          string  `json:"id"`
				DisplayName string  `json:"displayName"`
				Email       string  `json:"email"`
				Avatar      *string `json:"avatar"`
			} `json:"user"`
		} `json:"data"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("Error parsing GraphQL response: %v, body: %s", err, string(body))
		w.Header().Set("Location", fmt.Sprintf("https://ui-avatars.com/api/?name=%s&background=7FBE41&color=fff", username))
		w.WriteHeader(http.StatusFound)
		return
	}

	if result.Data.User.Avatar == nil || *result.Data.User.Avatar == "" {
		// No avatar found, use placeholder
		log.Printf("No avatar found for user %s (avatar field is empty/nil)", username)
		w.Header().Set("Location", fmt.Sprintf("https://ui-avatars.com/api/?name=%s&background=7FBE41&color=fff", username))
		w.WriteHeader(http.StatusFound)
		return
	}

	// The avatar is already base64 encoded, decode it
	avatarData, err := base64.StdEncoding.DecodeString(*result.Data.User.Avatar)
	if err != nil {
		log.Printf("Error decoding avatar: %v", err)
		w.Header().Set("Location", fmt.Sprintf("https://ui-avatars.com/api/?name=%s&background=7FBE41&color=fff", username))
		w.WriteHeader(http.StatusFound)
		return
	}

	// Return the actual image
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Write(avatarData)
}
