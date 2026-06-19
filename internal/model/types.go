package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type RewardRequest struct {
	UserID         string `json:"user_id" binding:"required"`
	StockSymbol    string `json:"stock_symbol" binding:"required"`
	Quantity       string `json:"quantity" binding:"required"`
	RewardedAt     string `json:"rewarded_at"`
	IdempotencyKey string `json:"idempotency_key" binding:"required"`
	BrokerageFee   string `json:"brokerage_fee"`
	STTFee         string `json:"stt_fee"`
	GSTFee         string `json:"gst_fee"`
}

type RewardInput struct {
	UserID         string
	StockSymbol    string
	Quantity       decimal.Decimal
	RewardedAt     time.Time
	IdempotencyKey string
	BrokerageFee   decimal.Decimal
	STTFee         decimal.Decimal
	GSTFee         decimal.Decimal
}

type RewardEvent struct {
	ID             string          `json:"id"`
	UserID         string          `json:"user_id"`
	StockSymbol    string          `json:"stock_symbol"`
	Quantity       decimal.Decimal `json:"quantity"`
	RewardedAt     time.Time       `json:"rewarded_at"`
	IdempotencyKey string          `json:"idempotency_key"`
	CreatedAt      time.Time       `json:"created_at"`
}

type RewardResult struct {
	RewardID          string          `json:"reward_id"`
	ExecutedPriceINR  decimal.Decimal `json:"executed_price_inr"`
	PriceAsOf         time.Time       `json:"price_as_of"`
	PriceStale        bool            `json:"price_stale"`
	NotionalINR       decimal.Decimal `json:"notional_inr"`
	FeesINR           decimal.Decimal `json:"fees_inr"`
	NetCashOutflowINR decimal.Decimal `json:"net_cash_outflow_inr"`
}

type PriceSnapshot struct {
	StockSymbol string
	PriceINR    decimal.Decimal
	AsOf        time.Time
	Source      string
	IsStale     bool
}

type DailyReward struct {
	Date        string          `json:"date"`
	StockSymbol string          `json:"stock_symbol"`
	Quantity    decimal.Decimal `json:"quantity"`
}

type HistoricalValueRow struct {
	Date        string          `json:"date"`
	StockSymbol string          `json:"stock_symbol"`
	Quantity    decimal.Decimal `json:"quantity"`
	PriceINR    decimal.Decimal `json:"price_inr"`
	ValueINR    decimal.Decimal `json:"value_inr"`
	PriceAsOf   *time.Time      `json:"price_as_of,omitempty"`
}

type Holding struct {
	StockSymbol string          `json:"stock_symbol"`
	Quantity    decimal.Decimal `json:"quantity"`
	PriceINR    decimal.Decimal `json:"price_inr"`
	ValueINR    decimal.Decimal `json:"value_inr"`
	PriceAsOf   time.Time       `json:"price_as_of"`
	PriceStale  bool            `json:"price_stale"`
}

type LedgerEntryInput struct {
	TransactionID string
	Side          string
	Book          string
	AssetType     string
	StockSymbol   *string
	Amount        decimal.Decimal
	Description   string
}
// TODO: add validation tags for all model fields
// TODO: add validation tags for all model fields
// TODO: add validation tags for all model fields
