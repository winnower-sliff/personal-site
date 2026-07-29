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
	var tags []model.Tag
	if err := db.DB.Order("id ASC").Find(&tags).Error; err != nil {
		response.Fail(c, 500, 500, "查询失败")
		return
	}
	response.OK(c, gin.H{"list": tags})
}
