package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
)

var ErrMediaNotFound = errors.New("media asset not found")

// MediaService 媒体素材库服务
type MediaService interface {
	Record(ctx context.Context, asset *dto.MediaAssetResponse) error
	List(ctx context.Context, req *dto.ListMediaRequest) (*dto.ListMediaResponse, error)
	Delete(ctx context.Context, id string) error
}

type mediaService struct {
	repo repository.MediaRepository
}

// NewMediaService 创建媒体素材库服务实例
func NewMediaService(repo repository.MediaRepository) MediaService {
	return &mediaService{repo: repo}
}

// Record 上传成功后登记素材；失败不影响上传本身
func (s *mediaService) Record(ctx context.Context, asset *dto.MediaAssetResponse) error {
	item := &model.MediaAsset{
		ID:           asset.ID,
		Name:         asset.Name,
		URL:          asset.URL,
		Key:          asset.Key,
		Mime:         asset.Mime,
		Size:         asset.Size,
		Kind:         asset.Kind,
		Scope:        asset.Scope,
		UploaderID:   asset.UploaderID,
		UploaderName: asset.UploaderName,
		CreatedAt:    time.Now(),
	}
	if item.ID == "" {
		item.ID = uuid.NewString()
	}
	return s.repo.Create(ctx, item)
}

func (s *mediaService) List(ctx context.Context, req *dto.ListMediaRequest) (*dto.ListMediaResponse, error) {
	req.SetDefaults()
	filter := repository.MediaFilter{
		Kind:    req.Kind,
		Scope:   strings.TrimSpace(req.Scope),
		Keyword: strings.TrimSpace(req.Keyword),
		Offset:  (req.Page - 1) * req.PageSize,
		Limit:   req.PageSize,
	}
	assets, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	total, err := s.repo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}
	kindCounts, err := s.repo.KindCounts(ctx)
	if err != nil {
		return nil, err
	}
	totalSize, err := s.repo.TotalSize(ctx)
	if err != nil {
		return nil, err
	}
	today := time.Now().Truncate(24 * time.Hour)
	todayCount, err := s.repo.CountSince(ctx, today)
	if err != nil {
		return nil, err
	}

	list := make([]*dto.MediaAssetResponse, len(assets))
	for i, asset := range assets {
		list[i] = &dto.MediaAssetResponse{
			ID:           asset.ID,
			Name:         asset.Name,
			URL:          asset.URL,
			Key:          asset.Key,
			Mime:         asset.Mime,
			Size:         asset.Size,
			Kind:         asset.Kind,
			Scope:        asset.Scope,
			UploaderID:   asset.UploaderID,
			UploaderName: asset.UploaderName,
			CreatedAt:    asset.CreatedAt.Format(time.RFC3339),
		}
	}

	return &dto.ListMediaResponse{
		Page:     req.Page,
		PageSize: req.PageSize,
		Total:    total,
		Stats: &dto.MediaStatsResponse{
			Total:     kindCounts[model.MediaKindImage] + kindCounts[model.MediaKindVideo] + kindCounts[model.MediaKindFile],
			Today:     todayCount,
			TotalSize: totalSize,
			ByKind:    kindCounts,
		},
		List: list,
	}, nil
}

// Delete 只删库记录，不动对象存储里的文件（避免素材仍被其它内容引用时断链）
func (s *mediaService) Delete(ctx context.Context, id string) error {
	asset, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if asset == nil {
		return ErrMediaNotFound
	}
	return s.repo.Delete(ctx, id)
}
