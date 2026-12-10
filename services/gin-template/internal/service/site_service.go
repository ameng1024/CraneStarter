package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
)

var (
	ErrSiteAssetNotFound = errors.New("site asset not found")
	ErrSiteAssetInvalid  = errors.New("site asset invalid")
)

var positionPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

// SiteAssetService 站点素材服务接口
type SiteAssetService interface {
	List(ctx context.Context, req *dto.ListSiteAssetsRequest) (*dto.SiteAssetListResponse, error)
	Create(ctx context.Context, req *dto.CreateSiteAssetRequest) (*dto.SiteAssetResponse, error)
	Update(ctx context.Context, id string, req *dto.UpdateSiteAssetRequest) (*dto.SiteAssetResponse, error)
	Delete(ctx context.Context, id string) error
	GetPlacement(ctx context.Context, position string) (*dto.SitePlacementResponse, error)
}

type siteAssetService struct {
	repo repository.SiteAssetRepository
}

// NewSiteAssetService 创建站点素材服务实例
func NewSiteAssetService(repo repository.SiteAssetRepository) SiteAssetService {
	return &siteAssetService{repo: repo}
}

func (s *siteAssetService) List(ctx context.Context, req *dto.ListSiteAssetsRequest) (*dto.SiteAssetListResponse, error) {
	req.SetDefaults()
	filter := repository.SiteAssetFilter{
		Position: strings.TrimSpace(req.Position),
		Type:     req.Type,
		Keyword:  strings.TrimSpace(req.Keyword),
		Status:   req.Status,
	}

	list, err := s.repo.List(ctx, filter, (req.Page-1)*req.PageSize, req.PageSize)
	if err != nil {
		return nil, err
	}
	total, err := s.repo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.CountByType(ctx, filter.Position)
	if err != nil {
		return nil, err
	}

	items := make([]*dto.SiteAssetResponse, len(list))
	for i, asset := range list {
		items[i] = toSiteAssetResponse(asset)
	}

	return &dto.SiteAssetListResponse{
		Page:        req.Page,
		PageSize:    req.PageSize,
		Total:       total,
		BannerCount: counts[model.SiteAssetTypeBanner],
		UGCount:     counts[model.SiteAssetTypeUG],
		List:        items,
	}, nil
}

func (s *siteAssetService) Create(ctx context.Context, req *dto.CreateSiteAssetRequest) (*dto.SiteAssetResponse, error) {
	images := normalizeSiteAssetImages(req.Images, req.Image)
	if err := validateSiteAsset(
		req.Position,
		req.Type,
		req.Title,
		images,
		req.LinkType,
		req.Link,
	); err != nil {
		return nil, err
	}

	status := req.Status
	if status == "" {
		status = model.SiteAssetStatusEnabled
	}
	linkType := req.LinkType
	if linkType == "" {
		linkType = model.SiteLinkTypeNone
	}
	link := strings.TrimSpace(req.Link)
	if linkType == model.SiteLinkTypeNone {
		link = ""
	}

	asset := &model.SiteAsset{
		ID:          uuid.NewString(),
		Position:    strings.TrimSpace(req.Position),
		Type:        req.Type,
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Image:       images[0],
		Images:      images,
		LinkType:    linkType,
		Link:        link,
		Sort:        req.Sort,
		Status:      status,
	}
	if err := s.repo.Create(ctx, asset); err != nil {
		return nil, err
	}
	return toSiteAssetResponse(asset), nil
}

func (s *siteAssetService) Update(ctx context.Context, id string, req *dto.UpdateSiteAssetRequest) (*dto.SiteAssetResponse, error) {
	asset, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, ErrSiteAssetNotFound
	}

	if req.Position != nil {
		asset.Position = strings.TrimSpace(*req.Position)
	}
	if req.Type != nil {
		asset.Type = *req.Type
	}
	if req.Title != nil {
		asset.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		asset.Description = strings.TrimSpace(*req.Description)
	}
	if req.Images != nil {
		images := normalizeSiteAssetImages(*req.Images, "")
		if len(images) == 0 {
			return nil, fmt.Errorf("%w: 请至少上传一张图片", ErrSiteAssetInvalid)
		}
		asset.Image = images[0]
		asset.Images = images
	} else if req.Image != nil {
		images := normalizeSiteAssetImages(nil, *req.Image)
		asset.Image = images[0]
		asset.Images = images
	}
	if req.LinkType != nil {
		asset.LinkType = *req.LinkType
	}
	if req.Link != nil {
		asset.Link = strings.TrimSpace(*req.Link)
	}
	if req.Sort != nil {
		asset.Sort = *req.Sort
	}
	if req.Status != nil {
		asset.Status = *req.Status
	}

	if asset.LinkType == model.SiteLinkTypeNone {
		asset.Link = ""
	}
	if asset.LinkType == "" {
		asset.LinkType = model.SiteLinkTypeNone
	}

	if err := validateSiteAsset(
		asset.Position,
		asset.Type,
		asset.Title,
		siteAssetImages(asset),
		asset.LinkType,
		asset.Link,
	); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, asset); err != nil {
		return nil, err
	}
	return toSiteAssetResponse(asset), nil
}

