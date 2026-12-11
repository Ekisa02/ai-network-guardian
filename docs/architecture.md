# Architecture Overview

AI Network Guardian is composed of small layers:

- HTTP API (Gin): exposes ingestion, alert, and policy endpoints.
- Core Service: coordinates persistence, scoring, and alerting logic.
- Store (Gorm): models for Flow, Alert, Policy persisted to SQLite (or other Gorm-supported DB).
- AI (scorer): pluggable component where real ML models can be integrated. Currently a heuristic.

The design favors testability: scorer is injected, DB can be an in-memory SQLite for tests.
