package router

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/rose-ja/ai-code-review/backend-go/internal/config"
	"github.com/rose-ja/ai-code-review/backend-go/internal/handler"
	"github.com/rose-ja/ai-code-review/backend-go/internal/httpx"
	"github.com/rose-ja/ai-code-review/backend-go/internal/middleware"
	"github.com/rose-ja/ai-code-review/backend-go/internal/repository"
	"github.com/rose-ja/ai-code-review/backend-go/internal/service"
)

func New(cfg config.Config, log *slog.Logger) *gin.Engine {
	if cfg.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.AccessLog(log),
		middleware.Recovery(log),
		middleware.Timeout(5*time.Second),
		middleware.MaxBody(1<<20),
	)

	r.GET("/healthz", handler.Health)
	r.GET("/readyz", handler.Ready)
	r.GET("/version", handler.Version)

	// 依赖装配：repo → service → handler
	projectRepo := repository.NewMemoryProjectRepository()
	projectSvc := service.NewProjectService(projectRepo)
	projectHandler := handler.NewProjectHandler(projectSvc)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/ping", func(c *gin.Context) {
			httpx.OK(c, http.StatusOK, gin.H{"pong": true})
		})
		v1.GET("/projects", projectHandler.List)
	}
	return r
}
