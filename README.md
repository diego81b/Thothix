# Thothix Messaging Platform

[![Docker](https://img.shields.io/badge/Docker-Ready-blue?style=flat&logo=docker)](https://docker.com)
[![Go](https://img.shields.io/badge/Go-1.27.5-blue?style=flat&logo=go)](https://golang.org)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-17.12-blue?style=flat&logo=postgresql)](https://postgresql.org)

Thothix is a modern enterprise messaging platform that enables project management, group chats, and private 1:1 conversations. Built with containerized microservices architecture.

## 🚀 GitHub Repository

```bash
# Clone the repository
git clone https://github.com/diego81b/Thothix.git
cd Thothix
```

## 📋 Table of Contents

- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Docker Configuration](#docker-configuration)
- [Useful Docker Commands](#useful-docker-commands)
- [Database Verification Tools](#database-verification-tools)
- [Development](#development)
- [API Reference](#api-reference)
- [Contributing](#contributing)

## 📖 Additional Documentation

- **[⚡ Backend Documentation](./backend/README.md)** - Complete Go API documentation, data models, and development guide
- **[� CI/CD & GitHub Actions](./docs/CI_CD_GITHUB_ACTIONS.md)** - Comprehensive guide for workflows and secrets
- **[🐳 Docker Guide](./docs/DOCKER_MODERNIZATION.md)** - Docker architecture updates and migration guide
- **[🌍 Node.js Automation](./docs/NODE_JS_GUIDE.md)** - Cross-platform automation with Node.js/Zx
- **[📝 Changelog](./CHANGELOG.md)** - Project history and version updates
- **[🔑 Keycloak](./docs/KEYCLOAK.md)** - Sign-in server: development, production and token contract

## 🏗️ Architecture

### Technology Stack

- **Frontend**: Vue.js 3 + Nuxt.js + Nuxt UI
- **Backend**: Go + Gin Framework + GORM
- **Database**: PostgreSQL 17.12
- **File Storage**: MinIO (S3-compatible)
- **Orchestration**: Kubernetes
- **Containerization**: Docker

### Service Structure

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  thothix-web    │    │  thothix-api    │    │ thothix-postgres│
│   (Nuxt.js)     │───▶│     (Go/Gin)    │───▶│   (Database)    │
│   Port: 30001   │    │   Port: 30000   │    │   Port: 5432    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
                       ┌─────────────────┐
                       │  thothix-minio  │
                       │ (File Storage)  │
                       │   Port: 30002   │
                       │ Console: 30003  │
                       └─────────────────┘
```

> 🚀 **Recent Updates**: Docker configuration has been modernized with multi-stage builds and consistent naming conventions. See [Docker Modernization Guide](./docs/DOCKER_MODERNIZATION.md) for details.

### Main Features

- 💼 **Project Management**: Creation and administration of enterprise projects
- 👥 **Group Chats**: Public and private channels for projects
- 💬 **1:1 Messages**: Private conversations between users
- 📁 **File Sharing**: Document upload and sharing via MinIO
- 🔐 **User Management**: Authentication and authorization system
- 📱 **Responsive**: Interface optimized for desktop and mobile

## 🚀 Prerequisites

- [Docker](https://docs.docker.com/get-docker/) (Engine 28.0+)
- [Docker Compose](https://docs.docker.com/compose/install/) (version 2.0+)
- Git

### Installation Verification

```bash
docker --version
docker compose version
```

## ⚡ Quick Start

### 1. Repository Clone

```bash
git clone <repository-url>
cd Thothix
```

### 2. Install Node.js Dependencies

```bash
# Install Node.js from https://nodejs.org/
npm install
```

### 3. Environment Configuration

```bash
# Copy and configure environment variables
cp .env.example .env
notepad .env  # or your preferred editor
```

**Configure your `.env` file with your credentials:**

📋 **Reference**: See [`.env.example`](./.env.example) for all available configuration options including:

- Database settings
- Clerk authentication keys
- Application configuration
- Keycloak production variables, commented out (see [`docs/KEYCLOAK.md`](./docs/KEYCLOAK.md))

⚠️ **Security Note**: Never commit the `.env` file to version control. It's already included in `.gitignore`.

### 4. Development Commands

```bash
# Format code
npm run format

# Run pre-commit checks
npm run pre-commit

# Start development environment
npm run dev

# Check database
npm run db:status
```

**All commands are natively cross-platform with Node.js!** 🎯

### 3. Start the complete stack

```bash
# Start all services (development mode)
npm run dev

# Verify all containers are running
docker compose ps
```

`npm run dev` adds the development overlay [`docker-compose.dev.yml`](./docker-compose.dev.yml): the API restarts when you save a Go file, Keycloak starts, and the API, database and Keycloak ports are published on `127.0.0.1` only. `docker compose up` without the overlay, and `npm run prod` until [issue 23](https://github.com/diego81b/Thothix/issues/23), publish no ports.

A save that does not compile leaves the previous version of the API running and the container healthy. The compile error appears in `npm run dev:logs`.

### 4. Database initialization

The API creates and updates the database tables when it starts, so there is no migration command to run. If this fails, the API does not start: see [`docs/DB_MIGRATION.md`](./docs/DB_MIGRATION.md).

If your development database volume predates Keycloak, create its database once, with the stack running (bash or PowerShell). Your data stays.

```bash
docker exec thothix-postgres-dev sh -c 'createdb -U $POSTGRES_USER keycloak'
```

### 5. Access services

| Service           | URL                                         | Credentials        |
| ----------------- | ------------------------------------------- | ------------------ |
| **API Swagger**   | <http://localhost:30000/swagger/index.html> | -                  |
| **Thothix Web**   | <http://localhost:30001>                    | -                  |
| **MinIO Console** | <http://localhost:30002>                    | your own values    |
| **Keycloak**      | <http://localhost:8081/admin>               | `admin` / `admin`, development only |
| **pgAdmin**       | <http://localhost:5432>                     | your own values    |

---

## ⚙️ Docker Configuration

### 📋 Configuration Files

**Docker Compose:**

- 🔧 [`docker-compose.yml`](./docker-compose.yml) - Base configuration, publishes no ports
- 🔁 [`docker-compose.dev.yml`](./docker-compose.dev.yml) - Development overlay: auto-restart and local ports
- 🚀 [`docker-compose.prod.yml`](./docker-compose.prod.yml) - Production configuration
- 🔑 [`docker-compose.keycloak.yml`](./docker-compose.keycloak.yml) - Optional production Keycloak, see [`docs/KEYCLOAK.md`](./docs/KEYCLOAK.md)

**Dockerfiles:**

- 🐳 [`Dockerfile.backend`](./Dockerfile.backend) - API backend (multi-stage)
- 🐳 [`backend/Dockerfile.backend`](./backend/Dockerfile.backend) - Alternative backend location
- 🗄️ [`Dockerfile.postgres`](./Dockerfile.postgres) - PostgreSQL database (multi-stage)

**Environment:**

- ⚙️ [`.env.example`](./.env.example) - Environment variables template

### 🎯 Key Features

- **Multi-Stage Builds**: Optimized for development and production
- **Consistent Naming**: `-dev` suffix for development, `-prod` for production
- **Health Checks**: Built-in monitoring for all services
- **Volume Management**: Persistent data storage
- **Network Isolation**: Secure inter-service communication

📖 **Detailed Guide**: See [Docker Modernization Guide](./docs/DOCKER_MODERNIZATION.md) for migration details and best practices.

## 🛠️ Useful Docker Commands

### Development Commands

```bash
# Avvia tutti i servizi in background (development mode)
npm run dev

# Avvia tutti i servizi in produzione
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d

# Ferma e rimuove container, network e volumi definiti
docker compose down

# Build di tutte le immagini per development
docker compose build

# Build di tutte le immagini per production
docker compose -f docker-compose.yml -f docker-compose.prod.yml build

# Lista immagini Thothix
docker images | findstr thothix

# Push al registry (quando configurato)
docker push thothix/api:1.0.0-dev
docker push thothix/api:1.0.0-prod
docker push thothix/postgres:17.12-thothix1.0-dev
docker push thothix/postgres:17.12-thothix1.0-prod

# Inspect metadata delle immagini
docker inspect thothix/api:1.0.0-dev --format="{{json .Config.Labels}}"
docker inspect thothix/postgres:17.12-thothix1.0-prod --format="{{json .Config.Labels}}"
```

### Build e deployment immagini

```bash
# Ricostruisci solo l'API
docker-compose build thothix-api

# Ricostruisci solo il database
docker-compose build postgres

# Ricostruisci TUTTE le immagini
docker-compose build

# Rinomina / crea tag aggiuntivo
docker tag thothix/api:1.0.0  thothix/api:latest

# Pubblica su registry (se configurato)
docker push thothix/api:1.0.0
docker push thothix/postgres:17.12-thothix1.0
```

### Aggiornamento Swagger

```bash
# Genera (o rigenera) la doc. OpenAPI dai commenti @swagger
cd backend
swag init -g main.go

# Riavvia solo il servizio API (con doc aggiornata)
docker compose restart thothix-api
```

### Logging e debug

```bash
# Segui i log del servizio API
docker compose logs -f thothix-api

# Segui i log del servizio Postgres
docker compose logs -f postgres

# Esegui una shell interattiva nel container API
docker compose exec thothix-api sh
```

### Gestione servizi

```bash
# Avvia tutti i servizi
npm run dev

# Avvia servizi specifici
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d postgres

# Rebuild dell'API (dipendenze o Dockerfile cambiati)
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build thothix-api
```

### Debugging

These commands are written for bash. On Windows, use `npm run db:connect` for an interactive SQL session.

```bash
# Log dell'API Go
docker-compose logs -f thothix-api

# Accesso shell API container
docker-compose exec thothix-api sh

# Accesso shell database
docker-compose exec postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
```

### Database operations

These commands are written for bash. On Windows, use `npm run db:connect` for an interactive SQL session.

```bash
# Backup database
docker-compose exec -T postgres sh -c 'pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB"' > backup_$(date +%Y%m%d).sql

# Restore database
docker-compose exec -T postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < backup.sql

# Reset database
docker-compose down -v
npm run dev
```

## 🔍 Database Verification Tools

### Database Operations

The project includes cross-platform database utilities via npm scripts:

```bash
# Check database status
npm run db:status

# Connect to database interactively
npm run db:connect

# List all tables
npm run db:tables

# Verify BaseModel alignment (all tables should have 3 columns)
npm run db:check

# Advanced operations (direct Zx script usage)
npx zx scripts/db-verify.mjs check-table users
npx zx scripts/db-verify.mjs has-field users email
npx zx scripts/db-verify.mjs missing-field users disabled_at
```

**Cross-platform**: Same commands work on Windows, Linux, and macOS! 🌍

### Manual SQL Commands

To execute SQL commands directly:

These commands are written for bash. On Windows, use `npm run db:connect` for an interactive SQL session.

```bash
# Direct database connection
docker-compose exec postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'

# Execute single command
docker-compose exec postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT version();"'
```

For more details on verification commands, see `docs/DB_MIGRATION.md`.

## 💻 Development

### Project Structure

```
thothix/
├── backend/                 # Go API + Gin (see backend/README.md)
├── frontend/                # Nuxt.js app
├── scripts/                 # Development automation (Node.js/Zx)
├── docker-compose.yml       # Base services
├── docker-compose.dev.yml   # Development overlay
└── README.md               # This file
```

### Backend Development

**For detailed backend documentation, API reference, data models, and development guide:**

📖 **[Backend Documentation →](./backend/README.md)**

Quick backend commands:
```bash
# Backend development via npm scripts
npm run format      # Format Go code
npm run lint        # Run golangci-lint
npm run test        # Run Go tests
npm run pre-commit  # Complete checks

# Direct backend development
cd backend
go mod tidy
go run main.go
```

### Development Tools

The project uses modern Node.js/Zx automation for all development tasks:

```bash
# Development workflow
npm run format      # Format Go code
npm run lint        # Run golangci-lint
npm run test        # Run Go tests
npm run pre-commit  # Complete pre-commit checks

# Environment management
npm run dev         # Start development environment
npm run dev:down    # Stop development environment
npm run prod        # Deploy to production

# Database operations
npm run db:status   # Check database status
npm run db:check    # Verify BaseModel schema
```

**Modern Automation:**

- Cross-platform Node.js/Zx scripts work on Windows, Linux, macOS
- Zero logic duplication - single codebase for all platforms
- NPM scripts provide familiar, universal interface
- Integrated with VS Code tasks (Ctrl+Shift+P → "Tasks: Run Task")

For complete development details, see [NODE_JS_GUIDE.md](./docs/NODE_JS_GUIDE.md).

### Authentication Integration

Thothix uses Clerk for secure authentication. For complete setup and integration guide, see [CLERK_INTEGRATION.md](./docs/CLERK_INTEGRATION.md).

Keycloak also runs in the development stack. The API still signs users in with Clerk and starts accepting Keycloak tokens with [issue 31](https://github.com/diego81b/Thothix/issues/31). The realm, the test users and the token contract are in [`docs/KEYCLOAK.md`](./docs/KEYCLOAK.md).

### Hot Reload

- **Frontend**: Nuxt with automatic hot reload
- **Backend**: Air for Go server auto-restart (via npm scripts)
- **Database**: Persists through Docker volumes

### Testing

```bash
# Go backend tests (via npm)
npm run test

# Go backend tests (via Docker)
docker compose exec thothix-api go test ./...
```

The Keycloak checks also run in CI: the Node checks in the `docker-compose-test` job, and the Go test in `test-backend`, which runs `go test ./...`. The Go test needs Docker and takes about three minutes:

```bash
# Realm, compose and production configuration checks
node --test scripts/compose.test.mjs scripts/keycloak.test.mjs

# Token and persistence checks against a real Keycloak
cd backend
go test ./internal/shared/testing -run TestKeycloakIntegration -count=1 -v
```

## 📡 API Reference

**For complete API documentation, endpoints, and examples:**

📖 **[Backend API Documentation →](./backend/README.md#api-reference)**

### Quick API Access

- **Swagger UI**: `http://localhost:30000/swagger/index.html`
- **API Base**: `http://localhost:30000/api/v1`
- **Health Check**: `http://localhost:30000/health`

### Authentication & RBAC

Thothix uses **Clerk** for authentication and implements a simplified **Role-Based Access Control (RBAC)** system.

**For complete authentication and RBAC documentation:**

- 📖 **[Backend RBAC Guide →](./backend/RBAC_SIMPLIFIED.md)**
- 📖 **[Clerk Integration Guide →](./docs/CLERK_INTEGRATION.md)**

---

## 🤝 Contributing


1. Fork the repository
2. Create a feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

---

## 🚀 Release & Changelog

When releasing a new version, update the [`CHANGELOG.md`](./CHANGELOG.md) manually at the top of the file, following this format:

```markdown
## vX.Y.Z Short Release Title (YYYY-MM-DD)

### **type: short summary of the main change**

- Bullet points describing the main changes, fixes, or features
```

**Example:**

```markdown
## v0.0.13 Add Automated Version Bump and Changelog Workflow (2025-07-09)

### **feat: introduce GitHub Actions workflow for versioning and changelog**

- Added workflow for automated version bump and changelog update
- Integrated versioning and PR automation
```

**Guidelines:**
- Always add the newest release at the top.
- Use a clear, human-readable title and date.
- Summarize the main change in the `###` heading.
- Use bullet points for details.
- Keep the changelog readable for both users and developers.

Automated workflows will handle version bump and PR creation, but the changelog should be updated manually for clarity and quality.

---

## 📄 License

[![License: AGPL v3](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](https://www.gnu.org/licenses/agpl-3.0)

---

## 👥 Team

- **Diego** - [@diego81b](https://github.com/diego81b) - Initial development and architecture

## 📚 Roadmap

The work plan lives on GitHub and is kept up to date there:

- [Milestones](https://github.com/diego81b/Thothix/milestones): the three stages and the order of work in each
- [Thothix Board](https://github.com/users/diego81b/projects/3): the status of every issue

To contribute to the project, see the [developer guide](./docs/CONTRIBUTING.md).

---

## 🌍 Multi-Environment Management

Thothix supports multiple deployment environments using a single unified environment file.

### Environment Configuration

```bash
.env                    # Unified configuration for all environments
                       # Copy from .env.example and customize per environment
```

**Environment-specific settings are controlled by variables in your `.env` file:**

- `ENVIRONMENT=development|production`
- `GIN_MODE=debug|release`
- Different Clerk keys (test vs live)

### Deployment Commands

```bash
# Development
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build

# Production
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build

# Using npm scripts for environment management
npm run dev         # Development
npm run prod        # Production
```

### Environment Variables

Each environment file should contain:

- **Database credentials** (different per environment)
- **Clerk API keys** (development vs production)
- **Application settings** (debug mode, logging level)
- **External service URLs** (different endpoints per environment)

### Security Notes

- ⚠️ **Never commit production secrets** to version control
- ✅ Use `.env.local` for local overrides (ignored by git)
- ✅ Store production secrets in a secrets manager
- ✅ Use different database names/passwords per environment

---
