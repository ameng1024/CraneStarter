package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
)

var (
	ErrAppVersionInvalid = errors.New("app version policy invalid")
)

// AppVersionService App 版本与强制更新服务
type AppVersionService interface {
	List(ctx context.Context) (*dto.AppVersionPolicyListResponse, error)
	Update(ctx context.Context, req *dto.UpdateAppVersionPolicyRequest) (*dto.AppVersionPolicyResponse, error)
	Check(ctx context.Context, platform, version string) (*dto.AppUpdateCheckResponse, error)
}

type appVersionService struct {
	repo repository.AppVersionRepository
}

// NewAppVersionService 创建 App 版本服务
func NewAppVersionService(repo repository.AppVersionRepository) AppVersionService {
	return &appVersionService{repo: repo}
}

func (s *appVersionService) List(ctx context.Context) (*dto.AppVersionPolicyListResponse, error) {
	list, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*dto.AppVersionPolicyResponse, 0, len(list))
	for _, policy := range list {
		items = append(items, toAppVersionPolicyResponse(policy))
	}
	return &dto.AppVersionPolicyListResponse{List: items}, nil
}

func (s *appVersionService) Update(ctx context.Context, req *dto.UpdateAppVersionPolicyRequest) (*dto.AppVersionPolicyResponse, error) {
	platform := strings.TrimSpace(req.Platform)
	minVersion := strings.TrimSpace(req.MinVersion)
	latestVersion := strings.TrimSpace(req.LatestVersion)
	downloadURL := strings.TrimSpace(req.DownloadURL)
	releaseNote := strings.TrimSpace(req.ReleaseNote)

	if latestVersion == "" {
		latestVersion = minVersion
	}
	if err := validateAppVersion(minVersion, latestVersion, downloadURL); err != nil {
		return nil, err
	}

	policy, err := s.repo.GetByPlatform(ctx, platform)
	if err != nil {
		return nil, err
	}
	isNew := policy == nil
	if isNew {
		policy = &model.AppVersionPolicy{
			ID:       uuid.NewString(),
			Platform: platform,
		}
	}

	policy.MinVersion = minVersion
	policy.LatestVersion = latestVersion
	policy.DownloadURL = downloadURL
	policy.ReleaseNote = releaseNote
	policy.Enabled = req.Enabled
	if isNew {
		err = s.repo.Create(ctx, policy)
	} else {
		err = s.repo.Update(ctx, policy)
	}
	if err != nil {
		return nil, err
	}
	return toAppVersionPolicyResponse(policy), nil
}

func (s *appVersionService) Check(ctx context.Context, platform, version string) (*dto.AppUpdateCheckResponse, error) {
	version = strings.TrimSpace(version)
	if _, err := parseAppVersion(version); err != nil {
		return nil, fmt.Errorf("%w: 当前版本号格式不正确，例如 1.2.3", ErrAppVersionInvalid)
	}

	policy, err := s.repo.GetByPlatform(ctx, platform)
	if err != nil {
		return nil, err
	}
	result := &dto.AppUpdateCheckResponse{
		Platform:       platform,
		CurrentVersion: version,
	}
	if policy == nil {
		return result, nil
	}

	latestVersion := policy.LatestVersion
	if latestVersion == "" {
		latestVersion = policy.MinVersion
	}
	minCompare, err := compareAppVersion(version, policy.MinVersion)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrAppVersionInvalid, err.Error())
	}
	latestCompare, err := compareAppVersion(version, latestVersion)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrAppVersionInvalid, err.Error())
	}

	result.Configured = true
	result.Enabled = policy.Enabled
	result.MinVersion = policy.MinVersion
	result.LatestVersion = latestVersion
	result.DownloadURL = policy.DownloadURL
	result.ReleaseNote = policy.ReleaseNote
	if !policy.Enabled {
		return result, nil
	}
	result.ForceUpdate = minCompare < 0
	result.HasUpdate = latestCompare < 0
	return result, nil
}

func validateAppVersion(minVersion, latestVersion, downloadURL string) error {
	if _, err := parseAppVersion(minVersion); err != nil {
		return fmt.Errorf("%w: 最低支持版本格式不正确，例如 1.2.3", ErrAppVersionInvalid)
	}
	if _, err := parseAppVersion(latestVersion); err != nil {
		return fmt.Errorf("%w: 最新版本格式不正确，例如 1.2.3", ErrAppVersionInvalid)
	}
	compare, err := compareAppVersion(latestVersion, minVersion)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrAppVersionInvalid, err.Error())
	}
	if compare < 0 {
		return fmt.Errorf("%w: 最新版本不能低于最低支持版本", ErrAppVersionInvalid)
	}
	if downloadURL != "" {
		parsed, err := url.ParseRequestURI(downloadURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return fmt.Errorf("%w: 下载地址需以 http:// 或 https:// 开头", ErrAppVersionInvalid)
		}
	}
	return nil
}

func parseAppVersion(version string) ([]int, error) {
	version = strings.TrimSpace(strings.ToLower(version))
	version = strings.TrimPrefix(version, "v")
	if version == "" {
		return nil, errors.New("版本号不能为空")
	}
	if idx := strings.IndexAny(version, "-+ "); idx >= 0 {
		version = version[:idx]
	}
	parts := strings.Split(version, ".")
	if len(parts) < 1 || len(parts) > 4 {
		return nil, errors.New("版本号需为 1.2.3 形式")
	}
	result := make([]int, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			return nil, errors.New("版本号需为 1.2.3 形式")
		}
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return nil, errors.New("版本号只能包含数字和点")
		}
		result = append(result, number)
	}
	return result, nil
}

func compareAppVersion(left, right string) (int, error) {
	leftParts, err := parseAppVersion(left)
	if err != nil {
		return 0, err
	}
	rightParts, err := parseAppVersion(right)
	if err != nil {
		return 0, err
	}
	length := len(leftParts)
	if len(rightParts) > length {
		length = len(rightParts)
	}
	for i := 0; i < length; i++ {
		var leftNumber, rightNumber int
		if i < len(leftParts) {
			leftNumber = leftParts[i]
		}
		if i < len(rightParts) {
			rightNumber = rightParts[i]
		}
		if leftNumber < rightNumber {
			return -1, nil
		}
		if leftNumber > rightNumber {
			return 1, nil
		}
	}
	return 0, nil
}

func toAppVersionPolicyResponse(policy *model.AppVersionPolicy) *dto.AppVersionPolicyResponse {
	return &dto.AppVersionPolicyResponse{
		ID:            policy.ID,
		Platform:      policy.Platform,
		MinVersion:    policy.MinVersion,
		LatestVersion: policy.LatestVersion,
		DownloadURL:   policy.DownloadURL,
		ReleaseNote:   policy.ReleaseNote,
		Enabled:       policy.Enabled,
		UpdatedAt:     policy.UpdatedAt.Format(time.DateTime),
	}
}
