package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rose-ja/ai-code-review/backend-go/internal/httpx"
	"github.com/rose-ja/ai-code-review/backend-go/internal/service"
)

type ProjectHandler struct {
	svc *service.ProjectService
}

func NewProjectHandler(svc *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

func (h *ProjectHandler) List(c *gin.Context) {
	status := c.Query("status")

	items, err := h.svc.List(c.Request.Context(), status)
	if err != nil {
		if errors.Is(err, service.ErrInvalidStatus) {
			httpx.Fail(c, httpx.InvalidParam("status 只能是 active 或 archived", err))
			return
		}
		httpx.Fail(c, err)
		return
	}

	httpx.OK(c, http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}
