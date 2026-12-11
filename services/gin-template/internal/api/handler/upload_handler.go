package handler

import (
	"fmt"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/pkg/response"
)

const maxUploadSize = 10 * 1024 * 1024

// UploadFile 通用图片上传（头像 / 文章封面等）
// @Summary 上传图片到对象存储
// @Description 上传图片并返回可直接访问的 URL，仅系统管理员可用
// @Tags 文件上传
// @Accept multipart/form-data
// @Produce json
// @Security Bearer
// @Param file formData file true "图片文件"
// @Param scope formData string false "用途：avatar / article / cover"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /api/v1/upload [post]
func (h *Handler) UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请选择要上传的文件")
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !isAllowedImageExt(ext) {
		response.BadRequest(c, "仅支持 png/jpg/jpeg/webp 格式")
		return
	}
	if file.Size > maxUploadSize {
		response.BadRequest(c, "图片不能超过 10MB")
		return
	}
	if h.storage == nil || !h.storage.Configured() {
		response.Error(c, 503, "对象存储未配置，请检查 COS 的 secret_id / secret_key")
		return
	}

	scope := normalizeUploadScope(c.PostForm("scope"))
	key := fmt.Sprintf(
		"%s/%s/%s%s",
		scope,
		time.Now().Format("2006/01"),
		uuid.NewString(),
		ext,
	)

	src, err := file.Open()
	if err != nil {
		response.InternalError(c, err)
		return
	}
	defer src.Close()

	url, err := h.storage.Upload(c.Request.Context(), key, src, imageContentType(ext))
	if err != nil {
		response.Error(c, 502, "上传到对象存储失败："+err.Error())
		return
	}

	// 登记到媒体素材库；登记失败不影响上传结果
	if h.media != nil {
		_ = h.media.Record(c.Request.Context(), &dto.MediaAssetResponse{
			ID:           uuid.NewString(),
			Name:         file.Filename,
			URL:          url,
			Key:          key,
			Mime:         imageContentType(ext),
			Size:         file.Size,
			Kind:         model.MediaKindImage,
			Scope:        scope,
			UploaderID:   c.GetString("userID"),
			UploaderName: c.GetString("username"),
		})
	}

	response.Success(c, gin.H{
		"url": url,
		"key": key,
	})
}

func normalizeUploadScope(scope string) string {
	switch strings.TrimSpace(scope) {
	case "avatar", "article", "cover", "site", "media":
		return strings.TrimSpace(scope)
	default:
		return "files"
	}
}

func isAllowedImageExt(ext string) bool {
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif":
		return true
	default:
		return false
	}
}

func imageContentType(ext string) string {
	if contentType := mime.TypeByExtension(ext); contentType != "" {
		return contentType
	}
	return "application/octet-stream"
}
