package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"assignment/internal/model"
	"assignment/internal/repository"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type RewardService struct {
	repo     *repository.Repository
	priceSvc *PriceService
	logger   *logrus.Logger
	timezone *time.Location
}

func NewRewardService(repo *repository.Repository, priceSvc *PriceService, logger *logrus.Logger, tz string) *RewardService {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.FixedZone("IST", 5*60*60+30*60)
	}
	return &RewardService{repo: repo, priceSvc: priceSvc, logger: logger, timezone: loc}
}

func (s *RewardService) ParseRewardInput(req model.RewardRequest) (model.RewardInput, error) {
	qty, err := decimal.NewFromString(strings.TrimSpace(req.Quantity))
	if err != nil || !qty.IsPositive() {
		return model.RewardInput{}, fmt.Errorf("quantity must be a positive decimal")
	}

	rewardedAt := time.Now().In(s.timezone)
	if strings.TrimSpace(req.RewardedAt) != "" {
		parsed, err := time.Parse(time.RFC3339, req.RewardedAt)
		if err != nil {
			return model.RewardInput{}, fmt.Errorf("rewarded_at must be RFC3339")
		}
		rewardedAt = parsed.In(s.timezone)
	}

	parseFee := func(v string) (decimal.Decimal, error) {
		if strings.TrimSpace(v) == "" {
			return decimal.Zero, nil
		}
		d, err := decimal.NewFromString(v)
		if err != nil || d.IsNegative() {
			return decimal.Zero, fmt.Errorf("fees must be >= 0")
		}
		return d, nil
	}

	brokerage, err := parseFee(req.BrokerageFee)
	if err != nil {
		return model.RewardInput{}, err
	}
	stt, err := parseFee(req.STTFee)
	if err != nil {
		return model.RewardInput{}, err
	}
	gst, err := parseFee(req.GSTFee)
	if err != nil {
		return model.RewardInput{}, err
	}

	return model.RewardInput{
		UserID:         strings.TrimSpace(req.UserID),
		StockSymbol:    strings.ToUpper(strings.TrimSpace(req.StockSymbol)),
		Quantity:       qty,
		RewardedAt:     rewardedAt.UTC(),
		IdempotencyKey: strings.TrimSpace(req.IdempotencyKey),
		BrokerageFee:   brokerage,
		STTFee:         stt,
		GSTFee:         gst,
	}, nil
}

func (s *RewardService) Reward(ctx context.Context, input model.RewardInput) (model.RewardResult, error) {
	price, err := s.priceSvc.GetCurrentPrice(ctx, input.StockSymbol)
	if err != nil {
		return model.RewardResult{}, err
	}

	rewardID := uuid.NewString()
	txnID := uuid.NewString()

	notional := input.Quantity.Mul(price.PriceINR).Round(4)
	fees := input.BrokerageFee.Add(input.STTFee).Add(input.GSTFee).Round(4)
	netOutflow := notional.Add(fees).Round(4)

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return model.RewardResult{}, err
	}
	defer tx.Rollback()

	rewardEvent := model.RewardEvent{
		ID:             rewardID,
		UserID:         input.UserID,
		StockSymbol:    input.StockSymbol,
		Quantity:       input.Quantity,
		RewardedAt:     input.RewardedAt,
		IdempotencyKey: input.IdempotencyKey,
	}
	if err := s.repo.InsertRewardEvent(ctx, tx, rewardEvent); err != nil {
		return model.RewardResult{}, err
	}

	desc := fmt.Sprintf("Reward %s shares=%s", input.StockSymbol, input.Quantity.String())
	if err := s.repo.InsertLedgerTransaction(ctx, tx, txnID, "REWARD", rewardID, desc, input.RewardedAt); err != nil {
		return model.RewardResult{}, err
	}

	entries := s.buildLedgerEntries(txnID, input, notional, fees)
	if err := s.repo.InsertLedgerEntries(ctx, tx, entries); err != nil {
		return model.RewardResult{}, err
	}

	if err := tx.Commit(); err != nil {
		return model.RewardResult{}, err
	}

	return model.RewardResult{
		RewardID:          rewardID,
		ExecutedPriceINR:  price.PriceINR.Round(4),
		PriceAsOf:         price.AsOf,
		PriceStale:        price.IsStale,
		NotionalINR:       notional,
		FeesINR:           fees,
		NetCashOutflowINR: netOutflow,
	}, nil
}

