package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rose-ja/ai-code-review/backend-go/internal/httpx"
)

func MaxBody(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > limit {
			httpx.Fail(c, httpx.New(41301, "请求体过大", http.StatusRequestEntityTooLarge, nil))
			return
		}
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}
