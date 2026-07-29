package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"personal-site/internal/config"
	"personal-site/internal/db"
	"personal-site/internal/model"
	"personal-site/internal/pkg/jwt"
	"personal-site/internal/pkg/response"
)

type AuthHandler struct {
	cfg *config.Config
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg}
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}

	var user model.User
	if err := db.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		response.Fail(c, http.StatusUnauthorized, 401, "用户名或密码错误")
		return
	}
	if user.Status != 1 {
		response.Fail(c, http.StatusForbidden, 403, "账号已禁用")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		response.Fail(c, http.StatusUnauthorized, 401, "用户名或密码错误")
		return
	}

	token, err := jwt.Generate(h.cfg, user.ID, user.Username, user.Role)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "生成令牌失败")
		return
	}
	response.OK(c, gin.H{
		"token":    token,
		"username": user.Username,
		"nickname": user.Nickname,
		"role":     user.Role,
	})
}

func (h *AuthHandler) Profile(c *gin.Context) {
	uid, _ := c.Get("uid")
	var user model.User
	if err := db.DB.First(&user, uid).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "用户不存在")
		return
	}
	response.OK(c, gin.H{
		"username": user.Username,
		"nickname": user.Nickname,
		"email":    user.Email,
		"role":     user.Role,
	})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	uid, _ := c.Get("uid")
	var req struct {
		OldPassword string `json:"oldPassword" binding:"required"`
		NewPassword string `json:"newPassword" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "参数错误")
		return
	}
	var user model.User
	if err := db.DB.First(&user, uid).Error; err != nil {
		response.Fail(c, http.StatusNotFound, 404, "用户不存在")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "原密码错误")
		return
	}
	if len(req.NewPassword) < 6 {
		response.Fail(c, http.StatusBadRequest, 400, "新密码至少 6 位")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "加密失败")
		return
	}
	user.PasswordHash = string(hash)
	if err := db.DB.Save(&user).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "保存失败")
		return
	}
	response.OK(c, gin.H{"ok": true})
}
