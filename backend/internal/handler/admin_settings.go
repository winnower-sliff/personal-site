package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type AdminSettingsHandler struct{}

func NewAdminSettingsHandler() *AdminSettingsHandler { return &AdminSettingsHandler{} }

func (h *AdminSettingsHandler) Get(c *gin.Context) {
	var configs []model.SiteConfig
	db.DB.Find(&configs)
	m := make(map[string]string, len(configs))
	for _, cfg := range configs {
		m[cfg.Key] = cfg.Value
	}
	response.OK(c, m)
}

func (h *AdminSettingsHandler) Update(c *gin.Context) {
	var m map[string]string
	if err := c.ShouldBindJSON(&m); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	for k, v := range m {
		var cfg model.SiteConfig
		if err := db.DB.Where("`key` = ?", k).First(&cfg).Error; err != nil {
			db.DB.Create(&model.SiteConfig{Key: k, Value: v})
		} else {
			cfg.Value = v
			db.DB.Save(&cfg)
		}
	}
	response.OK(c, gin.H{"updated": len(m)})
}
