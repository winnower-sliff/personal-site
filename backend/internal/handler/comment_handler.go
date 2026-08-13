package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type CommentHandler struct{}

func NewCommentHandler() *CommentHandler { return &CommentHandler{} }

type commentForm struct {
	ParentID *uint  `json:"parentId"`
	Nickname string `json:"nickname" binding:"required"`
	Email    string `json:"email"`
	Content  string `json:"content" binding:"required"`
}

// postBySlug loads a post by its slug (URL param) or writes a 404 and returns
// ok=false so the caller can bail out.
func (h *CommentHandler) postBySlug(c *gin.Context) (*model.Post, bool) {
	var post model.Post
	if err := db.DB.Select("id").Where("slug = ?", c.Param("slug")).First(&post).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "文章不存在")
		return nil, false
	}
	return &post, true
}

// Create adds a comment to the post identified by :slug in the URL.
// Comments are published immediately; there is no moderation step.
func (h *CommentHandler) Create(c *gin.Context) {
	post, ok := h.postBySlug(c)
	if !ok {
		return
	}
	var f commentForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "昵称和内容为必填")
		return
	}
	cm := model.Comment{
		PostID: post.ID, ParentID: f.ParentID,
		Nickname: f.Nickname, Email: f.Email, Content: f.Content,
		IP: c.ClientIP(),
	}
	if err := db.DB.Create(&cm).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "提交失败")
		return
	}
	response.OK(c, gin.H{"id": cm.ID, "message": "评论发表成功"})
}

// List returns every comment of a post (by :slug), oldest first, for public display.
func (h *CommentHandler) List(c *gin.Context) {
	post, ok := h.postBySlug(c)
	if !ok {
		return
	}
	var list []model.Comment
	db.DB.Where("post_id = ?", post.ID).Order("created_at ASC").Find(&list)
	response.OK(c, gin.H{"list": list})
}

// AdminListByPost returns a paginated list of comments for a post (by :id)
// for the dedicated admin comment management page.
func (h *CommentHandler) AdminListByPost(c *gin.Context) {
	page, size := pagination(c)
	q := db.DB.Model(&model.Comment{}).Where("post_id = ?", c.Param("id"))
	var total int64
	q.Count(&total)
	var list []model.Comment
	q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list)
	response.OK(c, gin.H{"list": list, "total": total, "page": page, "size": size})
}

// Delete soft-deletes a single comment.
func (h *CommentHandler) Delete(c *gin.Context) {
	if err := db.DB.Delete(&model.Comment{}, c.Param("commentId")).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "删除失败")
		return
	}
	response.OK(c, gin.H{"id": c.Param("commentId")})
}
