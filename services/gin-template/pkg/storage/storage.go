package storage

import (
	"context"
	"io"
)

// Uploader 静态文件存储。当前实现为腾讯云 COS，后续可替换为其它对象存储。
type Uploader interface {
	// Configured 是否配置了可用的存储凭证
	Configured() bool
	// Upload 上传文件并返回可公开访问的 URL
	Upload(ctx context.Context, key string, body io.Reader, contentType string) (string, error)
}
