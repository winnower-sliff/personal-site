package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"personal-site/internal/handler"
	"personal-site/internal/middleware"
)

func New(logger *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger(logger))
	r.Use(middleware.CORS())

	health := handler.NewHealthHandler()

	api := r.Group("/api")
	{
		api.GET("/health", health.Check)
	}

	return r
}
