CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS reward_events (
    id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    stock_symbol TEXT NOT NULL,
    quantity NUMERIC(18, 6) NOT NULL CHECK (quantity > 0),
    rewarded_at TIMESTAMPTZ NOT NULL,
    idempotency_key TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reward_events_user_rewarded_at
    ON reward_events (user_id, rewarded_at DESC);

CREATE TABLE IF NOT EXISTS ledger_transactions (
    id UUID PRIMARY KEY,
    reference_type TEXT NOT NULL,
    reference_id UUID NOT NULL,
    description TEXT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL REFERENCES ledger_transactions(id) ON DELETE CASCADE,
    side TEXT NOT NULL CHECK (side IN ('DEBIT', 'CREDIT')),
    book TEXT NOT NULL,
    asset_type TEXT NOT NULL CHECK (asset_type IN ('STOCK_UNITS', 'INR')),
    stock_symbol TEXT,
    amount NUMERIC(18, 6) NOT NULL CHECK (amount >= 0),
    description TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (
        (asset_type = 'STOCK_UNITS' AND stock_symbol IS NOT NULL) OR
        (asset_type = 'INR' AND stock_symbol IS NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_transaction_id
    ON ledger_entries (transaction_id);

CREATE TABLE IF NOT EXISTS price_snapshots (
    id BIGSERIAL PRIMARY KEY,
    stock_symbol TEXT NOT NULL,
    price_inr NUMERIC(18, 4) NOT NULL CHECK (price_inr > 0),
    as_of TIMESTAMPTZ NOT NULL,
    source TEXT NOT NULL,
    is_stale BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_price_snapshots_symbol_asof
    ON price_snapshots (stock_symbol, as_of DESC);

CREATE TABLE IF NOT EXISTS reward_adjustments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_reward_id UUID NOT NULL REFERENCES reward_events(id),
    reason TEXT NOT NULL,
    quantity_delta NUMERIC(18, 6) NOT NULL,
    inr_delta NUMERIC(18, 4) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- TODO: add index on price_snapshots(symbol, fetched_at)
-- TODO: add index on price_snapshots(symbol, fetched_at)
