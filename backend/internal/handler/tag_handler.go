package handler

import (
	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type TagHandler struct{}

func NewTagHandler() *TagHandler { return &TagHandler{} }

func (h *TagHandler) List(c *gin.Context) {
	type tagWithCount struct {
		model.Tag
		Count int64 `json:"count" gorm:"column:count"`
	}
	var tags []tagWithCount
	sub := "(SELECT COUNT(*) FROM post_tags pt JOIN posts p ON p.id = pt.post_id WHERE pt.tag_id = tags.id AND p.status = 'published')"
	if err := db.DB.Model(&model.Tag{}).
		Select("tags.*, " + sub + " AS count").
		Order("count DESC, tags.id ASC").
		Find(&tags).Error; err != nil {
		response.Fail(c, 500, 500, "查询失败")
		return
	}
	response.OK(c, gin.H{"list": tags})
}
