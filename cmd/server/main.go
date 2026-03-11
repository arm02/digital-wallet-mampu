package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/adrianfintech/digital-wallet/config"
	_ "github.com/adrianfintech/digital-wallet/docs"
	handler "github.com/adrianfintech/digital-wallet/internal/http"
	"github.com/adrianfintech/digital-wallet/internal/repo/cache"
	"github.com/adrianfintech/digital-wallet/internal/repo/pg"
	"github.com/adrianfintech/digital-wallet/internal/usecase"
	"github.com/adrianfintech/digital-wallet/pkg/logger"
	"github.com/adrianfintech/digital-wallet/pkg/middleware"
)

// @title          Digital Wallet API
// @version        1.0
// @description    Digital wallet service — withdraw & balance inquiry
// @host           localhost:8080
// @BasePath       /
// @securityDefinitions.apikey ApiKeyAuth
// @in   header
// @name X-API-Key
func main() {
	cfg := config.Load()
	log := logger.New(cfg.App.LogLevel)

	gin.SetMode(cfg.Server.Mode)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pg.NewPool(ctx, cfg.DB, log)
	if err != nil {
		log.Fatal().Err(err).Msg("db connect failed")
	}
	defer pool.Close()

	rdb, err := cache.NewClient(ctx, cfg.Redis, log)
	if err != nil {
		log.Fatal().Err(err).Msg("redis connect failed")
	}
	defer rdb.Close()

	walletRepo := pg.NewWalletRepo(pool)
	txnRepo := pg.NewTxRepo(pool)
	cacheRepo := cache.NewRepo(rdb)
	txm := pg.NewTxManager(pool)

	walletUC := usecase.NewWalletUsecase(walletRepo, txnRepo, cacheRepo, txm, log)

	router := handler.NewRouter(handler.RouterOpts{
		Wallet:      walletUC,
		Log:         log,
		APIKeyMw:    middleware.APIKey(cfg.App.APIKey),
		RateLimitMw: middleware.RateLimit(rdb, cfg.App.RateLimitRPS, cfg.App.RateLimitBurst),
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info().Str("port", cfg.Server.Port).Msg("server started")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down")
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutCancel()

	if err := srv.Shutdown(shutCtx); err != nil {
		log.Fatal().Err(err).Msg("shutdown error")
	}
	log.Info().Msg("stopped")
}
