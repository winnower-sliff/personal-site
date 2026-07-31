package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type PostHandler struct{}

func NewPostHandler() *PostHandler { return &PostHandler{} }

func (h *PostHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 10
	}

	category := c.Query("category")
	tag := c.Query("tag")
	keyword := c.Query("q")

	q := db.DB.Model(&model.Post{}).Where("status = ?", "published")
	if category != "" {
		q = q.Where("category_id IN (SELECT id FROM categories WHERE slug = ?)", category)
	}
	if tag != "" {
		q = q.Where("id IN (SELECT post_id FROM post_tags WHERE tag_id IN (SELECT id FROM tags WHERE slug = ?))", tag)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(title LIKE ? OR summary LIKE ? OR content LIKE ?)", like, like, like)
	}

	var total int64
	q.Count(&total)

	var posts []model.Post
	if err := q.Preload("Category").Preload("Tags").Omit("content").
		Order("is_top DESC, published_at DESC, id DESC").
		Offset((page - 1) * size).Limit(size).
		Find(&posts).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "查询失败")
		return
	}
	response.OK(c, gin.H{"list": posts, "total": total, "page": page, "size": size})
}

func (h *PostHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")
	var post model.Post
	if err := db.DB.Preload("Category").Preload("Tags").
		Where("slug = ? AND status = ?", slug, "published").First(&post).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "文章不存在")
		return
	}
	db.DB.Model(&post).UpdateColumn("views", gorm.Expr("views + 1"))
	response.OK(c, post)
}

func (h *PostHandler) Archive(c *gin.Context) {
	type archiveItem struct {
		ID          uint       `json:"id"`
		Title       string     `json:"title"`
		Slug        string     `json:"slug"`
		PublishedAt *time.Time `json:"publishedAt"`
		Category    string     `json:"category"`
	}
	var items []archiveItem
	if err := db.DB.Table("posts").
		Select("posts.id, posts.title, posts.slug, posts.published_at, categories.name AS category").
		Joins("LEFT JOIN categories ON categories.id = posts.category_id").
		Where("posts.status = ?", "published").
		Order("posts.published_at DESC, posts.id DESC").
		Scan(&items).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "查询失败")
		return
	}
	response.OK(c, gin.H{"list": items})
}
