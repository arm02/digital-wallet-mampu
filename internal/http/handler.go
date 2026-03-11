package http

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/adrianfintech/digital-wallet/internal/domain"
	"github.com/adrianfintech/digital-wallet/internal/usecase"
)

type WalletHandler struct {
	uc  *usecase.WalletUsecase
	log zerolog.Logger
}

func NewWalletHandler(uc *usecase.WalletUsecase, log zerolog.Logger) *WalletHandler {
	return &WalletHandler{uc: uc, log: log}
}

type withdrawReq struct {
	UserID string `json:"user_id" binding:"required"`
	Amount int64  `json:"amount" binding:"required,gt=0"`
}

type withdrawResp struct {
	TransactionID string `json:"transaction_id"`
	Balance       int64  `json:"balance"`
}

type balanceResp struct {
	UserID  string `json:"user_id"`
	Balance int64  `json:"balance"`
}

// Withdraw godoc
// @Summary      Withdraw from wallet
// @Tags         wallet
// @Accept       json
// @Produce      json
// @Param        Idempotency-Key  header  string        true  "Idempotency key"
// @Param        X-API-Key        header  string        true  "API key"
// @Param        body             body    withdrawReq   true  "Request"
// @Success      200  {object}  resp{data=withdrawResp}
// @Failure      409  {object}  resp{data=withdrawResp}
// @Failure      422  {object}  resp{error=errBody}
// @Router       /wallet/withdraw [post]
func (h *WalletHandler) Withdraw(c *gin.Context) {
	idempKey := c.GetHeader("Idempotency-Key")
	if idempKey == "" {
		errResp(c, http.StatusBadRequest, "Idempotency-Key header required")
		return
	}

	var req withdrawReq
	if err := c.ShouldBindJSON(&req); err != nil {
		errResp(c, http.StatusBadRequest, err.Error())
		return
	}

	uid, err := uuid.Parse(req.UserID)
	if err != nil {
		errResp(c, http.StatusBadRequest, "invalid user_id")
		return
	}

	res, err := h.uc.Withdraw(c.Request.Context(), uid, req.Amount, idempKey)
	if err != nil {
		h.handleErr(c, err, res)
		return
	}

	ok(c, withdrawResp{TransactionID: res.TransactionID.String(), Balance: res.Balance})
}

// GetBalance godoc
// @Summary      Get wallet balance
// @Tags         wallet
// @Produce      json
// @Param        X-API-Key  header  string  true  "API key"
// @Param        user_id    query   string  true  "User UUID"
// @Success      200  {object}  resp{data=balanceResp}
// @Router       /wallet/balance [get]
func (h *WalletHandler) GetBalance(c *gin.Context) {
	uid, err := uuid.Parse(c.Query("user_id"))
	if err != nil {
		errResp(c, http.StatusBadRequest, "invalid or missing user_id")
		return
	}

	res, err := h.uc.GetBalance(c.Request.Context(), uid)
	if err != nil {
		if errors.Is(err, domain.ErrWalletNotFound) {
			errResp(c, http.StatusNotFound, "wallet not found")
			return
		}
		h.log.Error().Err(err).Msg("get balance failed")
		errResp(c, http.StatusInternalServerError, "internal error")
		return
	}

	ok(c, balanceResp{UserID: res.UserID.String(), Balance: res.Balance})
}

func (h *WalletHandler) handleErr(c *gin.Context, err error, res *domain.WithdrawResult) {
	switch {
	case errors.Is(err, domain.ErrDuplicateTransaction) && res != nil:
		conflict(c, withdrawResp{TransactionID: res.TransactionID.String(), Balance: res.Balance})
	case errors.Is(err, domain.ErrInsufficientBalance):
		errResp(c, http.StatusUnprocessableEntity, "insufficient balance")
	case errors.Is(err, domain.ErrWalletNotFound):
		errResp(c, http.StatusNotFound, "wallet not found")
	case errors.Is(err, domain.ErrInvalidAmount):
		errResp(c, http.StatusBadRequest, "amount must be > 0")
	case errors.Is(err, domain.ErrMissingIdempotency):
		errResp(c, http.StatusBadRequest, "idempotency key required")
	default:
		h.log.Error().Err(err).Msg("withdraw failed")
		errResp(c, http.StatusInternalServerError, "internal error")
	}
}
