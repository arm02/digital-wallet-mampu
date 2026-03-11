package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/adrianfintech/digital-wallet/internal/usecase"
)

type RouterOpts struct {
	Wallet      *usecase.WalletUsecase
	Log         zerolog.Logger
	APIKeyMw    gin.HandlerFunc
	RateLimitMw gin.HandlerFunc
}

func NewRouter(o RouterOpts) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	wh := NewWalletHandler(o.Wallet, o.Log)

	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/")
	if o.APIKeyMw != nil {
		api.Use(o.APIKeyMw)
	}
	if o.RateLimitMw != nil {
		api.Use(o.RateLimitMw)
	}

	w := api.Group("/wallet")
	w.POST("/withdraw", wh.Withdraw)
	w.GET("/balance", wh.GetBalance)

	return r
}
