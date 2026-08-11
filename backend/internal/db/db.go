package db

import (
	"fmt"
	"os"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"personal-site/internal/config"
	"personal-site/internal/model"
)

var DB *gorm.DB

func Init(cfg *config.Config, log *zap.Logger) error {
	// In debug mode log every SQL statement (handy locally); in release only
	// surface slow queries and errors to keep the log clean.
	level := logger.Warn
	if cfg.App.Mode != "release" {
		level = logger.Info
	}

	d, err := gorm.Open(mysql.Open(cfg.Database.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(level),
	})
	if err != nil {
		return fmt.Errorf("connect mysql: %w", err)
	}

	sqlDB, err := d.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = d
	log.Info("mysql connected", zap.String("host", cfg.Database.Host), zap.String("db", cfg.Database.Name))
	return nil
}

func Migrate(log *zap.Logger) error {
	if err := DB.AutoMigrate(
		&model.User{}, &model.SiteConfig{}, &model.Category{}, &model.Tag{},
		&model.Post{}, &model.Project{}, &model.Comment{}, &model.Message{},
		&model.Link{}, &model.VisitLog{},
	); err != nil {
		return fmt.Errorf("automigrate: %w", err)
	}
	log.Info("database migrated")
	return nil
}

func Seed(log *zap.Logger) error {
	var count int64
	if err := DB.Model(&model.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	pwd := os.Getenv("ADMIN_PASSWORD")
	if pwd == "" {
		pwd = "admin123"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	admin := model.User{
		Username:     "admin",
		PasswordHash: string(hash),
		Nickname:     "Admin",
		Role:         "admin",
		Status:       1,
	}
	if err := DB.Create(&admin).Error; err != nil {
		return err
	}
	log.Info("default admin created", zap.String("username", "admin"))
	return nil
}
