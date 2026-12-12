package middleware

import (
	"log/slog"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"github.com/rose-ja/ai-code-review/backend-go/internal/httpx"
)

func Recovery(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.ErrorContext(c.Request.Context(), "panic recovered",
					"panic", rec,
					"stack", string(debug.Stack()),
					"request_id", httpx.RequestID(c),
				)
				httpx.Fail(c, httpx.ErrInternal)
			}
		}()
		c.Next()
	}
}
