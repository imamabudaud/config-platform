# Config Platform

A modern configuration management platform with rollout capabilities, built with Go and a lightweight web UI.

## Architecture

The platform consists of two main components:

- **Config Server** - Go backend providing REST API for configuration management
- **UI Server** - Modern Vue 3 frontend with reactive components for admin users to manage configs

## Features

- **Configuration Management**: Versioned configurations with JSON schema validation
- **Rollout Strategies**: Pilot and Full rollout strategies with rule-based targeting
- **Role-Based Access Control**: Admin, Editor, and Viewer roles
- **Client Management**: Token-based authentication for applications
- **Real-time Monitoring**: Client heartbeat tracking and connection status
- **Multi-Environment Support**: Dev, Staging, and Production environments
- **Modern Frontend**: Vue 3 with Composition API for reactive, maintainable UI
- **Live Development**: Hot reload for frontend development

## Quick Start

### Prerequisites

- Go 1.21+ (for backend)
- Node.js 18+ and npm (for frontend)
- SQLite (default database, included with Go), will be stored on `config-server/data/` folder

### Running Locally

1. Clone the repository:
```bash
git clone <repository-url>
cd config-platform
```

2. Start the backend server:
```bash
cd config-server
go mod download
go run cmd/main.go
```

3. Start the frontend server (in another terminal):
```bash
cd ui-server
npm install
npm run dev
```

4. Access the application:
   - Web UI: http://localhost:3000
   - API: http://localhost:8080

5. Default login:
   - Username: `admin`
   - Password: `admin`


## Simulation Setup

1. Go to Apps page, create your app there, ie. `order-service` for `development` env

2. Create token, copy the value, paste to the `config-client/example/main.go` the token section.

3. Define Schema, for example put this in the left textarea to generate the schema
```json
{ "host": "127.0.0.1", "username": "postgres", "password": "postgres-pass"}
```
Generate the schema, and Submit.

3. Add config, first one is Full Rollout.
```json
{"host": "127.0.0.1", "username": "postgres", "password": "123Pass456"}
```
Select Full Release

6. Run config client on `config-client/example`, two terminal session

On terminal 1
```bash
cd config-client/example
go run . --version 1.0.0 --poll true
```

On terminal 2
```bash
cd config-client/example
go run . --version 1.2.0 --poll true
```
These two terminal session (client sessions) can be used to simulate Pilot Rollout based on rule matching (rule: `{"version":"1.2.0"}`)

7. Listen the stdout for the terminal 1 and 2, both should able to fetch config, and the value should be same.

8. Make another config version (Add Config)
```json
{"host": "127.0.0.1", "username": "postgres", "password": "correct-password"}
```

9. Choose Pilot Rollout with matching rule:
```json
{"version": "1.2.0"}
```
Submit

10. Listen to output terminal 1, it should print the previous version `password:123Pass456`

11. Listen to output terminal 2, it should match the rollout rule, hence the config it read should `password:correct-password`

12. Either "Go Full Rolout", so that terminal 1 and 2 got latest value `password:correct-password`, or Rollback so terminal 2 will get `password:123Pass456`

## Development Setup

### Backend Development

1. Navigate to the config server directory:
```bash
cd config-server
```

2. Install Go dependencies:
```bash
go mod download
```

3. Run the server:
```bash
go run cmd/main.go
```

4. For production build:
```bash
go build ./cmd/main.go
```

### Frontend Development

1. Navigate to the UI server directory:
```bash
cd ui-server
```

2. Install dependencies:
```bash
npm install
```

3. Start development server:
```bash
npm run dev
```

4. Build for production:
```bash
npm run build
```

5. Preview production build:
```bash
npm run preview
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/login` - User login

