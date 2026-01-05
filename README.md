# LUHUD: Lightweight Unified Health & Uptime Dashboard

Monitoring without ceremony.

## 🚀 Quick Start

### Prerequisites
- Go 1.22+
- PostgreSQL
- Redis

### Setup
1. Clone the repo
2. Create your `.env` file from `.env.example`:
   ```bash
   cp .env.example .env
   ```
3. Run migrations against your Postgres instance:
   ```sql
   -- Use migrations/0001_init.sql
   ```
4. Start the application:
   ```bash
   go run cmd/luhud/main.go
   ```

### 🔍 Features
- **HTTP/TCP Monitoring**: Periodically check your services.
- **HTMX Dashboard**: Real-time updates without the bloat of a SPA.
- **Prometheus Metrics**: Built-in `/metrics` endpoint for Grafana integration.
- **Micro-animations**: Premium look & feel with glassmorphism design.

## 🏗️ Architecture
- **cmd/luhud**: Application entry point.
- **internal/monitor**: The engine that runs periodic checks.
- **internal/store**: PostgreSQL & Redis storage layer.
- **internal/api**: REST API and UI Handlers.
- **web/templates**: HTMX-powered Go templates.

## 🏷️ Future Roadmap
- [ ] gRPC Check support
- [ ] Discord/Slack Webhook alerts
- [ ] Maintenance window scheduling
- [ ] RBAC Authentication
