package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/response"
)

type MessageHandler struct{}

func NewMessageHandler() *MessageHandler { return &MessageHandler{} }

type messageForm struct {
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email"`
	Content string `json:"content" binding:"required"`
}

func (h *MessageHandler) Create(c *gin.Context) {
	var f messageForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "昵称和内容为必填")
		return
	}
	msg := model.Message{
		Name: f.Name, Email: f.Email, Content: f.Content, IP: c.ClientIP(),
	}
	if err := db.DB.Create(&msg).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "提交失败")
		return
	}
	response.OK(c, gin.H{"id": msg.ID, "message": "留言已提交"})
}

func (h *MessageHandler) AdminList(c *gin.Context) {
	page, size := pagination(c)
	q := db.DB.Model(&model.Message{})
	if c.Query("unread") == "1" {
		q = q.Where("is_read = ?", false)
	}
	var total int64
	q.Count(&total)
	var list []model.Message
	q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list)
	response.OK(c, gin.H{"list": list, "total": total, "page": page, "size": size})
}

func (h *MessageHandler) Update(c *gin.Context) {
	var msg model.Message
	if err := db.DB.First(&msg, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "留言不存在")
		return
	}
	var f struct {
		IsRead *bool `json:"isRead"`
	}
	if err := c.ShouldBindJSON(&f); err != nil || f.IsRead == nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	msg.IsRead = *f.IsRead
	db.DB.Save(&msg)
	response.OK(c, msg)
}

func (h *MessageHandler) Delete(c *gin.Context) {
	if err := db.DB.Delete(&model.Message{}, c.Param("id")).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "删除失败")
		return
	}
	response.OK(c, gin.H{"id": c.Param("id")})
}
