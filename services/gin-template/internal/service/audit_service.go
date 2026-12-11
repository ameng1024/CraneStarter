package service

import (
	"context"
	"strings"
	"time"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
)

// AuditService 操作审计服务
type AuditService interface {
	Record(ctx context.Context, log *model.AuditLog) error
	List(ctx context.Context, req *dto.ListAuditLogsRequest) (*dto.AuditLogListResponse, error)
}

type auditService struct {
	repo repository.AuditRepository
}

// NewAuditService 创建审计服务实例
func NewAuditService(repo repository.AuditRepository) AuditService {
	return &auditService{repo: repo}
}

func (s *auditService) Record(ctx context.Context, log *model.AuditLog) error {
	return s.repo.Create(ctx, log)
}

func (s *auditService) List(ctx context.Context, req *dto.ListAuditLogsRequest) (*dto.AuditLogListResponse, error) {
	req.SetDefaults()
	filter := repository.AuditFilter{
		Module:  req.Module,
		Action:  req.Action,
		Actor:   strings.TrimSpace(req.Actor),
		Keyword: strings.TrimSpace(req.Keyword),
		Offset:  (req.Page - 1) * req.PageSize,
		Limit:   req.PageSize,
	}
	if start := parseAuditTime(req.Start, false); start != nil {
		filter.StartAt = start
	}
	if end := parseAuditTime(req.End, true); end != nil {
		filter.EndAt = end
	}

	logs, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	total, err := s.repo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}
	modules, err := s.repo.Modules(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*dto.AuditLogResponse, len(logs))
	for i, log := range logs {
		items[i] = &dto.AuditLogResponse{
			ID:         log.ID,
			ActorID:    log.ActorID,
			ActorName:  log.ActorName,
			Module:     log.Module,
			Action:     log.Action,
			Method:     log.Method,
			Path:       log.Path,
			StatusCode: log.StatusCode,
			Success:    log.StatusCode == 200,
			IP:         log.IP,
			UserAgent:  log.UserAgent,
			Body:       log.Body,
			DurationMS: log.DurationMS,
			CreatedAt:  log.CreatedAt.Format(time.RFC3339),
		}
	}

	return &dto.AuditLogListResponse{
		Page:     req.Page,
		PageSize: req.PageSize,
		Total:    total,
		Modules:  modules,
		List:     items,
	}, nil
}

// parseAuditTime 支持 2006-01-02 与 RFC3339；endOfDay 时补到当天 23:59:59
func parseAuditTime(value string, endOfDay bool) *time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return &t
	}
	t, err := time.ParseInLocation("2006-01-02", value, time.Local)
	if err != nil {
		return nil
	}
	if endOfDay {
		t = t.Add(24*time.Hour - time.Second)
	}
	return &t
}
