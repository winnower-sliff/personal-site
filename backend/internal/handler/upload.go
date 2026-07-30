package handler

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"personal-site/internal/pkg/response"
)

const maxUploadSize = 5 << 20 // 5MB

var allowedImageExt = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
}

type UploadHandler struct {
	dir string
}

func NewUploadHandler() *UploadHandler {
	dir := os.Getenv("UPLOAD_DIR")
	if dir == "" {
		dir = "./uploads"
	}
	return &UploadHandler{dir: dir}
}

func (h *UploadHandler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize)

	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, http.StatusBadRequest, 400, "文件过大或无效（最大 5MB）")
		return
	}

	if !strings.HasPrefix(file.Header.Get("Content-Type"), "image/") {
		response.Fail(c, http.StatusBadRequest, 400, "仅允许图片文件")
		return
	}

	ext := strings.ToLower(filepath.Ext(filepath.Base(file.Filename)))
	if !allowedImageExt[ext] {
		response.Fail(c, http.StatusBadRequest, 400, "不支持的图片格式（仅 jpg/png/gif/webp）")
		return
	}

	randBytes := make([]byte, 16)
	if _, err := rand.Read(randBytes); err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "生成文件名失败")
		return
	}
	filename := hex.EncodeToString(randBytes) + ext

	if err := os.MkdirAll(h.dir, 0o755); err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "创建目录失败")
		return
	}
	dst := filepath.Join(h.dir, filename)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		response.Fail(c, http.StatusInternalServerError, 500, "保存文件失败")
		return
	}

	response.OK(c, gin.H{"url": "/static/uploads/" + filename})
}
