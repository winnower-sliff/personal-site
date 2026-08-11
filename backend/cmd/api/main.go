package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"personal-site/internal/config"
	"personal-site/internal/db"
	pkglogger "personal-site/internal/pkg/logger"
	"personal-site/internal/router"
)

func main() {
	cfgPath := os.Getenv("CONFIG_PATH")
	if cfgPath == "" {
		cfgPath = "config.yaml"
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		// zap logger isn't built yet; fall back to stdlib log so the error
		// is still visible before we can produce structured output.
		log.Fatalf("load config failed: %v", err)
	}

	l, err := pkglogger.New(cfg.App.Mode)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer l.Sync()
	pkglogger.SetDefault(l)

	if cfg.App.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	if err := db.Init(cfg, l); err != nil {
		l.Fatal("init db failed", zap.Error(err))
	}
	if err := db.Migrate(l); err != nil {
		l.Fatal("db migrate failed", zap.Error(err))
	}
	if err := db.Seed(l); err != nil {
		l.Fatal("db seed failed", zap.Error(err))
	}

	r := router.New(cfg)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	go func() {
		l.Info("server starting", zap.String("port", cfg.Server.Port), zap.String("mode", cfg.App.Mode))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			l.Fatal("server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	l.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		l.Fatal("server forced to shutdown", zap.Error(err))
	}
	l.Info("server exited")
}
