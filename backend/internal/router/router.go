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
	postH := handler.NewPostHandler()
	projectH := handler.NewProjectHandler()
	linkH := handler.NewLinkHandler()
	categoryH := handler.NewCategoryHandler()
	tagH := handler.NewTagHandler()
	configH := handler.NewSiteConfigHandler()

	api := r.Group("/api")
	{
		api.GET("/health", health.Check)
		api.POST("/auth/login", auth.Login)

		api.GET("/posts", postH.List)
		api.GET("/posts/:slug", postH.GetBySlug)
		api.GET("/projects", projectH.List)
		api.GET("/links", linkH.List)
		api.GET("/categories", categoryH.List)
		api.GET("/tags", tagH.List)
		api.GET("/config", configH.GetAll)
	}

	admin := api.Group("/admin")
	admin.Use(middleware.Auth(cfg))
	{
		admin.GET("/me", auth.Profile)
	}

	return r
}
