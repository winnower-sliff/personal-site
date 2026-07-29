package handler

import (
	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type SiteConfigHandler struct{}

func NewSiteConfigHandler() *SiteConfigHandler { return &SiteConfigHandler{} }

func (h *SiteConfigHandler) GetAll(c *gin.Context) {
	var configs []model.SiteConfig
	if err := db.DB.Find(&configs).Error; err != nil {
		response.Fail(c, 500, 500, "查询失败")
		return
	}
	m := make(map[string]string, len(configs))
	for _, cfg := range configs {
		m[cfg.Key] = cfg.Value
	}
	response.OK(c, m)
}
