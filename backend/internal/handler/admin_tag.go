package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type AdminTagHandler struct{}

func NewAdminTagHandler() *AdminTagHandler { return &AdminTagHandler{} }

type tagForm struct {
	Name string `json:"name" binding:"required"`
	Slug string `json:"slug"`
}

func (h *AdminTagHandler) List(c *gin.Context) {
	var list []model.Tag
	db.DB.Order("id ASC").Find(&list)
	response.OK(c, gin.H{"list": list})
}

func (h *AdminTagHandler) Create(c *gin.Context) {
	var f tagForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	t := model.Tag{Name: f.Name, Slug: f.Slug}
	if t.Slug == "" {
		t.Slug = slugify(f.Name)
	}
	if err := db.DB.Create(&t).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "创建失败（slug 可能重复）")
		return
	}
	response.OK(c, t)
}

func (h *AdminTagHandler) Update(c *gin.Context) {
	var t model.Tag
	if err := db.DB.First(&t, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "标签不存在")
		return
	}
	var f tagForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	t.Name = f.Name
	t.Slug = f.Slug
	if t.Slug == "" {
		t.Slug = slugify(f.Name)
	}
	if err := db.DB.Save(&t).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "更新失败（slug 可能重复）")
		return
	}
	response.OK(c, t)
}

func (h *AdminTagHandler) Delete(c *gin.Context) {
	if err := db.DB.Delete(&model.Tag{}, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "删除失败")
		return
	}
	response.OK(c, gin.H{"id": c.Param("id")})
}
