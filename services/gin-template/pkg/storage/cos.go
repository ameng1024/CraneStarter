package storage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/tencentyun/cos-go-sdk-v5"

	"aurvis.cn/crane-starter/gin-template/pkg/config"
)

// COSStorage 腾讯云对象存储
type COSStorage struct {
	client  *cos.Client
	bucket  string
	region  string
	baseURL string
	prefix  string
}

// NewCOS 创建 COS 存储实例。凭证为空时 Configured() 返回 false。
func NewCOS(cfg config.COSConfig) *COSStorage {
	s := &COSStorage{
		bucket:  strings.TrimSpace(cfg.Bucket),
		region:  strings.TrimSpace(cfg.Region),
		baseURL: strings.TrimSuffix(strings.TrimSpace(cfg.BaseURL), "/"),
		prefix:  strings.Trim(cfg.Prefix, "/"),
	}

	if cfg.SecretID == "" || cfg.SecretKey == "" || s.bucket == "" || s.region == "" {
		return s
	}

	bucketURL, err := url.Parse(fmt.Sprintf("https://%s.cos.%s.myqcloud.com", s.bucket, s.region))
	if err != nil {
		return s
	}
	s.client = cos.NewClient(
		&cos.BaseURL{BucketURL: bucketURL},
		&http.Client{
			Transport: &cos.AuthorizationTransport{
				SecretID:  cfg.SecretID,
				SecretKey: cfg.SecretKey,
			},
		},
	)
	return s
}

// Configured 是否具备上传条件
func (s *COSStorage) Configured() bool {
	return s.client != nil
}

// Upload 上传文件，返回公开访问地址。key 为桶内相对路径。
func (s *COSStorage) Upload(ctx context.Context, key string, body io.Reader, contentType string) (string, error) {
	if !s.Configured() {
		return "", fmt.Errorf("对象存储未配置")
	}

	key = strings.TrimPrefix(key, "/")
	if s.prefix != "" {
		key = s.prefix + "/" + key
	}

	options := &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: contentType,
		},
	}
	if _, err := s.client.Object.Put(ctx, key, body, options); err != nil {
		return "", err
	}

	base := s.baseURL
	if base == "" {
		base = fmt.Sprintf("https://%s.cos.%s.myqcloud.com", s.bucket, s.region)
	}
	return base + "/" + key, nil
}
