package router

import (
	"os"

	"github.com/gin-gonic/gin"

	"personal-site/internal/config"
	"personal-site/internal/handler"
	"personal-site/internal/middleware"
)

func New(cfg *config.Config) *gin.Engine {
	r := gin.New()
	r.SetTrustedProxies(nil)
	// Order matters: RequestID first so every subsequent middleware/handler
	// can log with a request_id; Recovery wraps the stack to catch panics;
	// Logger records the access line once the request completes.
	r.Use(middleware.RequestID())
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS(cfg.Cors.Origins))

	health := handler.NewHealthHandler()
	auth := handler.NewAuthHandler(cfg)
	postH := handler.NewPostHandler()
	projectH := handler.NewProjectHandler()
	linkH := handler.NewLinkHandler()
	categoryH := handler.NewCategoryHandler()
	tagH := handler.NewTagHandler()
	configH := handler.NewSiteConfigHandler()
	uploadH := handler.NewUploadHandler()
	commentH := handler.NewCommentHandler()
	messageH := handler.NewMessageHandler()

	api := r.Group("/api")
	{
		api.GET("/health", health.Check)
		api.POST("/auth/login", middleware.RateLimit(1.0/60, 5), auth.Login)

		api.GET("/posts", postH.List)
		api.GET("/posts/:slug", postH.GetBySlug)
		api.GET("/archive", postH.Archive)
		api.GET("/blog/bootstrap", middleware.Cache(60), postH.Bootstrap)
		api.GET("/projects", projectH.List)
		api.GET("/links", linkH.List)
		api.GET("/categories", categoryH.List)
		api.GET("/tags", tagH.List)
		api.GET("/config", middleware.Cache(60), configH.GetAll)

		api.POST("/comments", middleware.RateLimit(5.0/60, 5), commentH.Create)
		api.GET("/comments", commentH.List)
		api.POST("/messages", middleware.RateLimit(5.0/60, 5), messageH.Create)
	}

	adminPost := handler.NewAdminPostHandler()
	adminProject := handler.NewAdminProjectHandler()
	adminLink := handler.NewAdminLinkHandler()
	adminCategory := handler.NewAdminCategoryHandler()
	adminTag := handler.NewAdminTagHandler()
	statsH := handler.NewStatsHandler()
	settingsH := handler.NewAdminSettingsHandler()

	admin := api.Group("/admin")
	admin.Use(middleware.Auth(cfg))
	{
		admin.GET("/me", auth.Profile)
		admin.PUT("/password", auth.ChangePassword)
		admin.GET("/stats", statsH.Overview)
		admin.GET("/settings", settingsH.Get)
		admin.PUT("/settings", settingsH.Update)

		admin.GET("/posts", adminPost.List)
		admin.POST("/posts", adminPost.Create)
		admin.GET("/posts/:id", adminPost.Get)
		admin.PUT("/posts/:id", adminPost.Update)
		admin.DELETE("/posts/:id", adminPost.Delete)

		admin.GET("/projects", adminProject.List)
		admin.POST("/projects", adminProject.Create)
		admin.PUT("/projects/:id", adminProject.Update)
		admin.DELETE("/projects/:id", adminProject.Delete)

		admin.GET("/links", adminLink.List)
		admin.POST("/links", adminLink.Create)
		admin.PUT("/links/:id", adminLink.Update)
		admin.DELETE("/links/:id", adminLink.Delete)

		admin.GET("/categories", adminCategory.List)
		admin.POST("/categories", adminCategory.Create)
		admin.PUT("/categories/:id", adminCategory.Update)
		admin.DELETE("/categories/:id", adminCategory.Delete)

		admin.GET("/tags", adminTag.List)
		admin.POST("/tags", adminTag.Create)
		admin.PUT("/tags/:id", adminTag.Update)
		admin.DELETE("/tags/:id", adminTag.Delete)

		admin.POST("/upload", uploadH.Upload)

		admin.GET("/comments", commentH.AdminList)
		admin.PUT("/comments/:id", commentH.Update)
		admin.DELETE("/comments/:id", commentH.Delete)

		admin.GET("/messages", messageH.AdminList)
		admin.PUT("/messages/:id", messageH.Update)
		admin.DELETE("/messages/:id", messageH.Delete)
	}

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	r.Static("/static/uploads", uploadDir)

	return r
}
