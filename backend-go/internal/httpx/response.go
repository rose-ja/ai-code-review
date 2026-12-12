package httpx

import (
	"errors"
	"log/slog"

	"github.com/gin-gonic/gin"
)

type Envelope struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

func OK(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{
		Code:      0,
		Message:   "ok",
		Data:      data,
		RequestID: RequestID(c),
	})
}

func Fail(c *gin.Context, err error) {
	var appErr *AppError
	if !errors.As(err, &appErr) {
		slog.ErrorContext(c.Request.Context(), "unhandled error",
			"error", err,
			"request_id", RequestID(c),
		)
		appErr = ErrInternal
	}
	c.AbortWithStatusJSON(appErr.HTTPStatus, Envelope{
		Code:      appErr.Code,
		Message:   appErr.Message,
		RequestID: RequestID(c),
	})
}
