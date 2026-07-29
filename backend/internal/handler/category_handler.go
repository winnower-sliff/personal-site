package handler

import (
	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type CategoryHandler struct{}

func NewCategoryHandler() *CategoryHandler { return &CategoryHandler{} }

func (h *CategoryHandler) List(c *gin.Context) {
	var categories []model.Category
	if err := db.DB.Order("sort ASC, id ASC").Find(&categories).Error; err != nil {
		response.Fail(c, 500, 500, "查询失败")
		return
	}
	response.OK(c, gin.H{"list": categories})
}
