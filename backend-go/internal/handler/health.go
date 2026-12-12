package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rose-ja/ai-code-review/backend-go/internal/buildinfo"
	"github.com/rose-ja/ai-code-review/backend-go/internal/httpx"
)

var startedAt = time.Now()

func Health(c *gin.Context) {
	httpx.OK(c, http.StatusOK, gin.H{
		"status":  "ok",
		"service": "backend-go",
		"version": buildinfo.Version,
		"commit":  buildinfo.Commit,
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func Ready(c *gin.Context) {
	httpx.OK(c, http.StatusOK, gin.H{
		"status":         "ready",
		"uptime_seconds": int(time.Since(startedAt).Seconds()),
	})
}

func Version(c *gin.Context) {
	httpx.OK(c, http.StatusOK, gin.H{
		"version":    buildinfo.Version,
		"commit":     buildinfo.Commit,
		"build_time": buildinfo.BuildTime,
	})
}
