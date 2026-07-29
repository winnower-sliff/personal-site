package handler

import (
	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type LinkHandler struct{}

func NewLinkHandler() *LinkHandler { return &LinkHandler{} }

func (h *LinkHandler) List(c *gin.Context) {
	var links []model.Link
	if err := db.DB.Where("status = ?", 1).Order("sort ASC, id ASC").Find(&links).Error; err != nil {
		response.Fail(c, 500, 500, "查询失败")
		return
	}
	response.OK(c, gin.H{"list": links})
}
