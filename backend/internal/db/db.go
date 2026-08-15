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
	// migrateComments must run BEFORE AutoMigrate(&Comment{}): it converts the
	// legacy polymorphic (target_type/target_id/status) schema to a post-bound
	// post_id column, backfilling existing rows first so AutoMigrate's NOT NULL
	// constraint can be satisfied.
	if err := migrateComments(log); err != nil {
		return fmt.Errorf("migrate comments: %w", err)
	}

	// migratePostsDropSlug removes the legacy posts.slug column; post URLs are
	// now id-based. Must run before AutoMigrate(&Post{}) as well.
	if err := migratePostsDropSlug(log); err != nil {
		return fmt.Errorf("migrate posts drop slug: %w", err)
	}

	if err := DB.AutoMigrate(
		&model.User{}, &model.Category{}, &model.Tag{},
		&model.Post{}, &model.Project{}, &model.Comment{}, &model.Message{},
		&model.VisitLog{},
	); err != nil {
		return fmt.Errorf("automigrate: %w", err)
	}
	log.Info("database migrated")
	return nil
}

// migrateComments converts the comments table from the polymorphic
// (target_type + target_id + status) design to a post-bound post_id column.
// Idempotent: every step guards on information_schema so re-runs are safe.
func migrateComments(log *zap.Logger) error {
	const tbl = "comments"

	// Fresh install: the comments table does not exist yet, so AutoMigrate will
	// create it directly with the new schema — nothing to migrate here.
	var tableCount int64
	DB.Raw(
		"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?",
		tbl,
	).Scan(&tableCount)
	if tableCount == 0 {
		return nil
	}

	colExists := func(col string) bool {
		var n int64
		DB.Raw(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?",
			tbl, col,
		).Scan(&n)
		return n > 0
	}
	idxExists := func(name string) bool {
		var n int64
		DB.Raw(
			"SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?",
			tbl, name,
		).Scan(&n)
		return n > 0
	}
	exec := func(sql string, args ...any) error {
		return DB.Exec(sql, args...).Error
	}

	// 1. add post_id as nullable so existing rows can be backfilled.
	if !colExists("post_id") {
		if err := exec("ALTER TABLE comments ADD COLUMN post_id BIGINT UNSIGNED"); err != nil {
			return fmt.Errorf("add post_id column: %w", err)
		}
		log.Info("comments: added post_id column")
	}

	// 2. backfill post_id from the legacy target_id (all existing rows are
	// target_type='post'; no other target type was ever used).
	if colExists("target_id") {
		if err := exec("UPDATE comments SET post_id = target_id WHERE post_id IS NULL"); err != nil {
			return fmt.Errorf("backfill post_id: %w", err)
		}
		log.Info("comments: backfilled post_id from target_id")
	}

	// 3. remove comments orphaned by a hard-deleted post (defensive; the app only
	// soft-deletes posts, so this is normally a no-op) so the FK below can be added.
	if colExists("post_id") {
		if err := exec("DELETE FROM comments WHERE post_id IS NOT NULL AND post_id NOT IN (SELECT id FROM posts)"); err != nil {
			return fmt.Errorf("purge orphan comments: %w", err)
		}
	}

	// 4. drop the legacy composite index, then its columns.
	if idxExists("idx_comment_target") {
		if err := exec("ALTER TABLE comments DROP INDEX idx_comment_target"); err != nil {
			return fmt.Errorf("drop idx_comment_target: %w", err)
		}
	}
	if colExists("target_type") {
		if err := exec("ALTER TABLE comments DROP COLUMN target_type"); err != nil {
			return fmt.Errorf("drop target_type: %w", err)
		}
	}
	if colExists("target_id") {
		if err := exec("ALTER TABLE comments DROP COLUMN target_id"); err != nil {
			return fmt.Errorf("drop target_id: %w", err)
		}
	}

	// 5. drop the legacy status index + column (moderation removed).
	if idxExists("idx_comments_status") {
		if err := exec("ALTER TABLE comments DROP INDEX idx_comments_status"); err != nil {
			return fmt.Errorf("drop idx_comments_status: %w", err)
		}
	}
	if colExists("status") {
		if err := exec("ALTER TABLE comments DROP COLUMN status"); err != nil {
			return fmt.Errorf("drop status: %w", err)
		}
	}

	// 6. tighten post_id to NOT NULL now that every row is backfilled.
	if colExists("post_id") {
		if err := exec("ALTER TABLE comments MODIFY COLUMN post_id BIGINT UNSIGNED NOT NULL"); err != nil {
			return fmt.Errorf("set post_id not null: %w", err)
		}
	}

	log.Info("comments: migrated to post binding")
	return nil
}

// migratePostsDropSlug removes the legacy posts.slug column (post URLs are
// id-based now). Idempotent: guards on information_schema; MySQL drops the
// column's unique index automatically along with the column.
func migratePostsDropSlug(log *zap.Logger) error {
	var n int64
	DB.Raw(
		"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'posts' AND column_name = 'slug'",
	).Scan(&n)
	if n == 0 {
		return nil
	}
	if err := DB.Exec("ALTER TABLE posts DROP COLUMN slug").Error; err != nil {
		return fmt.Errorf("drop posts.slug: %w", err)
	}
	log.Info("posts: dropped slug column")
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
