package main

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"assignment/internal/config"
	"assignment/internal/db"
	"assignment/internal/handler"
	"assignment/internal/repository"
	"assignment/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	cfg := config.Load()

	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetLevel(cfg.LogLevel)

	database, err := db.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		logger.WithError(err).Fatal("failed to connect to database")
	}
	defer database.Close()

	repo := repository.New(database)
	priceSvc := service.NewPriceService(repo, logger, cfg.PriceFreshness, cfg.PriceStaleTolerance)
	rewardSvc := service.NewRewardService(repo, priceSvc, logger, cfg.Timezone)
	h := handler.New(rewardSvc, logger, cfg.Timezone)

	router := gin.New()
	router.Use(gin.Recovery(), handler.LogrusMiddleware(logger))
	router.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	router.POST("/reward", h.PostReward)
	router.GET("/today-stocks/:userId", h.GetTodayStocks)
	router.GET("/historical-inr/:userId", h.GetHistoricalINR)
	router.GET("/stats/:userId", h.GetStats)
	router.GET("/portfolio/:userId", h.GetPortfolio)

	srv := &http.Server{
		Addr:              cfg.ServerAddress,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.WithField("addr", cfg.ServerAddress).Info("server started")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("server failed")
		}
	}()

	waitForShutdown(logger, srv, database)
}

func waitForShutdown(logger *logrus.Logger, srv *http.Server, database *sql.DB) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.WithError(err).Error("graceful shutdown failed")
	}
	if err := database.Close(); err != nil {
		logger.WithError(err).Error("database close failed")
	}

	logger.Info("server stopped")
}
// TODO: add Prometheus metrics endpoint
// TODO: add Prometheus metrics endpoint
