package handler

import (
	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type ProjectHandler struct{}

func NewProjectHandler() *ProjectHandler { return &ProjectHandler{} }

func (h *ProjectHandler) List(c *gin.Context) {
	var projects []model.Project
	if err := db.DB.Order("sort ASC, id DESC").Find(&projects).Error; err != nil {
		response.Fail(c, 500, 500, "查询失败")
		return
	}
	response.OK(c, gin.H{"list": projects})
}
