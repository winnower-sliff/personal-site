package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"personal-site/internal/config"
	"personal-site/internal/handler"
	"personal-site/internal/middleware"
)

func New(logger *zap.Logger, cfg *config.Config) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger(logger))
	r.Use(middleware.CORS())

	health := handler.NewHealthHandler()
	auth := handler.NewAuthHandler(cfg)

	api := r.Group("/api")
	{
		api.GET("/health", health.Check)
		api.POST("/auth/login", auth.Login)
	}

	admin := api.Group("/admin")
	admin.Use(middleware.Auth(cfg))
	{
		admin.GET("/me", auth.Profile)
	}

	return r
}
