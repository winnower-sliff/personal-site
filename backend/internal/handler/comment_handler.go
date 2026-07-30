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
	TargetType string `json:"targetType" binding:"required"`
	TargetID   uint   `json:"targetId" binding:"required"`
	ParentID   *uint  `json:"parentId"`
	Nickname   string `json:"nickname" binding:"required"`
	Email      string `json:"email"`
	Content    string `json:"content" binding:"required"`
}

func (h *CommentHandler) Create(c *gin.Context) {
	var f commentForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "昵称和内容为必填")
		return
	}
	cm := model.Comment{
		TargetType: f.TargetType, TargetID: f.TargetID, ParentID: f.ParentID,
		Nickname: f.Nickname, Email: f.Email, Content: f.Content,
		Status: "approved", IP: c.ClientIP(),
	}
	if err := db.DB.Create(&cm).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "提交失败")
		return
	}
	response.OK(c, gin.H{"id": cm.ID, "message": "评论已提交，审核后将显示"})
}

func (h *CommentHandler) List(c *gin.Context) {
	targetType := c.Query("targetType")
	targetID := c.Query("targetId")
	if targetType == "" || targetID == "" {
		response.Fail(c, http.StatusBadRequest, 400, "缺少 targetType/targetId")
		return
	}
	var list []model.Comment
	db.DB.Where("target_type = ? AND target_id = ? AND status = ?", targetType, targetID, "approved").
		Order("created_at ASC").Find(&list)
	response.OK(c, gin.H{"list": list})
}

func (h *CommentHandler) AdminList(c *gin.Context) {
	page, size := pagination(c)
	q := db.DB.Model(&model.Comment{})
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	var total int64
	q.Count(&total)
	var list []model.Comment
	q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list)
	response.OK(c, gin.H{"list": list, "total": total, "page": page, "size": size})
}

func (h *CommentHandler) Update(c *gin.Context) {
	var cm model.Comment
	if err := db.DB.First(&cm, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "评论不存在")
		return
	}
	var f struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&f); err != nil || f.Status == "" {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	if f.Status != "approved" && f.Status != "rejected" && f.Status != "pending" {
		response.Fail(c, http.StatusBadRequest, 400, "无效状态")
		return
	}
	cm.Status = f.Status
	db.DB.Save(&cm)
	response.OK(c, cm)
}

func (h *CommentHandler) Delete(c *gin.Context) {
	if err := db.DB.Delete(&model.Comment{}, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "删除失败")
		return
	}
	response.OK(c, gin.H{"id": c.Param("id")})
}
