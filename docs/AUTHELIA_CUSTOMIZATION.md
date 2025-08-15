# Authelia Login Page Customization

## Current Authelia Version Limitations

The current version of Authelia has limited built-in theme customization options. Here are the available approaches:

## Option 1: Built-in Theme Selection

Edit `config/configuration.yml`:
```yaml
theme: dark  # or 'light', 'grey', 'auto'
```

## Option 2: Custom CSS Injection (Advanced)

You can inject custom CSS by:

1. **Using a reverse proxy** - Traefik can inject custom headers/content
2. **Building a custom Authelia image** with your theme
3. **Using browser extensions** for local development

## Option 3: Build Custom Authelia Image

Create a `Dockerfile.authelia-custom`:
```dockerfile
FROM authelia/authelia:latest

# Copy custom assets
COPY ./theme/custom.css /app/web/public/css/
COPY ./theme/logo.png /app/web/public/img/

# Rebuild with custom theme
```

## Option 4: Frontend Proxy Solution

Create a simple proxy that injects custom CSS:

```javascript
// Simple Node.js proxy to inject custom styles
const express = require('express');
const httpProxy = require('http-proxy-middleware');

const app = express();

app.use('/', httpProxy({
  target: 'http://authelia:9091',
  changeOrigin: true,
  onProxyRes: (proxyRes, req, res) => {
    // Inject custom CSS
    if (req.path === '/') {
      let body = '';
      proxyRes.on('data', (chunk) => {
        body += chunk;
      });
      proxyRes.on('end', () => {
        body = body.replace('</head>', 
          '<link rel="stylesheet" href="/custom.css"></head>');
        res.end(body);
      });
    }
  }
}));
```

## Option 5: Wait for Authelia v5

Authelia v5 (upcoming) will have better theming support with:
- Custom logo uploads
- Color scheme customization
- Custom CSS support
- Branding options

## Current Workaround: Brand the Portal Page

Since full login page customization is limited, you can:

1. **Brand your application portal** (webapp) heavily
2. **Use consistent colors** across your apps
3. **Add a custom "login" page** before Authelia that explains the system

## Simple Branding You CAN Do Now:

### 1. Change Theme Mode
```yaml
# config/configuration.yml
theme: dark  # Choose: light, dark, grey, auto
```

### 2. Customize Email Templates
Authelia allows customizing notification emails:
```
config/
  notifications/
    IdentityVerification.html
    PasswordReset.html
```

### 3. Custom Domain Names
Use branded domain names:
- `login.yourcompany.com` instead of `auth.127.0.0.1.nip.io`
- `portal.yourcompany.com` instead of `home.127.0.0.1.nip.io`

### 4. Pre-Login Landing Page
Create a custom landing page that redirects to Authelia:

```html
<!DOCTYPE html>
<html>
<head>
  <title>Company Portal</title>
  <style>
    body {
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      display: flex;
      justify-content: center;
      align-items: center;
      height: 100vh;
    }
    .login-box {
      background: white;
      padding: 3rem;
      border-radius: 16px;
      text-align: center;
    }
    .logo {
      font-size: 3rem;
      margin-bottom: 1rem;
    }
    .login-btn {
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      color: white;
      padding: 1rem 2rem;
      border: none;
      border-radius: 8px;
      font-size: 1.2rem;
      cursor: pointer;
      text-decoration: none;
      display: inline-block;
      margin-top: 1rem;
    }
  </style>
</head>
<body>
  <div class="login-box">
    <div class="logo">🏠</div>
    <h1>Welcome to Company Portal</h1>
    <p>Secure access to all your applications</p>
    <a href="https://auth.127.0.0.1.nip.io:7443" class="login-btn">
      Sign In with Company Account
    </a>
  </div>
</body>
</html>
```

## Recommended Approach

For now, the best approach is:

1. **Keep Authelia's default login page** (it's secure and well-tested)
2. **Heavily customize your webapp portal** to match your brand
3. **Use consistent theming** across all your applications
4. **Set theme to 'dark' or 'light'** to match your brand colors

The webapp portal (home page) is fully customizable and that's where users spend most of their time after login.