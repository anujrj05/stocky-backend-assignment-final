package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"assignment/internal/model"

	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

var ErrDuplicateReward = errors.New("duplicate reward event")

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) DB() *sql.DB {
	return r.db
}

func (r *Repository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}

func (r *Repository) InsertRewardEvent(ctx context.Context, tx *sql.Tx, event model.RewardEvent) error {
	query := `
		INSERT INTO reward_events (
			id, user_id, stock_symbol, quantity, rewarded_at, idempotency_key, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, NOW())
	`
	_, err := tx.ExecContext(ctx, query,
		event.ID,
		event.UserID,
		strings.ToUpper(event.StockSymbol),
		event.Quantity.StringFixed(6),
		event.RewardedAt,
		event.IdempotencyKey,
	)
	if err == nil {
		return nil
	}

	pqErr, ok := err.(*pq.Error)
	if ok && pqErr.Code == "23505" {
		return ErrDuplicateReward
	}
	return err
}

func (r *Repository) InsertLedgerEntries(ctx context.Context, tx *sql.Tx, entries []model.LedgerEntryInput) error {
	query := `
		INSERT INTO ledger_entries (
			id, transaction_id, side, book, asset_type, stock_symbol, amount, description, created_at
		) VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, NOW())
	`
	for _, entry := range entries {
		_, err := tx.ExecContext(ctx, query,
			entry.TransactionID,
			entry.Side,
			entry.Book,
			entry.AssetType,
			entry.StockSymbol,
			entry.Amount.StringFixed(6),
			entry.Description,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) InsertLedgerTransaction(ctx context.Context, tx *sql.Tx, id, referenceType, referenceID, description string, occurredAt time.Time) error {
	query := `
		INSERT INTO ledger_transactions (
			id, reference_type, reference_id, description, occurred_at, created_at
		) VALUES ($1, $2, $3, $4, $5, NOW())
	`
	_, err := tx.ExecContext(ctx, query, id, referenceType, referenceID, description, occurredAt)
	return err
}

func (r *Repository) UpsertPriceSnapshot(ctx context.Context, snapshot model.PriceSnapshot) error {
	query := `
		INSERT INTO price_snapshots (
			stock_symbol, price_inr, as_of, source, is_stale, created_at
		) VALUES ($1, $2, $3, $4, $5, NOW())
	`
	_, err := r.db.ExecContext(ctx, query,
		strings.ToUpper(snapshot.StockSymbol),
		snapshot.PriceINR.StringFixed(4),
		snapshot.AsOf,
		snapshot.Source,
		snapshot.IsStale,
	)
	return err
}

func (r *Repository) LatestPrice(ctx context.Context, stockSymbol string) (*model.PriceSnapshot, error) {
	query := `
		SELECT stock_symbol, price_inr, as_of, source, is_stale
		FROM price_snapshots
		WHERE stock_symbol = $1
		ORDER BY as_of DESC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, strings.ToUpper(stockSymbol))

	var symbol, priceStr, source string
	var asOf time.Time
	var isStale bool
	if err := row.Scan(&symbol, &priceStr, &asOf, &source, &isStale); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	price, err := decimal.NewFromString(priceStr)
	if err != nil {
		return nil, fmt.Errorf("invalid price data: %w", err)
	}

	return &model.PriceSnapshot{StockSymbol: symbol, PriceINR: price, AsOf: asOf, Source: source, IsStale: isStale}, nil
}

func (r *Repository) LatestPriceBefore(ctx context.Context, stockSymbol string, before time.Time) (*model.PriceSnapshot, error) {
	query := `
		SELECT stock_symbol, price_inr, as_of, source, is_stale
		FROM price_snapshots
		WHERE stock_symbol = $1 AND as_of <= $2
		ORDER BY as_of DESC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, strings.ToUpper(stockSymbol), before)

	var symbol, priceStr, source string
	var asOf time.Time
	var isStale bool
	if err := row.Scan(&symbol, &priceStr, &asOf, &source, &isStale); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	price, err := decimal.NewFromString(priceStr)
	if err != nil {
		return nil, fmt.Errorf("invalid price data: %w", err)
	}

	return &model.PriceSnapshot{StockSymbol: symbol, PriceINR: price, AsOf: asOf, Source: source, IsStale: isStale}, nil
}

func (r *Repository) TodayRewards(ctx context.Context, userID string, start, end time.Time) ([]model.RewardEvent, error) {
	query := `
		SELECT id, user_id, stock_symbol, quantity, rewarded_at, idempotency_key, created_at
		FROM reward_events
		WHERE user_id = $1
		  AND rewarded_at >= $2
		  AND rewarded_at < $3
		ORDER BY rewarded_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, userID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.RewardEvent, 0)
	for rows.Next() {
		var event model.RewardEvent
		var quantityStr string
		if err := rows.Scan(&event.ID, &event.UserID, &event.StockSymbol, &quantityStr, &event.RewardedAt, &event.IdempotencyKey, &event.CreatedAt); err != nil {
			return nil, err
		}
		qty, err := decimal.NewFromString(quantityStr)
		if err != nil {
			return nil, err
		}
		event.Quantity = qty
		out = append(out, event)
	}
	return out, rows.Err()
}

func (r *Repository) DailyRewardAggregates(ctx context.Context, userID string, before time.Time, tz string) ([]model.DailyReward, error) {
	query := `
		SELECT TO_CHAR((rewarded_at AT TIME ZONE $3)::date, 'YYYY-MM-DD') AS dt,
		       stock_symbol,
		       SUM(quantity) AS qty
		FROM reward_events
		WHERE user_id = $1
		  AND rewarded_at < $2
		GROUP BY 1, 2
		ORDER BY 1 ASC, 2 ASC
	`
	rows, err := r.db.QueryContext(ctx, query, userID, before, tz)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.DailyReward, 0)
	for rows.Next() {
		var row model.DailyReward
		var qtyStr string
		if err := rows.Scan(&row.Date, &row.StockSymbol, &qtyStr); err != nil {
			return nil, err
		}
		qty, err := decimal.NewFromString(qtyStr)
		if err != nil {
			return nil, err
		}
		row.Quantity = qty
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repository) PortfolioBySymbol(ctx context.Context, userID string) ([]model.Holding, error) {
	query := `
		SELECT stock_symbol, SUM(quantity) AS qty
		FROM reward_events
		WHERE user_id = $1
		GROUP BY stock_symbol
		HAVING SUM(quantity) > 0
		ORDER BY stock_symbol
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.Holding, 0)
	for rows.Next() {
		var row model.Holding
		var qtyStr string
		if err := rows.Scan(&row.StockSymbol, &qtyStr); err != nil {
			return nil, err
		}
		qty, err := decimal.NewFromString(qtyStr)
		if err != nil {
			return nil, err
		}
		row.Quantity = qty
		out = append(out, row)
	}
	return out, rows.Err()
}
// TODO: add query timeout context
// TODO: add query timeout context
// TODO: add query timeout context
// TODO: add query timeout context
