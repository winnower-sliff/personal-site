package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type AdminProjectHandler struct{}

func NewAdminProjectHandler() *AdminProjectHandler { return &AdminProjectHandler{} }

type projectForm struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Cover       string `json:"cover"`
	TechStack   string `json:"techStack"`
	DemoURL     string `json:"demoUrl"`
	RepoURL     string `json:"repoUrl"`
	Sort        int    `json:"sort"`
}

func (h *AdminProjectHandler) List(c *gin.Context) {
	page, size := pagination(c)
	var total int64
	q := db.DB.Model(&model.Project{})
	if kw := c.Query("keyword"); kw != "" {
		q = q.Where("name LIKE ?", "%"+kw+"%")
	}
	q.Count(&total)
	var list []model.Project
	q.Order("sort ASC, id DESC").Offset((page - 1) * size).Limit(size).Find(&list)
	response.OK(c, gin.H{"list": list, "total": total, "page": page, "size": size})
}

func (h *AdminProjectHandler) Create(c *gin.Context) {
	var f projectForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	p := model.Project{Name: f.Name, Description: f.Description, Cover: f.Cover, TechStack: f.TechStack, DemoURL: f.DemoURL, RepoURL: f.RepoURL, Sort: f.Sort}
	if err := db.DB.Create(&p).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "创建失败")
		return
	}
	response.OK(c, p)
}

func (h *AdminProjectHandler) Update(c *gin.Context) {
	var p model.Project
	if err := db.DB.First(&p, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "项目不存在")
		return
	}
	var f projectForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	p.Name = f.Name
	p.Description = f.Description
	p.Cover = f.Cover
	p.TechStack = f.TechStack
	p.DemoURL = f.DemoURL
	p.RepoURL = f.RepoURL
	p.Sort = f.Sort
	if err := db.DB.Save(&p).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "更新失败")
		return
	}
	response.OK(c, p)
}

func (h *AdminProjectHandler) Delete(c *gin.Context) {
	if err := db.DB.Delete(&model.Project{}, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "删除失败")
		return
	}
	response.OK(c, gin.H{"id": c.Param("id")})
}
