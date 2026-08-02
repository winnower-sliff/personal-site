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
	// View count is best-effort and non-critical; fire-and-forget so it never
	// blocks the SSR response. A recover guards the goroutine against panics.
	go func(id uint) {
		defer func() { _ = recover() }()
		db.DB.Model(&model.Post{}).Where("id = ?", id).UpdateColumn("views", gorm.Expr("views + 1"))
	}(post.ID)
	response.OK(c, post)
}

func (h *PostHandler) Archive(c *gin.Context) {
	items, err := h.queryArchive()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "查询失败")
		return
	}
	response.OK(c, gin.H{"list": items})
}

type archiveItem struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	PublishedAt *time.Time `json:"publishedAt"`
	Category    string     `json:"category"`
}

func (h *PostHandler) queryArchive() ([]archiveItem, error) {
	var items []archiveItem
	err := db.DB.Table("posts").
		Select("posts.id, posts.title, posts.slug, posts.published_at, categories.name AS category").
		Joins("LEFT JOIN categories ON categories.id = posts.category_id").
		Where("posts.status = ?", "published").
		Order("posts.published_at DESC, posts.id DESC").
		Scan(&items).Error
	return items, err
}

// Bootstrap returns categories + tags + archive in one shot, used by blog list
// and post detail pages to cut SSR RTTs.
func (h *PostHandler) Bootstrap(c *gin.Context) {
	var categories []model.Category
	if err := db.DB.Order("sort ASC, id ASC").Find(&categories).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "查询失败")
		return
	}

	type tagWithCount struct {
		model.Tag
		Count int64 `json:"count" gorm:"column:count"`
	}
	var tags []tagWithCount
	sub := "(SELECT COUNT(*) FROM post_tags pt JOIN posts p ON p.id = pt.post_id WHERE pt.tag_id = tags.id AND p.status = 'published')"
	if err := db.DB.Model(&model.Tag{}).
		Select("tags.*, " + sub + " AS count").
		Order("count DESC, tags.id ASC").
		Find(&tags).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "查询失败")
		return
	}

	archive, err := h.queryArchive()
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "查询失败")
		return
	}

	response.OK(c, gin.H{
		"categories": categories,
		"tags":       tags,
		"archive":    archive,
	})
}
