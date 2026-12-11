package dto

// RoleResponse 角色详情
type RoleResponse struct {
	ID          string   `json:"id"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	IsSystem    bool     `json:"is_system"`
	MemberCount int64    `json:"member_count"`
	Permissions []string `json:"permissions"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

// ListRolesResponse 角色列表
type ListRolesResponse struct {
	Total int64           `json:"total"`
	List  []*RoleResponse `json:"list"`
}

// CreateRoleRequest 新建角色
type CreateRoleRequest struct {
	Code        string   `json:"code" binding:"required,min=2,max=20"`
	Name        string   `json:"name" binding:"required,min=1,max=50"`
	Description string   `json:"description" binding:"omitempty,max=255"`
	Permissions []string `json:"permissions" binding:"omitempty,max=300,dive,max=64"`
}

// UpdateRoleRequest 更新角色（code 不可改，避免用户绑定失效）
type UpdateRoleRequest struct {
	ID          string  `uri:"id" binding:"required"`
	Name        *string `json:"name" binding:"omitempty,min=1,max=50"`
	Description *string `json:"description" binding:"omitempty,max=255"`
}

// RoleIDRequest 角色 ID
type RoleIDRequest struct {
	ID string `uri:"id" binding:"required"`
}

// SetRolePermissionsRequest 覆盖角色的权限点
type SetRolePermissionsRequest struct {
	ID          string   `uri:"id" binding:"required"`
	Permissions []string `json:"permissions" binding:"omitempty,max=300,dive,max=64"`
}

// PermissionItemResponse 权限点
type PermissionItemResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// PermissionGroupResponse 权限分组（对应一个后台模块）
type PermissionGroupResponse struct {
	Key         string                   `json:"key"`
	Name        string                   `json:"name"`
	Permissions []PermissionItemResponse `json:"permissions"`
}

// PermissionCatalogResponse 权限点目录 + 角色列表，权限页一次拉全
type PermissionCatalogResponse struct {
	Groups []PermissionGroupResponse `json:"groups"`
	Roles  []*RoleResponse           `json:"roles"`
}

// MyPermissionsResponse 当前登录账号的权限
type MyPermissionsResponse struct {
	Role        string   `json:"role"`
	RoleName    string   `json:"role_name"`
	IsSuper     bool     `json:"is_super"`
	Permissions []string `json:"permissions"`
}
