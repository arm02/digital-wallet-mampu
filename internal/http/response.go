package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type resp struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *errBody    `json:"error,omitempty"`
}

type errBody struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func ok(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, resp{Success: true, Data: data})
}

func errResp(c *gin.Context, code int, msg string) {
	c.JSON(code, resp{Success: false, Error: &errBody{Code: code, Message: msg}})
}

func conflict(c *gin.Context, data interface{}) {
	c.JSON(http.StatusConflict, resp{Success: true, Data: data})
}