func (s *siteAssetService) Delete(ctx context.Context, id string) error {
	asset, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if asset == nil {
		return ErrSiteAssetNotFound
	}
	return s.repo.Delete(ctx, id)
}

func (s *siteAssetService) GetPlacement(ctx context.Context, position string) (*dto.SitePlacementResponse, error) {
	position = strings.TrimSpace(position)
	if !positionPattern.MatchString(position) {
		return nil, fmt.Errorf("%w: invalid position", ErrSiteAssetInvalid)
	}

	list, err := s.repo.ListEnabled(ctx, position)
	if err != nil {
		return nil, err
	}

	result := &dto.SitePlacementResponse{
		Position: position,
		Banner:   make([]*dto.SiteAssetResponse, 0, len(list)),
		UG:       make([]*dto.SiteAssetResponse, 0, len(list)),
	}
	for _, asset := range list {
		item := toSiteAssetResponse(asset)
		switch asset.Type {
		case model.SiteAssetTypeBanner:
			result.Banner = append(result.Banner, item)
		case model.SiteAssetTypeUG:
			result.UG = append(result.UG, item)
		}
	}
	return result, nil
}

func normalizeSiteAssetImages(images []string, cover string) []string {
	result := make([]string, 0, len(images)+1)
	seen := make(map[string]struct{}, len(images)+1)
	for _, image := range images {
		image = strings.TrimSpace(image)
		if image == "" {
			continue
		}
		if _, ok := seen[image]; ok {
			continue
		}
		seen[image] = struct{}{}
		result = append(result, image)
	}
	if len(result) == 0 {
		cover = strings.TrimSpace(cover)
		if cover != "" {
			result = append(result, cover)
		}
	}
	return result
}

func siteAssetImages(asset *model.SiteAsset) []string {
	if len(asset.Images) > 0 {
		return asset.Images
	}
	return normalizeSiteAssetImages(nil, asset.Image)
}

func validateSiteAsset(position, assetType, title string, images []string, linkType, link string) error {
	if !positionPattern.MatchString(strings.TrimSpace(position)) {
		return fmt.Errorf("%w: 展位标识需为小写字母、数字、下划线或短横线", ErrSiteAssetInvalid)
	}
	if assetType != model.SiteAssetTypeBanner && assetType != model.SiteAssetTypeUG {
		return fmt.Errorf("%w: 类型仅支持 banner / ug", ErrSiteAssetInvalid)
	}
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("%w: 标题不能为空", ErrSiteAssetInvalid)
	}
	if len(images) == 0 {
		return fmt.Errorf("%w: 请上传图片", ErrSiteAssetInvalid)
	}
	if len(images) > 10 {
		return fmt.Errorf("%w: 最多上传 10 张图片", ErrSiteAssetInvalid)
	}
	switch linkType {
	case "", model.SiteLinkTypeNone:
		return nil
	case model.SiteLinkTypeURL:
		parsed, err := url.ParseRequestURI(link)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return fmt.Errorf("%w: 外部链接需以 http:// 或 https:// 开头", ErrSiteAssetInvalid)
		}
	case model.SiteLinkTypeApp:
		if strings.TrimSpace(link) == "" {
			return fmt.Errorf("%w: 请填写 APP 页面路径", ErrSiteAssetInvalid)
		}
	default:
		return fmt.Errorf("%w: 跳转类型不支持", ErrSiteAssetInvalid)
	}
	return nil
}

func toSiteAssetResponse(asset *model.SiteAsset) *dto.SiteAssetResponse {
	return &dto.SiteAssetResponse{
		ID:          asset.ID,
		Position:    asset.Position,
		Type:        asset.Type,
		Title:       asset.Title,
		Description: asset.Description,
		Image:       asset.Image,
		Images:      siteAssetImages(asset),
		LinkType:    asset.LinkType,
		Link:        asset.Link,
		Sort:        asset.Sort,
		Status:      asset.Status,
		CreatedAt:   asset.CreatedAt.Format(time.DateTime),
		UpdatedAt:   asset.UpdatedAt.Format(time.DateTime),
	}
}