### Applications
- `GET /api/v1/apps` - List applications
- `POST /api/v1/apps` - Create application
- `GET /api/v1/apps/{app}/{env}/config` - Get latest config
- `POST /api/v1/apps/{app}/{env}/config` - Create/update config
- `GET /api/v1/apps/{app}/{env}/config/{version}` - Get specific version
- `GET /api/v1/apps/{app}/{env}/config/diff` - Compare versions
- `POST /api/v1/apps/{app}/{env}/rollout` - Start rollout
- `GET /api/v1/apps/{app}/{env}/rollout/status` - Check rollout status
- `POST /api/v1/apps/{app}/{env}/rollout/promote` - Promote pilot to full rollout

### Client Endpoints
- `GET /api/v1/client/{app}/config` - Get config (with targeting)
- `POST /api/v1/client/{app}/heartbeat` - Send client heartbeat

### Management
- `GET /api/v1/clients` - List connected clients
- `POST /api/v1/apps/{app}/{env}/tokens` - Generate app token
- `DELETE /api/v1/apps/{app}/{env}/tokens/{token}` - Remove token
- `GET /api/v1/users` - List users
- `POST /api/v1/users` - Create user
- `DELETE /api/v1/users/{id}` - Delete user
- `GET /api/v1/environments` - Get available environments

## Rollout Strategies

### Pilot Rollout
- **Phase 1**: Deploy to clients matching specific rules (e.g., region, environment)
- **Phase 2**: Promote to full rollout for all clients
- **Rules**: JSON-based targeting (e.g., `{"region": "us-west", "environment": "production"}`)

### Full Rollout
- **Immediate**: Deploy to 100% of clients
- **No Rules**: All clients receive the configuration immediately

## Client SDK

### Go Client

```go
package main

import (
    "github.com/temporal/config-client"
    "time"
)

func main() {
    client := configclient.NewClient(
        "http://localhost:8080",
        "my-app",
        "your-app-token",
    )
    
    // Set client metadata for targeting
    client.SetMetadata("region", "us-west-2")
    client.SetMetadata("version", "1.0.0")
    
    // Start heartbeat
    client.StartHeartbeat("1.0.0", 30*time.Second)
    
    // Get configuration
    config, err := client.GetConfig()
    if err != nil {
        panic(err)
    }
    
    fmt.Printf("Config version: %d\n", config.Version)
}
```

## Configuration

The config server can be configured via environment variables or config file:

*config.yaml*
```yaml
server:
  port: "8080"

database:
  driver: "sqlite"  # sqlite, mysql, postgres
  database: "config.db"

jwt:
  secret: "your-secret-key"
  expiration: 24  # hours

app:
  environments: ["dev", "staging", "production"]
```

The `app.environments` are predefined env to make the system simpler (no need to maintain these).

The RBAC is controlled in *rbac.yaml*. If you add new route, ensure the permission is setup in this file. 

## Database Support

- **SQLite** (tested): File-based, perfect for development and small deployments
- **MySQL** (TODO): Production-ready relational database
- **PostgreSQL** (TODO): Advanced features and better JSON support

## Security

- JWT-based authentication with configurable expiration
- Role-based access control (RBAC) via YAML configuration
- Client token validation against specific applications
- Environment-based access control

## Development Workflow

### Live Development

The frontend development server provides hot reload:

- **Frontend changes** (Vue components, CSS, JS) are immediately visible
- **Backend changes** require restarting the Go server
- **Database changes** are handled via GORM auto-migration

### Development Commands

```bash
# Backend
cd config-server
go run cmd/main.go

# Frontend
cd ui-server
npm run dev          # Start development server
npm run build        # Build for production
npm run preview      # Preview production build
```
## Environment Management

The platform supports multiple environments:

- **Dev**: Development environment
- **Staging**: Pre-production testing
- **Production**: Live production environment

Each environment maintains separate:
- Configuration versions
- Rollout strategies
- Application tokens
- Client connections

## Bugs and Question

If you found bugs, just create PR of Issue. Some bugs might happened, since this is just excercise for my brain to avoid brain-rot. 