package handler

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
)

func pagination(c *gin.Context) (page, size int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ = strconv.Atoi(c.DefaultQuery("size", "10"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}
	return
}

var slugRe = regexp.MustCompile(`[^a-z0-9一-龥]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = slugRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "post"
	}
	return s
}

func tagRefs(ids []uint) []model.Tag {
	if len(ids) == 0 {
		return []model.Tag{}
	}
	var tags []model.Tag
	db.DB.Where("id IN ?", ids).Find(&tags)
	return tags
}
