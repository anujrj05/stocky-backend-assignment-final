package service

import (
	"context"
	"math/rand"
	"strings"
	"time"

	"assignment/internal/model"
	"assignment/internal/repository"

	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type PriceService struct {
	repo           *repository.Repository
	logger         *logrus.Logger
	freshness      time.Duration
	staleTolerance time.Duration
	basePrices     map[string]decimal.Decimal
	rand           *rand.Rand
}

func NewPriceService(repo *repository.Repository, logger *logrus.Logger, freshness, staleTolerance time.Duration) *PriceService {
	return &PriceService{
		repo:           repo,
		logger:         logger,
		freshness:      freshness,
		staleTolerance: staleTolerance,
		basePrices: map[string]decimal.Decimal{
			"RELIANCE": decimal.NewFromInt(2900),
			"TCS":      decimal.NewFromInt(3950),
			"INFY":     decimal.NewFromInt(1550),
			"HDFCBANK": decimal.NewFromInt(1650),
			"ITC":      decimal.NewFromInt(420),
		},
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *PriceService) GetCurrentPrice(ctx context.Context, stockSymbol string) (model.PriceSnapshot, error) {
	symbol := strings.ToUpper(strings.TrimSpace(stockSymbol))
	now := time.Now().UTC()

	latest, err := s.repo.LatestPrice(ctx, symbol)
	if err != nil {
		return model.PriceSnapshot{}, err
	}
	if latest != nil && now.Sub(latest.AsOf) <= s.freshness {
		return *latest, nil
	}

	fresh, fetchErr := s.fetchExternalPrice(symbol, now)
	if fetchErr == nil {
		if err := s.repo.UpsertPriceSnapshot(ctx, fresh); err != nil {
			s.logger.WithError(err).Warn("failed to persist fresh price snapshot")
		}
		return fresh, nil
	}

	s.logger.WithError(fetchErr).WithField("symbol", symbol).Warn("price provider unavailable, trying fallback")
	if latest != nil && now.Sub(latest.AsOf) <= s.staleTolerance {
		latest.IsStale = true
		if err := s.repo.UpsertPriceSnapshot(ctx, *latest); err != nil {
			s.logger.WithError(err).Warn("failed to persist stale snapshot")
		}
		return *latest, nil
	}

	return model.PriceSnapshot{}, fetchErr
}

func (s *PriceService) fetchExternalPrice(stockSymbol string, asOf time.Time) (model.PriceSnapshot, error) {
	if s.rand.Float64() < 0.20 {
		return model.PriceSnapshot{}, ErrPriceProviderDown
	}

	base, ok := s.basePrices[stockSymbol]
	if !ok {
		base = decimal.NewFromInt(500)
	}

	driftBps := s.rand.Intn(601) - 300
	factor := decimal.NewFromInt(10000 + int64(driftBps)).Div(decimal.NewFromInt(10000))
	price := base.Mul(factor).Round(4)

	return model.PriceSnapshot{
		StockSymbol: stockSymbol,
		PriceINR:    price,
		AsOf:        asOf,
		Source:      "mock-price-service",
		IsStale:     false,
	}, nil
}
// TODO: cache portfolio value in Redis
// TODO: cache portfolio value in Redis
