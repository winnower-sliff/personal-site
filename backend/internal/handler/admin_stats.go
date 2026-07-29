package handler

import (
	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type StatsHandler struct{}

func NewStatsHandler() *StatsHandler { return &StatsHandler{} }

func (h *StatsHandler) Overview(c *gin.Context) {
	var postCount, publishedCount, projectCount, linkCount, msgCount, commentCount, visitCount int64
	db.DB.Model(&model.Post{}).Count(&postCount)
	db.DB.Model(&model.Post{}).Where("status = ?", "published").Count(&publishedCount)
	db.DB.Model(&model.Project{}).Count(&projectCount)
	db.DB.Model(&model.Link{}).Where("status = ?", 1).Count(&linkCount)
	db.DB.Model(&model.Message{}).Count(&msgCount)
	db.DB.Model(&model.Comment{}).Count(&commentCount)
	db.DB.Model(&model.VisitLog{}).Count(&visitCount)

	var recentPosts []model.Post
	db.DB.Select("id, title, slug, status, views, created_at").Order("id DESC").Limit(5).Find(&recentPosts)
	var recentMessages []model.Message
	db.DB.Order("id DESC").Limit(5).Find(&recentMessages)

	response.OK(c, gin.H{
		"posts":           postCount,
		"publishedPosts":  publishedCount,
		"projects":        projectCount,
		"links":           linkCount,
		"messages":        msgCount,
		"comments":        commentCount,
		"visits":          visitCount,
		"recentPosts":     recentPosts,
		"recentMessages":  recentMessages,
	})
}
