package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"assignment/internal/model"
	"assignment/internal/repository"
	"assignment/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	svc      *service.RewardService
	logger   *logrus.Logger
	timezone *time.Location
}

func New(svc *service.RewardService, logger *logrus.Logger, tz string) *Handler {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.FixedZone("IST", 5*60*60+30*60)
	}
	return &Handler{svc: svc, logger: logger, timezone: loc}
}

func (h *Handler) PostReward(c *gin.Context) {
	var req model.RewardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input, err := h.svc.ParseRewardInput(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.svc.Reward(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateReward) {
			c.JSON(http.StatusConflict, gin.H{"error": "duplicate idempotency_key"})
			return
		}
		if errors.Is(err, service.ErrPriceProviderDown) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "price provider unavailable and no fresh fallback"})
			return
		}
		h.logger.WithError(err).Error("reward failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handler) GetTodayStocks(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	rewards, err := h.svc.GetTodayRewards(c.Request.Context(), userID)
	if err != nil {
		h.logger.WithError(err).Error("today rewards fetch failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	totals := make(map[string]string)
	for _, reward := range rewards {
		prev := decimal.RequireFromString(defaultZero(totals[reward.StockSymbol]))
		totals[reward.StockSymbol] = prev.Add(reward.Quantity).StringFixed(6)
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":          userID,
		"date":             time.Now().In(h.timezone).Format("2006-01-02"),
		"reward_events":    rewards,
		"totals_by_symbol": totals,
	})
}

func (h *Handler) GetHistoricalINR(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	rows, err := h.svc.GetHistoricalINR(c.Request.Context(), userID)
	if err != nil {
		h.logger.WithError(err).Error("historical inr fetch failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	dayTotals := map[string]decimal.Decimal{}
	for _, row := range rows {
		dayTotals[row.Date] = dayTotals[row.Date].Add(row.ValueINR)
	}

	summary := make([]gin.H, 0, len(dayTotals))
	for dt, val := range dayTotals {
		summary = append(summary, gin.H{"date": dt, "total_value_inr": val.StringFixed(4)})
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":      userID,
		"daily_totals": summary,
		"breakdown":    rows,
	})
}

func (h *Handler) GetStats(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	todayRewards, err := h.svc.GetTodayRewards(c.Request.Context(), userID)
	if err != nil {
		h.logger.WithError(err).Error("stats today rewards fetch failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	todayBySymbol := map[string]decimal.Decimal{}
	for _, reward := range todayRewards {
		todayBySymbol[reward.StockSymbol] = todayBySymbol[reward.StockSymbol].Add(reward.Quantity)
	}

	holdings, total, err := h.svc.GetPortfolio(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrPriceProviderDown) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "price provider unavailable and no fallback"})
			return
		}
		h.logger.WithError(err).Error("stats portfolio fetch failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	sharesToday := map[string]string{}
	for sym, qty := range todayBySymbol {
		sharesToday[sym] = qty.StringFixed(6)
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":                     userID,
		"shares_rewarded_today":       sharesToday,
		"portfolio_current_value_inr": total.StringFixed(4),
		"holdings_count":              len(holdings),
	})
}

func (h *Handler) GetPortfolio(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	holdings, total, err := h.svc.GetPortfolio(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrPriceProviderDown) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "price provider unavailable and no fallback"})
			return
		}
		h.logger.WithError(err).Error("portfolio fetch failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":            userID,
		"holdings":           holdings,
		"total_value_inr":    total.StringFixed(4),
		"valuation_time_ist": time.Now().In(h.timezone).Format(time.RFC3339),
	})
}

func defaultZero(v string) string {
	if strings.TrimSpace(v) == "" {
		return "0"
	}
	return v
}
// TODO: add pagination support for historical endpoint
// TODO: add pagination support for historical endpoint
