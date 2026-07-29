package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type AdminCategoryHandler struct{}

func NewAdminCategoryHandler() *AdminCategoryHandler { return &AdminCategoryHandler{} }

type categoryForm struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
}

func (h *AdminCategoryHandler) List(c *gin.Context) {
	var list []model.Category
	db.DB.Order("sort ASC, id ASC").Find(&list)
	response.OK(c, gin.H{"list": list})
}

func (h *AdminCategoryHandler) Create(c *gin.Context) {
	var f categoryForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	cat := model.Category{Name: f.Name, Slug: f.Slug, Description: f.Description, Sort: f.Sort}
	if cat.Slug == "" {
		cat.Slug = slugify(f.Name)
	}
	if err := db.DB.Create(&cat).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "创建失败（slug 可能重复）")
		return
	}
	response.OK(c, cat)
}

func (h *AdminCategoryHandler) Update(c *gin.Context) {
	var cat model.Category
	if err := db.DB.First(&cat, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "分类不存在")
		return
	}
	var f categoryForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	cat.Name = f.Name
	cat.Slug = f.Slug
	cat.Description = f.Description
	cat.Sort = f.Sort
	if cat.Slug == "" {
		cat.Slug = slugify(f.Name)
	}
	if err := db.DB.Save(&cat).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "更新失败（slug 可能重复）")
		return
	}
	response.OK(c, cat)
}

func (h *AdminCategoryHandler) Delete(c *gin.Context) {
	if err := db.DB.Delete(&model.Category{}, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "删除失败（可能仍有文章使用）")
		return
	}
	response.OK(c, gin.H{"id": c.Param("id")})
}
