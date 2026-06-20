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
- Gin (`github.com/gin-gonic/gin`)
- Logrus (`github.com/sirupsen/logrus`)
- PostgreSQL (`assignment` DB)

## Project Structure

- `cmd/server/main.go` – app bootstrap and routing
- `internal/handler` – HTTP handlers + middleware
- `internal/service` – domain logic (rewarding, valuation, price freshness)
- `internal/repository` – PostgreSQL queries
- `migrations/001_init.sql` – schema and relationships
- `docs/postman_collection.json` – Postman API collection

## Database Schema Highlights

Core tables:

- `reward_events`: user reward event log with unique `idempotency_key`.
- `ledger_transactions` + `ledger_entries`: double-entry bookkeeping for stock units and INR movements (including fees).
- `price_snapshots`: stock prices fetched from simulated provider (with stale flag).
- `reward_adjustments`: support adjustments/refunds against prior rewards.

Data types as requested:

- Stock quantities: `NUMERIC(18,6)`
- INR values: `NUMERIC(18,4)`

## Setup

1. Start PostgreSQL:

```bash
docker compose up -d
```

2. Run migration:

```bash
psql "postgres://postgres:postgres@localhost:5433/assignment?sslmode=disable" -f migrations/001_init.sql
```

3. Configure env:

```bash
cp .env.example .env
```

4. Run app:

```bash
go run ./cmd/server
```

Server runs on `http://localhost:8080`.

## API Specs

### `POST /reward`

Request body:

```json
{
  "user_id": "u_001",
  "stock_symbol": "RELIANCE",
  "quantity": "1.250000",
  "rewarded_at": "2026-06-18T16:00:00+05:30",
  "idempotency_key": "reward-u_001-20260618-1",
  "brokerage_fee": "3.2500",
  "stt_fee": "1.0000",
  "gst_fee": "0.7650"
}
```

Response (`201`):

```json
{
  "reward_id": "...",
  "executed_price_inr": "2875.1234",
  "price_as_of": "2026-06-18T16:00:01Z",
  "price_stale": false,
  "notional_inr": "3593.9043",
  "fees_inr": "5.0150",
  "net_cash_outflow_inr": "3598.9193"
}
```

### `GET /today-stocks/{userId}`

Returns reward events for today + totals grouped by symbol.

### `GET /historical-inr/{userId}`

Returns:
- `daily_totals` (per day total INR value)
- `breakdown` (per day, per symbol quantity, price, INR value)

### `GET /stats/{userId}`

Returns:
- `shares_rewarded_today` grouped by symbol
- `portfolio_current_value_inr`

### `GET /portfolio/{userId}` (Bonus)

Returns holdings per symbol with quantity, current price, stale flag, and value.

## Edge Case Handling

1. **Duplicate/replay rewards**
   - `idempotency_key` has a unique constraint. Duplicate requests return `409`.

2. **Price API downtime / stale prices**
   - Simulated external price fetch may fail.
   - Service falls back to latest snapshot if within stale tolerance.
   - Snapshot marks `is_stale=true` and API surfaces stale status.

3. **Rounding errors**
   - Uses `shopspring/decimal` and rounds to `4dp` for INR, `6dp` for quantities.

4. **Adjustments/refunds**
   - Schema includes `reward_adjustments` to keep corrections auditable.

5. **Corporate actions (split/merger/delist)**
   - Extensible path: add a corporate actions table and replay valuation from effective date.

## Scaling Notes

- Indexes added on user/date and symbol/as_of paths.
- Price snapshots are append-only, enabling auditability.
- Ledger is append-only and transaction-linked for reconciliation.
- Read-heavy endpoints can be cached or backed by pre-aggregated materialized views.

## Postman

Import `docs/postman_collection.json` into Postman and set `baseUrl`.

---

If needed, share `.env` values according to your deployment environment.
## Troubleshooting
- Make sure Docker is running before starting the server
- Port 5433 is used for postgres, not 5432
## Notes
- Stock prices refresh every hour automatically
## Notes
- Stock prices refresh every hour automatically
// redis client for future caching layer
## Troubleshooting
- Make sure Docker is running before starting the server
- Port 5433 is used for postgres, not 5432



// redis client for future caching layer