func (s *RewardService) buildLedgerEntries(txnID string, input model.RewardInput, notional, fees decimal.Decimal) []model.LedgerEntryInput {
	symbol := input.StockSymbol
	entries := []model.LedgerEntryInput{
		{TransactionID: txnID, Side: "DEBIT", Book: "USER_STOCK_POSITION", AssetType: "STOCK_UNITS", StockSymbol: &symbol, Amount: input.Quantity, Description: "reward stock units to user"},
		{TransactionID: txnID, Side: "CREDIT", Book: "STOCKY_STOCK_INVENTORY", AssetType: "STOCK_UNITS", StockSymbol: &symbol, Amount: input.Quantity, Description: "stock inventory reduced"},
		{TransactionID: txnID, Side: "DEBIT", Book: "REWARD_STOCK_EXPENSE", AssetType: "INR", Amount: notional, Description: "stock reward expense recognized"},
		{TransactionID: txnID, Side: "CREDIT", Book: "CASH_BANK", AssetType: "INR", Amount: notional, Description: "cash paid for stock purchase"},
	}

	if fees.IsPositive() {
		entries = append(entries,
			model.LedgerEntryInput{TransactionID: txnID, Side: "DEBIT", Book: "REWARD_FEES_EXPENSE", AssetType: "INR", Amount: fees, Description: "brokerage/stt/gst expense"},
			model.LedgerEntryInput{TransactionID: txnID, Side: "CREDIT", Book: "CASH_BANK", AssetType: "INR", Amount: fees, Description: "cash paid as fees"},
		)
	}

	return entries
}

func (s *RewardService) TodayWindow() (time.Time, time.Time) {
	now := time.Now().In(s.timezone)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.timezone)
	end := start.Add(24 * time.Hour)
	return start.UTC(), end.UTC()
}

func (s *RewardService) GetTodayRewards(ctx context.Context, userID string) ([]model.RewardEvent, error) {
	start, end := s.TodayWindow()
	return s.repo.TodayRewards(ctx, userID, start, end)
}

func (s *RewardService) GetHistoricalINR(ctx context.Context, userID string) ([]model.HistoricalValueRow, error) {
	startToday, _ := s.TodayWindow()
	aggregates, err := s.repo.DailyRewardAggregates(ctx, userID, startToday, s.timezone.String())
	if err != nil {
		return nil, err
	}

	rows := make([]model.HistoricalValueRow, 0, len(aggregates))
	for _, agg := range aggregates {
		day, err := time.ParseInLocation("2006-01-02", agg.Date, s.timezone)
		if err != nil {
			continue
		}
		dayEnd := day.Add(24*time.Hour - time.Nanosecond).UTC()
		price, err := s.repo.LatestPriceBefore(ctx, agg.StockSymbol, dayEnd)
		if err != nil {
			return nil, err
		}

		priceValue := decimal.Zero
		var asOf *time.Time
		if price != nil {
			priceValue = price.PriceINR
			t := price.AsOf
			asOf = &t
		}

		value := agg.Quantity.Mul(priceValue).Round(4)
		rows = append(rows, model.HistoricalValueRow{
			Date:        agg.Date,
			StockSymbol: agg.StockSymbol,
			Quantity:    agg.Quantity,
			PriceINR:    priceValue,
			ValueINR:    value,
			PriceAsOf:   asOf,
		})
	}
	return rows, nil
}

func (s *RewardService) GetPortfolio(ctx context.Context, userID string) ([]model.Holding, decimal.Decimal, error) {
	holdings, err := s.repo.PortfolioBySymbol(ctx, userID)
	if err != nil {
		return nil, decimal.Zero, err
	}

	total := decimal.Zero
	for i, h := range holdings {
		price, err := s.priceSvc.GetCurrentPrice(ctx, h.StockSymbol)
		if err != nil {
			return nil, decimal.Zero, err
		}
		holdings[i].PriceINR = price.PriceINR
		holdings[i].PriceAsOf = price.AsOf
		holdings[i].PriceStale = price.IsStale
		holdings[i].ValueINR = h.Quantity.Mul(price.PriceINR).Round(4)
		total = total.Add(holdings[i].ValueINR)
	}

	return holdings, total.Round(4), nil
}
// TODO: add request timeout of 30s
// TODO: add request timeout of 30s
