package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type AdminPostHandler struct{}

func NewAdminPostHandler() *AdminPostHandler { return &AdminPostHandler{} }

type postForm struct {
	Title      string `json:"title" binding:"required"`
	Slug       string `json:"slug"`
	Summary    string `json:"summary"`
	Content    string `json:"content"`
	Cover      string `json:"cover"`
	CategoryID *uint  `json:"categoryId"`
	TagIDs     []uint `json:"tagIds"`
	Status     string `json:"status"`
	IsTop      bool   `json:"isTop"`
}

// postListItem extends Post with a per-post comment count for the admin list.
// It is assembled in Go (not scanned by GORM) so embedding Post here does not
// disturb the Tags many2many preload's foreign-key derivation.
type postListItem struct {
	model.Post
	CommentCount int64 `json:"commentCount"`
}

func (h *AdminPostHandler) List(c *gin.Context) {
	page, size := pagination(c)
	q := db.DB.Model(&model.Post{})
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	if kw := c.Query("keyword"); kw != "" {
		q = q.Where("title LIKE ?", "%"+kw+"%")
	}
	var total int64
	q.Count(&total)
	var posts []model.Post
	if err := q.Preload("Category").Preload("Tags").
		Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&posts).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "查询失败")
		return
	}

	// One grouped query for comment counts of the current page's posts (no N+1).
	counts := make(map[uint]int64)
	if len(posts) > 0 {
		ids := make([]uint, 0, len(posts))
		for _, p := range posts {
			ids = append(ids, p.ID)
		}
		type ccRow struct {
			PostID uint
			Cnt    int64 `gorm:"column:cnt"`
		}
		var rows []ccRow
		db.DB.Model(&model.Comment{}).
			Select("post_id, COUNT(*) AS cnt").
			Where("post_id IN ?", ids).
			Group("post_id").
			Scan(&rows)
		for _, r := range rows {
			counts[r.PostID] = r.Cnt
		}
	}

	items := make([]postListItem, 0, len(posts))
	for _, p := range posts {
		items = append(items, postListItem{Post: p, CommentCount: counts[p.ID]})
	}
	response.OK(c, gin.H{"list": items, "total": total, "page": page, "size": size})
}

func (h *AdminPostHandler) Get(c *gin.Context) {
	var post model.Post
	if err := db.DB.Preload("Tags").Preload("Category").First(&post, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "文章不存在")
		return
	}
	response.OK(c, post)
}

func (h *AdminPostHandler) Create(c *gin.Context) {
	var f postForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	post := model.Post{
		Title: f.Title, Slug: f.Slug, Summary: f.Summary, Content: f.Content,
		Cover: f.Cover, CategoryID: f.CategoryID, Status: f.Status, IsTop: f.IsTop,
	}
	if post.Status == "" {
		post.Status = "draft"
	}
	if post.Slug == "" {
		post.Slug = slugify(f.Title)
	}
	if post.Status == "published" {
		now := time.Now()
		post.PublishedAt = &now
	}
	if err := db.DB.Create(&post).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "创建失败: "+err.Error())
		return
	}
	if len(f.TagIDs) > 0 {
		db.DB.Model(&post).Association("Tags").Replace(tagRefs(f.TagIDs))
	}
	response.OK(c, post)
}

func (h *AdminPostHandler) Update(c *gin.Context) {
	var post model.Post
	if err := db.DB.First(&post, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "文章不存在")
		return
	}
	var f postForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	oldStatus := post.Status
	post.Title = f.Title
	post.Slug = f.Slug
	post.Summary = f.Summary
	post.Content = f.Content
	post.Cover = f.Cover
	post.CategoryID = f.CategoryID
	post.Status = f.Status
	post.IsTop = f.IsTop
	if post.Status == "published" && oldStatus != "published" {
		now := time.Now()
		post.PublishedAt = &now
	}
	if err := db.DB.Save(&post).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "更新失败: "+err.Error())
		return
	}
	db.DB.Model(&post).Association("Tags").Replace(tagRefs(f.TagIDs))
	response.OK(c, post)
}

func (h *AdminPostHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	// Soft-delete the post and its comments in one transaction so deleting an
	// article never leaves orphan comments behind (DB-level cascade does not
	// fire on GORM soft delete, hence the app-level cascade here).
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Delete(&model.Comment{}, "post_id = ?", id).Error; e != nil {
			return e
		}
		return tx.Delete(&model.Post{}, id).Error
	})
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "删除失败")
		return
	}
	response.OK(c, gin.H{"id": id})
}
