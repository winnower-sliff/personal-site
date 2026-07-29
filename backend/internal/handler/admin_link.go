package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type AdminLinkHandler struct{}

func NewAdminLinkHandler() *AdminLinkHandler { return &AdminLinkHandler{} }

type linkForm struct {
	Name        string `json:"name" binding:"required"`
	URL         string `json:"url" binding:"required"`
	Description string `json:"description"`
	Logo        string `json:"logo"`
	Sort        int    `json:"sort"`
	Status      int8   `json:"status"`
}

func (h *AdminLinkHandler) List(c *gin.Context) {
	var list []model.Link
	db.DB.Order("sort ASC, id ASC").Find(&list)
	response.OK(c, gin.H{"list": list})
}

func (h *AdminLinkHandler) Create(c *gin.Context) {
	var f linkForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	l := model.Link{Name: f.Name, URL: f.URL, Description: f.Description, Logo: f.Logo, Sort: f.Sort, Status: f.Status}
	if l.Status == 0 {
		l.Status = 1
	}
	if err := db.DB.Create(&l).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "创建失败")
		return
	}
	response.OK(c, l)
}

func (h *AdminLinkHandler) Update(c *gin.Context) {
	var l model.Link
	if err := db.DB.First(&l, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "友链不存在")
		return
	}
	var f linkForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	l.Name = f.Name
	l.URL = f.URL
	l.Description = f.Description
	l.Logo = f.Logo
	l.Sort = f.Sort
	l.Status = f.Status
	if err := db.DB.Save(&l).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "更新失败")
		return
	}
	response.OK(c, l)
}

func (h *AdminLinkHandler) Delete(c *gin.Context) {
	if err := db.DB.Delete(&model.Link{}, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "删除失败")
		return
	}
	response.OK(c, gin.H{"id": c.Param("id")})
}
