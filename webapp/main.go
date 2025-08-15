package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
)

type PageData struct {
	Title    string
	User     string
	Apps     []App
	HostBase string
}

type App struct {
	Name        string
	Description string
	URL         string
	Icon        string
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Title}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            flex-direction: column;
        }
        header {
            background: rgba(255, 255, 255, 0.1);
            backdrop-filter: blur(10px);
            padding: 1.5rem 2rem;
            border-bottom: 1px solid rgba(255, 255, 255, 0.2);
        }
        .header-content {
            max-width: 1200px;
            margin: 0 auto;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        h1 {
            color: white;
            font-size: 1.8rem;
            font-weight: 600;
        }
        .user-info {
            color: white;
            font-size: 0.9rem;
            background: rgba(255, 255, 255, 0.2);
            padding: 0.5rem 1rem;
            border-radius: 20px;
        }
        main {
            flex: 1;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 2rem;
        }
        .container {
            max-width: 1200px;
            width: 100%;
        }
        .welcome {
            text-align: center;
            color: white;
            margin-bottom: 3rem;
        }
        .welcome h2 {
            font-size: 2.5rem;
            margin-bottom: 0.5rem;
        }
        .welcome p {
            font-size: 1.1rem;
            opacity: 0.9;
        }
        .apps-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
            gap: 2rem;
            padding: 0 1rem;
        }
        .app-card {
            background: rgba(255, 255, 255, 0.95);
            border-radius: 16px;
            padding: 2rem;
            text-decoration: none;
            color: inherit;
            transition: all 0.3s ease;
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
            position: relative;
            overflow: hidden;
        }
        .app-card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            right: 0;
            height: 4px;
            background: linear-gradient(90deg, #667eea, #764ba2);
            transform: scaleX(0);
            transition: transform 0.3s ease;
        }
        .app-card:hover {
            transform: translateY(-5px);
            box-shadow: 0 15px 40px rgba(0, 0, 0, 0.3);
        }
        .app-card:hover::before {
            transform: scaleX(1);
        }
        .app-icon {
            font-size: 3rem;
            margin-bottom: 1rem;
        }
        .app-name {
            font-size: 1.4rem;
            font-weight: 600;
            margin-bottom: 0.5rem;
            color: #333;
        }
        .app-description {
            color: #666;
            font-size: 0.95rem;
            line-height: 1.5;
        }
        footer {
            text-align: center;
            padding: 2rem;
            color: white;
            opacity: 0.8;
            font-size: 0.9rem;
        }
    </style>
</head>
<body>
    <header>
        <div class="header-content">
            <h1>🏠 Application Portal</h1>
            {{if .User}}
            <div class="user-info">👤 {{.User}}</div>
            {{end}}
        </div>
    </header>
    
    <main>
        <div class="container">
            <div class="welcome">
                <h2>Welcome to Your Applications</h2>
                <p>Select an application below to get started</p>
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
        <p>Secured by Authelia | Protected by Traefik</p>
    </footer>
</body>
</html>
`

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	hostBase := os.Getenv("HOST_BASE")
	if hostBase == "" {
		hostBase = "127.0.0.1.nip.io:7443"
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)

	log.Printf("Starting webapp on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Header.Get("Remote-User")
	if user == "" {
		user = "Guest"
	}

	hostBase := os.Getenv("HOST_BASE")
	if hostBase == "" {
		hostBase = "127.0.0.1.nip.io:7443"
	}

	data := PageData{
		Title: "Application Portal",
		User:  user,
		Apps: []App{
			{
				Name:        "Grafana",
				Description: "Data visualization and monitoring dashboards with full SSO integration",
				URL:         fmt.Sprintf("https://grafana.%s", hostBase),
				Icon:        "📊",
			},
			{
				Name:        "Traefik Dashboard",
				Description: "Reverse proxy and load balancer dashboard for monitoring routes and services",
				URL:         fmt.Sprintf("https://traefik.%s", hostBase),
				Icon:        "🚦",
			},
			{
				Name:        "Sample App 1",
				Description: "Whoami application showing request headers and server information",
				URL:         fmt.Sprintf("https://app1.%s", hostBase),
				Icon:        "🔍",
			},
			{
				Name:        "Sample App 3",
				Description: "Static HTML demo application for testing authentication flow",
				URL:         fmt.Sprintf("https://app3.%s", hostBase),
				Icon:        "📄",
			},
			{
				Name:        "Authelia Portal",
				Description: "Authentication portal for managing your session and security settings",
				URL:         fmt.Sprintf("https://auth.%s", hostBase),
				Icon:        "🔐",
			},
		},
		HostBase: hostBase,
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

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK")
}