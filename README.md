# Stocky Backend Assignment (Golang)

This project implements the backend assignment using **Golang**, **Gin**, and **Logrus**.

## Features

- `POST /reward` records reward events with idempotency protection.
- `GET /today-stocks/{userId}` returns today's rewards and per-stock totals.
- `GET /historical-inr/{userId}` returns historical day-wise INR valuation (up to yesterday).
- `GET /stats/{userId}` returns today's rewarded shares + current portfolio INR value.
- `GET /portfolio/{userId}` (bonus) returns holdings with real-time INR valuation.

## Tech Stack

- Go 1.22+
- Gin (github.com/gin-gonic/gin)
- Logrus (github.com/sirupsen/logrus)
- PostgreSQL (assignment DB)

## Project Structure

- cmd/server/main.go - app bootstrap and routing
- internal/handler - HTTP handlers + middleware
- internal/service - domain logic (rewarding, valuation, price freshness)
- internal/repository - PostgreSQL queries
- migrations/001_init.sql - schema and relationships
- docs/postman_collection.json - Postman API collection

## Database Schema

Core tables:

- reward_events: user reward event log with unique idempotency_key
- ledger_transactions + ledger_entries: double-entry bookkeeping for stock units and INR movements including fees
- price_snapshots: stock prices fetched from simulated provider with stale flag
- reward_adjustments: support adjustments and refunds against prior rewards

Data types:
- Stock quantities: NUMERIC(18,6)
- INR values: NUMERIC(18,4)

## Setup

1. Start PostgreSQL:
   docker compose up -d

2. Run migration:
   psql "postgres://postgres:postgres@localhost:5433/assignment?sslmode=disable" -f migrations/001_init.sql

3. Configure env:
   cp .env.example .env

4. Run app:
   go run ./cmd/server

Server runs on http://localhost:8080

## Edge Case Handling

1. Duplicate/replay rewards - idempotency_key unique constraint. Duplicate requests return 409.
2. Price API downtime - Falls back to latest snapshot, marks is_stale=true.
3. Rounding errors - Uses shopspring/decimal, rounds to 4dp INR, 6dp quantities.
4. Adjustments/refunds - reward_adjustments table keeps corrections auditable.
5. Corporate actions - Extensible corporate actions table for splits, mergers, delistings.

## Scaling Notes

- Indexes on user/date and symbol paths for fast queries.
- Price snapshots are append-only for full auditability.
- Ledger is append-only and transaction-linked for reconciliation.
- Read-heavy endpoints can be backed by materialized views or Redis cache.

## Postman

Import docs/postman_collection.json into Postman and set baseUrl.

## Troubleshooting

- Make sure Docker is running before starting the server.
- Port 5433 is used for Postgres not 5432, took me a while to figure this out locally.

## Notes

- Stock prices refresh every hour automatically via a background goroutine.
- Redis caching planned for future portfolio optimization.
