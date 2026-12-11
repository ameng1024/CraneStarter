package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
)

var (
	ErrRoleNotFound = errors.New("role not found")
	ErrRoleExists   = errors.New("role code exists")
	ErrRoleReadOnly = errors.New("built-in role is read-only")
	ErrRoleInUse    = errors.New("role is in use")
	ErrRoleInvalid  = errors.New("role invalid")
)

// SuperPermission 通配权限，内置管理员角色使用
const SuperPermission = "*"

// PermissionItem 权限点定义
type PermissionItem struct {
	Code string
	Name string
}

// PermissionGroup 权限分组，对应后台一个模块
type PermissionGroup struct {
	Key         string
	Name        string
	Permissions []PermissionItem
}

// PermissionCatalog 后台权限点目录。新增模块时在这里加一组，前端权限树自动带出。
var PermissionCatalog = []PermissionGroup{
	{Key: "dashboard", Name: "数据看板", Permissions: []PermissionItem{
		{Code: "dashboard.read", Name: "查看"},
	}},
	{Key: "system.users", Name: "用户管理", Permissions: []PermissionItem{
		{Code: "system.users.read", Name: "查看"},
		{Code: "system.users.write", Name: "新增/编辑/删除"},
	}},
	{Key: "system.roles", Name: "角色权限", Permissions: []PermissionItem{
		{Code: "system.roles.read", Name: "查看"},
		{Code: "system.roles.write", Name: "编辑角色与权限"},
	}},
	{Key: "system.audit", Name: "操作审计", Permissions: []PermissionItem{
		{Code: "system.audit.read", Name: "查看"},
	}},
	{Key: "system.dict", Name: "数据字典", Permissions: []PermissionItem{
		{Code: "system.dict.read", Name: "查看"},
		{Code: "system.dict.write", Name: "编辑字典"},
	}},
	{Key: "system.media", Name: "媒体素材", Permissions: []PermissionItem{
		{Code: "system.media.read", Name: "查看"},
		{Code: "system.media.write", Name: "上传/删除"},
	}},
	{Key: "system.settings", Name: "站点与版本", Permissions: []PermissionItem{
		{Code: "system.settings.read", Name: "查看"},
		{Code: "system.settings.write", Name: "编辑配置"},
	}},
	{Key: "content", Name: "内容管理", Permissions: []PermissionItem{
		{Code: "content.read", Name: "查看"},
		{Code: "content.write", Name: "新增/编辑/删除"},
	}},
	{Key: "membership", Name: "会员管理", Permissions: []PermissionItem{
		{Code: "membership.read", Name: "查看"},
		{Code: "membership.write", Name: "编辑套餐/订单"},
	}},
	{Key: "refund", Name: "退款管理", Permissions: []PermissionItem{
		{Code: "refund.read", Name: "查看退款单"},
		{Code: "refund.write", Name: "发起/确认退款"},
	}},
	{Key: "reconcile", Name: "支付对账", Permissions: []PermissionItem{
		{Code: "reconcile.read", Name: "查看对账"},
		{Code: "reconcile.write", Name: "导入/删除账单"},
	}},
	{Key: "points", Name: "积分系统", Permissions: []PermissionItem{
		{Code: "points.read", Name: "查看积分"},
		{Code: "points.write", Name: "调整积分/规则"},
	}},
	{Key: "presence", Name: "在线用户", Permissions: []PermissionItem{
		{Code: "presence.read", Name: "查看"},
		{Code: "presence.write", Name: "强制下线/清理"},
	}},
	{Key: "messages", Name: "消息中心", Permissions: []PermissionItem{
		{Code: "messages.read", Name: "查看"},
		{Code: "messages.write", Name: "发布消息"},
	}},
	{Key: "ai", Name: "AI 助手", Permissions: []PermissionItem{
		{Code: "ai.write", Name: "使用"},
	}},
}

var roleCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,19}$`)

// reservedRoleCodes 保留编码：user 是 C 端账号，admin 是内置超管
var reservedRoleCodes = map[string]bool{
	model.RoleSystem: true,
	model.RoleUser:   true,
}

// permissionCodeSet 合法权限点集合
var permissionCodeSet = func() map[string]bool {
	set := make(map[string]bool)
	for _, group := range PermissionCatalog {
		for _, item := range group.Permissions {
			set[item.Code] = true
		}
	}
	return set
}()

type permissionCacheEntry struct {
	permissions []string
	expireAt    time.Time
}

// RBACService 角色权限服务
type RBACService interface {
	ListRoles(ctx context.Context) (*dto.ListRolesResponse, error)
	CreateRole(ctx context.Context, req *dto.CreateRoleRequest) (*dto.RoleResponse, error)
	UpdateRole(ctx context.Context, id string, req *dto.UpdateRoleRequest) (*dto.RoleResponse, error)
	DeleteRole(ctx context.Context, id string) error
	SetPermissions(ctx context.Context, id string, codes []string) (*dto.RoleResponse, error)
	Catalog(ctx context.Context) (*dto.PermissionCatalogResponse, error)
	MyPermissions(ctx context.Context, roleCode string) (*dto.MyPermissionsResponse, error)
	Permissions(ctx context.Context, roleCode string) ([]string, error)
	HasPermission(ctx context.Context, roleCode, permission string) (bool, error)
	RoleOptions(ctx context.Context) ([]*dto.RoleResponse, error)
}

type rbacService struct {
	repo  repository.RoleRepository
	mu    sync.RWMutex
	cache map[string]permissionCacheEntry
}

// NewRBACService 创建角色权限服务实例
func NewRBACService(repo repository.RoleRepository) RBACService {
	return &rbacService{repo: repo, cache: make(map[string]permissionCacheEntry)}
}

func (s *rbacService) ListRoles(ctx context.Context) (*dto.ListRolesResponse, error) {
	roles, err := s.rolesWithMeta(ctx)
	if err != nil {
		return nil, err
	}
	return &dto.ListRolesResponse{Total: int64(len(roles)), List: roles}, nil
}

func (s *rbacService) RoleOptions(ctx context.Context) ([]*dto.RoleResponse, error) {
	return s.rolesWithMeta(ctx)
}

func (s *rbacService) rolesWithMeta(ctx context.Context) ([]*dto.RoleResponse, error) {
	roles, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.MemberCounts(ctx)
	if err != nil {
		return nil, err
	}
	allPermissions, err := s.allPermissions(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]*dto.RoleResponse, 0, len(roles))
	for _, role := range roles {
		permissions := allPermissions[role.Code]
		if permissions == nil {
			permissions = []string{}
		}
		out = append(out, &dto.RoleResponse{
			ID:          role.ID,
			Code:        role.Code,
			Name:        role.Name,
			Description: role.Description,
			IsSystem:    role.IsSystem,
			MemberCount: counts[role.Code],
			Permissions: permissions,
			CreatedAt:   role.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   role.UpdatedAt.Format(time.RFC3339),
		})
	}
	return out, nil
}

// allPermissions 一次查完所有角色的权限点，避免 N+1
func (s *rbacService) allPermissions(ctx context.Context) (map[string][]string, error) {
	roles, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]string, len(roles))
	for _, role := range roles {
		permissions, err := s.repo.Permissions(ctx, role.Code)
		if err != nil {
			return nil, err
		}
		out[role.Code] = sortPermissions(permissions)
	}
	return out, nil
}

func (s *rbacService) CreateRole(ctx context.Context, req *dto.CreateRoleRequest) (*dto.RoleResponse, error) {
	code := strings.TrimSpace(strings.ToLower(req.Code))
	if !roleCodePattern.MatchString(code) {
		return nil, fmt.Errorf("%w: 编码需以小写字母开头，仅含小写字母/数字/下划线，2-20 位", ErrRoleInvalid)
	}
	if reservedRoleCodes[code] {
		return nil, fmt.Errorf("%w: 编码 %s 为系统保留", ErrRoleInvalid, code)
	}
	if existing, err := s.repo.GetByCode(ctx, code); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, ErrRoleExists
	}

	permissions, err := validatePermissions(req.Permissions)
	if err != nil {
		return nil, err
	}

	role := &model.Role{
		ID:          uuid.NewString(),
		Code:        code,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		IsSystem:    false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.repo.Create(ctx, role); err != nil {
		return nil, err
	}
	if len(permissions) > 0 {
		if err := s.repo.ReplacePermissions(ctx, role.Code, permissions); err != nil {
			return nil, err
		}
	}
	s.invalidate(role.Code)
	return s.roleResponse(ctx, role.Code)
}

func (s *rbacService) UpdateRole(ctx context.Context, id string, req *dto.UpdateRoleRequest) (*dto.RoleResponse, error) {
	role, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, ErrRoleNotFound
	}
	if req.Name != nil {
		role.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		role.Description = strings.TrimSpace(*req.Description)
	}
	if role.Name == "" {
		return nil, fmt.Errorf("%w: 角色名称不能为空", ErrRoleInvalid)
	}
	role.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, role); err != nil {
		return nil, err
	}
	return s.roleResponse(ctx, role.Code)
}

func (s *rbacService) DeleteRole(ctx context.Context, id string) error {
	role, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if role == nil {
		return ErrRoleNotFound
	}
	if role.IsSystem {
		return ErrRoleReadOnly
	}
	count, err := s.repo.CountMembers(ctx, role.Code)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("%w: 还有 %d 个账号属于该角色", ErrRoleInUse, count)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.invalidate(role.Code)
	return nil
}

func (s *rbacService) SetPermissions(ctx context.Context, id string, codes []string) (*dto.RoleResponse, error) {
	role, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, ErrRoleNotFound
	}
	if role.Code == model.RoleSystem {
		return nil, fmt.Errorf("%w: 管理员角色固定拥有全部权限", ErrRoleReadOnly)
	}
	permissions, err := validatePermissions(codes)
	if err != nil {
		return nil, err
	}
	if err := s.repo.ReplacePermissions(ctx, role.Code, permissions); err != nil {
		return nil, err
	}
	s.invalidate(role.Code)
	return s.roleResponse(ctx, role.Code)
}

func (s *rbacService) Catalog(ctx context.Context) (*dto.PermissionCatalogResponse, error) {
	roles, err := s.rolesWithMeta(ctx)
	if err != nil {
		return nil, err
	}
	groups := make([]dto.PermissionGroupResponse, 0, len(PermissionCatalog))
	for _, group := range PermissionCatalog {
		items := make([]dto.PermissionItemResponse, 0, len(group.Permissions))
		for _, item := range group.Permissions {
			items = append(items, dto.PermissionItemResponse{Code: item.Code, Name: item.Name})
		}
		groups = append(groups, dto.PermissionGroupResponse{Key: group.Key, Name: group.Name, Permissions: items})
	}
	return &dto.PermissionCatalogResponse{Groups: groups, Roles: roles}, nil
}

func (s *rbacService) MyPermissions(ctx context.Context, roleCode string) (*dto.MyPermissionsResponse, error) {
	role, err := s.repo.GetByCode(ctx, roleCode)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, ErrRoleNotFound
	}
	permissions, err := s.Permissions(ctx, roleCode)
	if err != nil {
		return nil, err
	}
	return &dto.MyPermissionsResponse{
		Role:        role.Code,
		RoleName:    role.Name,
		IsSuper:     role.Code == model.RoleSystem || containsPermission(permissions, SuperPermission),
		Permissions: permissions,
	}, nil
}

// Permissions 返回角色权限点，带 30 秒进程内缓存；改权限后最迟 30 秒生效。
func (s *rbacService) Permissions(ctx context.Context, roleCode string) ([]string, error) {
	if roleCode == model.RoleSystem {
		return []string{SuperPermission}, nil
	}
	s.mu.RLock()
	entry, ok := s.cache[roleCode]
	s.mu.RUnlock()
	if ok && time.Now().Before(entry.expireAt) {
		return entry.permissions, nil
	}

	permissions, err := s.repo.Permissions(ctx, roleCode)
	if err != nil {
		return nil, err
	}
	permissions = sortPermissions(permissions)
	s.mu.Lock()
	s.cache[roleCode] = permissionCacheEntry{permissions: permissions, expireAt: time.Now().Add(30 * time.Second)}
	s.mu.Unlock()
	return permissions, nil
}

// HasPermission 判断角色是否拥有某权限点
func (s *rbacService) HasPermission(ctx context.Context, roleCode, permission string) (bool, error) {
	if roleCode == model.RoleSystem {
		return true, nil
	}
	permissions, err := s.Permissions(ctx, roleCode)
	if err != nil {
		return false, err
	}
	return containsPermission(permissions, SuperPermission) || containsPermission(permissions, permission), nil
}

func (s *rbacService) roleResponse(ctx context.Context, code string) (*dto.RoleResponse, error) {
	roles, err := s.rolesWithMeta(ctx)
	if err != nil {
		return nil, err
	}
	for _, role := range roles {
		if role.Code == code {
			return role, nil
		}
	}
	return nil, ErrRoleNotFound
}

func (s *rbacService) invalidate(roleCode string) {
	s.mu.Lock()
	delete(s.cache, roleCode)
	s.mu.Unlock()
}

func validatePermissions(codes []string) ([]string, error) {
	seen := make(map[string]bool, len(codes))
	out := make([]string, 0, len(codes))
	for _, code := range codes {
		code = strings.TrimSpace(code)
		if code == "" || seen[code] {
			continue
		}
		if code == SuperPermission {
			return nil, fmt.Errorf("%w: 通配权限仅内置管理员可用", ErrRoleInvalid)
		}
		if !permissionCodeSet[code] {
			return nil, fmt.Errorf("%w: 未知权限点 %s", ErrRoleInvalid, code)
		}
		seen[code] = true
		out = append(out, code)
	}
	return sortPermissions(out), nil
}

// sortPermissions 按目录顺序输出，前端/日志更稳定
func sortPermissions(codes []string) []string {
	order := make(map[string]int, len(permissionCodeSet))
	for i, group := range PermissionCatalog {
		for j, item := range group.Permissions {
			order[item.Code] = i*100 + j
		}
	}
	out := append([]string(nil), codes...)
	sort.SliceStable(out, func(i, j int) bool {
		oi, okI := order[out[i]]
		oj, okJ := order[out[j]]
		if !okI {
			oi = 1 << 20
		}
		if !okJ {
			oj = 1 << 20
		}
		return oi < oj
	})
	return out
}

func containsPermission(permissions []string, target string) bool {
	for _, permission := range permissions {
		if permission == target {
			return true
		}
	}
	return false
}
