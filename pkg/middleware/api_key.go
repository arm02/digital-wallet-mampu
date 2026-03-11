package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func APIKey(key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("X-API-Key") != key {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": 401, "message": "unauthorized"},
			})
			return
		}
		c.Next()
	}
}
