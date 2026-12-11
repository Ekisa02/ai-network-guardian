# AI Network Guardian

AI Network Guardian is a lightweight, extensible platform for AI-powered network security. Built in Go with Gin for the HTTP API and Gorm for persistence, it demonstrates packet/flow ingestion, anomaly scoring via a simple ML model shim, policies, alerts, and integrations.

Quick start

1. Install dependencies:

   go mod tidy

2. Run locally (SQLite):

   go run ./cmd/server

3. API endpoints

   - POST /api/v1/ingest : ingest flow/event
   - GET  /api/v1/alerts : list alerts
   - POST /api/v1/policies : create policy

Project layout

- cmd/server: HTTP server entrypoint
- internal/api: Gin handlers and routing
- internal/core: core services (ingest, scoring, alerting)
- internal/store: Gorm models and DB access
- internal/ai: small, testable anomaly scorer
- docs: architecture and API examples
- tests: unit tests

Design goals

- Minimal, clear example of integrating AI scoring with network events
- Testable components and DI-friendly services
- Concise and extensible codebase
